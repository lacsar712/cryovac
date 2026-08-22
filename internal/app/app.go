// Package app wires cryovac gauge subsystems into an operable controller.
package app

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/alarm"
	"github.com/lacsar712/cryovac/internal/api"
	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/config"
	"github.com/lacsar712/cryovac/internal/purge"
	"github.com/lacsar712/cryovac/internal/fsm"
	"github.com/lacsar712/cryovac/internal/roughing"
	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/vacuum"
	"github.com/lacsar712/cryovac/internal/interlock"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/chamber"
	"github.com/lacsar712/cryovac/internal/bake"
	"github.com/lacsar712/cryovac/internal/gauge"
	"github.com/lacsar712/cryovac/internal/store"
	"github.com/lacsar712/cryovac/internal/telemetry"
)

type App struct {
	cfg        config.Config
	book       *chamber.Book
	store      *store.ChamberStore
	purgePlant *purge.Plant
	purgeSvc   *purge.Service
	emitter    *cryopump.CountingEmitter
	cryopump      *cryopump.Controller
	gateFSM    *fsm.Machine
	radial     *gate.RoughValve
	weir       *gauge.GaugeBankBank
	gates      *interlock.Pumps
	coord      *purge.Coordinator
	alarms     *alarm.Bus
	telem      *telemetry.Buffer
	bake   *bake.Monitor
	pressure   *vacuum.PressureBank
	clk        clock.Clock
	aux        *AuxPlant
	hold       *interlock.HoldConfirm
	cancel     context.CancelFunc
	rootCtx    context.Context
	mu         sync.Mutex
	flowCMS    float64
	server     *api.Server
}

func New(cfg config.Config) (*App, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	book := chamber.NewBook(cfg.ChamberID, cfg.BayList(), cfg.DefaultSetpointM, cfg.SensorStaleAfter)
	st := store.NewChamberStore(cfg.ChamberID)
	plant := purge.NewPlant(cfg.PurgeMinInventoryM3, cfg.PurgeMinHeadM, cfg.PurgeMaxHeadM)
	plant.RegisterOutlet(purge.OutletState{ID: "outlet-1", InventoryM3: 2000, HeadM: 15, Online: true})
	purgeSvc := purge.NewService(cfg.ChamberID, plant)
	em := cryopump.NewCountingEmitter(0)
	h := cryopump.NewController(em, cfg.CryopumpMaxKN, cfg.CryopumpMaxRateMMPerS)
	gateFSM := fsm.NewMachine(model.PumpID(cfg.PumpID), em)
	radial := gate.NewRoughValve(model.PumpID(cfg.PumpID), cfg.SensorStaleAfter)
	weir := gauge.NewGaugeBankBank()
	for _, bay := range cfg.BayList() {
		ch := gauge.NewChannel(bay, cfg.DefaultSetpointM, cfg.MaxRegenCMS/float64(len(cfg.BayIDs)))
		weir.Register(ch)
	}
	gates := interlock.NewPumps(cfg.InterlockStrict)
	coord := purge.NewCoordinator(cfg.OperationLeaseTTL, h, purgeSvc, "outlet-1")
	root, cancel := context.WithCancel(context.Background())
	clk := clock.Factory(cfg.UseProcessClock, time.Now().UTC())
	aux, err := InitAux(cfg.ChamberID, cfg.JournalPath)
	if err != nil {
		return nil, err
	}
	return &App{
		cfg: cfg, book: book, store: st, purgePlant: plant, purgeSvc: purgeSvc,
		emitter: em, cryopump: h, gateFSM: gateFSM, radial: radial, weir: weir,
		gates: gates, coord: coord, alarms: alarm.NewBus(cfg.AlarmCapacity),
		telem: telemetry.NewBuffer(cfg.TelemetryBuffer),
		bake: bake.NewMonitor("outlet-1", cfg.BakeAlertNTU),
		pressure: vacuum.NewPressureBank(), clk: clk, aux: aux,
		hold: &interlock.HoldConfirm{}, rootCtx: root, cancel: cancel,
	}, nil
}

func (a *App) Close() error {
	a.cancel()
	return CloseAux(a.aux)
}

func (a *App) Config() config.Config { return a.cfg }

func (a *App) AttachHTTP(static http.Handler) http.Handler {
	a.server = api.NewServer(a, static)
	return a.server.Handler()
}

func (a *App) SeedSensors(now time.Time) error {
	for _, bay := range a.cfg.BayList() {
		for i := 0; i < a.cfg.SensorPerBay; i++ {
			sample := model.LevelSample{
				BayID: bay, SensorID: model.SensorID(fmt.Sprintf("%s-s%d", bay, i+1)),
				Meters: a.cfg.DefaultSetpointM + float64(i)*0.01, Quality: 0.98, At: now, Source: "seed",
			}
			if err := a.IngestLevel(sample); err != nil {
				return err
			}
		}
	}
	return a.pressure.SetPort("servo-a", 2100, now)
}

func (a *App) IngestLevel(sample model.LevelSample) error {
	if err := a.book.UpdateSensor(sample); err != nil {
		return fmt.Errorf("app ingest level: %w", err)
	}
	bays := a.book.AllBays()
	a.store.ReplaceAll(bays, a.book.Mode())
	snap := a.store.Snapshot(a.clk.Now())
	a.telem.RecordChamber(snap)
	ok, bad := a.book.Balanced(a.cfg.LevelDeadbandM)
	if !ok {
		a.alarms.RaiseLevelImbalance(a.cfg.ChamberID, bad)
	} else {
		_ = a.alarms.Clear("LEVEL_IMBALANCE")
	}
	if a.aux != nil && a.aux.Journal != nil {
		_ = a.aux.Journal.Append(string(model.EventLevelIngest), sample)
	}
	return nil
}

func (a *App) Status() model.DamStatus {
	now := a.clk.Now()
	snap := a.ChamberSnapshot()
	a.mu.Lock()
	flow := a.flowCMS
	a.mu.Unlock()
	return model.DamStatus{
		ChamberID: a.cfg.ChamberID, Mode: a.book.Mode(), Chamber: snap,
		PumpPhase: a.gateFSM.Phase(), CryopumpPhase: a.cryopump.Phase(),
		PurgeHealthy: a.purgeSvc.Healthy("outlet-1"),
		InterlockOK:  a.gates.LastDecision().Allowed || a.gates.LastDecision().Code == "",
		ActiveAlarms: a.alarms.ActiveCount(), RegenCMS: flow, UpdatedAt: now,
	}
}

func (a *App) ChamberSnapshot() model.ChamberSnapshot {
	return a.store.Snapshot(a.clk.Now())
}

func (a *App) Alarms() []model.AlarmEvent { return a.alarms.ListActive() }

func (a *App) Telemetry(n int) []model.TelemetryPoint { return a.telem.Recent(n) }

func (a *App) EmergencyStop() error {
	a.gates.SetEStop(true)
	a.book.SetMode(model.ChamberModeEStop)
	a.cryopump.Abort()
	a.alarms.RaiseEStop(a.cfg.ChamberID)
	a.cancel()
	if a.aux != nil && a.aux.Journal != nil {
		_ = a.aux.Journal.Append(string(model.EventEStop), "engaged")
	}
	return nil
}

func (a *App) ClearEmergencyStop() error {
	a.gates.SetEStop(false)
	a.book.SetMode(model.ChamberModeStandby)
	a.cryopump.Idle()
	_ = a.alarms.Clear("ESTOP")
	a.mu.Lock()
	a.rootCtx, a.cancel = context.WithCancel(context.Background())
	a.mu.Unlock()
	return nil
}

func (a *App) activeCtx() context.Context {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.rootCtx
}

func (a *App) RequestRegen(cmd model.CryopumpCommand, flowCMS, headM float64) (model.CryopumpResult, error) {
	if cmd.IssuedAt.IsZero() {
		cmd.IssuedAt = a.clk.Now()
	}
	if err := a.EnsureServoReady(1800); err != nil {
		return model.CryopumpResult{
			OperationID: cmd.OperationID, Phase: model.CryopumpAborted,
			Message: vacuum.Classify(err), CompletedAt: a.clk.Now(),
		}, err
	}
	snap := a.ChamberSnapshot()
	purgeOK := a.purgeSvc.Healthy("outlet-1")
	decision := a.gates.Evaluate(snap, a.cfg.LevelDeadbandM, purgeOK)
	if !decision.Allowed {
		a.alarms.Raise("INTERLOCK", fmt.Sprintf("%s: %v", decision.Code, decision.Reasons), a.cfg.ChamberID, model.SeverityCritical)
		if a.aux != nil && a.aux.Journal != nil {
			_ = a.aux.Journal.Append(string(model.EventInterlockDeny), decision)
		}
		return model.CryopumpResult{
			OperationID: cmd.OperationID, Phase: model.CryopumpAborted, Message: decision.Code,
			CompletedAt: a.clk.Now(),
		}, fmt.Errorf("interlock denied: %s", decision.Code)
	}
	if err := vacuum.ValidateRegen(flowCMS, a.cfg.MaxRegenCMS); err != nil {
		return model.CryopumpResult{
			OperationID: cmd.OperationID, Phase: model.CryopumpAborted, Message: vacuum.Classify(err),
			CompletedAt: a.clk.Now(),
		}, fmt.Errorf("regen validate: %w", err)
	}
	a.book.SetMode(model.ChamberModeRegen)
	ctx := a.activeCtx()
	res, err := a.coord.RunRegen(ctx, cmd, flowCMS, headM)
	a.telem.RecordRegen(res)
	if err != nil {
		if purge.Classify(err) == "starved" {
			a.alarms.RaisePurgeStarved(a.cfg.ChamberID, "outlet-1")
		}
		return res, err
	}
	a.mu.Lock()
	a.flowCMS = flowCMS
	a.mu.Unlock()
	_ = a.alarms.Clear("INTERLOCK")
	_ = a.alarms.Clear("FLUSH_STARVED")
	if a.aux != nil && a.aux.Journal != nil {
		_ = a.aux.Journal.Append(string(model.EventRegen), res)
	}
	return res, nil
}

func (a *App) PumpTransition(req model.PumpTransitionRequest) (model.PumpTransitionResult, error) {
	if req.At.IsZero() {
		req.At = a.clk.Now()
	}
	a.book.SetMode(model.ChamberModeHold)
	res, err := a.gateFSM.Transition(a.activeCtx(), req)
	if err == nil && res.Accepted {
		pct := gateOpenPctForPhase(res.Phase)
		_ = a.radial.UpdateOpenPct(pct, req.At)
	}
	if a.aux != nil && a.aux.Journal != nil {
		_ = a.aux.Journal.Append(string(model.EventPumpTransit), res)
	}
	return res, err
}

func gateOpenPctForPhase(p model.PumpPhase) float64 {
	switch p {
	case model.PumpClosed:
		return 0
	case model.PumpOpening:
		return 40
	case model.PumpOpen:
		return 100
	case model.PumpClosing:
		return 60
	default:
		return 0
	}
}

func (a *App) EmitterCount() int64 { return a.emitter.Count() }
func (a *App) PurgePlant() *purge.Plant { return a.purgePlant }
func (a *App) PurgeService() *purge.Service { return a.purgeSvc }
func (a *App) Coordinator() *purge.Coordinator { return a.coord }
func (a *App) Book() *chamber.Book { return a.book }
func (a *App) Pumps() *interlock.Pumps { return a.gates }
func (a *App) PumpMachine() *fsm.Machine { return a.gateFSM }
func (a *App) GaugeBank() *gauge.GaugeBankBank { return a.weir }
func (a *App) SyncStoreFromBook() { a.store.ReplaceAll(a.book.AllBays(), a.book.Mode()) }
func (a *App) IngestBake(ntu float64) {
	r := a.bake.Ingest(ntu, a.clk.Now())
	if r.Alert {
		a.alarms.RaiseBake(a.cfg.ChamberID, ntu)
	}
}
func (a *App) ProcessClock() clock.Clock { return a.clk }

// EnsureServoReady wraps aux pressure check for recoverable low-pressure classification.
func (a *App) EnsureServoReady(minKPa float64) error {
	if a.aux == nil {
		return nil
	}
	if err := a.aux.EnsureServoPressure(minKPa); err != nil {
		return fmt.Errorf("app servo ready: %w", err)
	}
	return nil
}

// OpenHoldConfirm starts the under-regen confirm window on the process clock.
func (a *App) OpenHoldConfirm() {
	a.hold.Open(a.clk.Now(), a.cfg.HoldOpenWindow)
}

// HoldConfirmClosed reports whether the confirm window closed using the process clock.
func (a *App) HoldConfirmClosed() bool {
	return a.hold.IsClosed(a.clk.Now())
}

// ApplyGaugeSequence steps bay open percentages through the weir channel.
func (a *App) ApplyGaugeSequence(ctx context.Context, bay model.BayID, steps []float64) error {
	ch, err := a.weir.ChannelForBay(bay)
	if err != nil {
		return err
	}
	return ch.ApplyOpenSequence(ctx, steps)
}

// SetServoPressure updates an aux pressure port for readiness checks.
func (a *App) SetServoPressure(name string, kPa float64) error {
	if a.aux == nil || a.aux.Pressure == nil {
		return fmt.Errorf("aux pressure unavailable")
	}
	return a.aux.Pressure.SetPort(name, kPa, a.clk.Now())
}
