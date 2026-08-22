package app

import (
	"context"
	"fmt"
	"sync"

	"github.com/lacsar712/cryovac/internal/alarm"
	"github.com/lacsar712/cryovac/internal/bake"
	"github.com/lacsar712/cryovac/internal/chamber"
	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/config"
	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/fsm"
	"github.com/lacsar712/cryovac/internal/gauge"
	"github.com/lacsar712/cryovac/internal/interlock"
	"github.com/lacsar712/cryovac/internal/journal"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/purge"
	"github.com/lacsar712/cryovac/internal/roughing"
	"github.com/lacsar712/cryovac/internal/store"
	"github.com/lacsar712/cryovac/internal/telemetry"
)

type Application struct {
	cfg config.Config
	clock clock.ProcessClock
	store *store.ChamberStore
	chamber *chamber.Manager
	gaugeBase, gaugeFore *gauge.IonGauge
	gauges *gauge.Reader
	cryo *cryopump.Controller
	emitter *cryopump.Emitter
	machine *fsm.PumpMachine
	pumps *interlock.Pumps
	valves *interlock.ValveInterlock
	roughing *roughing.Controller
	bake *bake.Controller
	purge *purge.Coordinator
	purgeSvc *purge.Service
	journal *journal.Journal
	alarms *alarm.Manager
	telemetry *telemetry.Collector
	activeMu sync.Mutex
	activeCancel context.CancelFunc
}

func New(cfg config.Config, clk clock.ProcessClock) *Application {
	chamberID := model.ChamberID(cfg.ChamberID)
	pumpID := model.PumpID("CRYO-1")
	st := store.NewChamberStore(chamberID)
	j := journal.New(cfg.JournalCapacity)
	alarms := alarm.NewManager()
	em := cryopump.NewEmitter()
	cryo := cryopump.NewController(pumpID, clk, em, cfg.WarmupDuration, cfg.PurgeDuration, cfg.CooldownDuration)
	machine := fsm.NewPumpMachine(pumpID, em)
	pumps := interlock.NewPumps()
	valves := interlock.NewValveInterlock(cfg.MinForelineTorr)
	gBase := gauge.NewIonGauge(model.GaugeID("ION-BASE"), clk, cfg.GaugeStaleAfter)
	gFore := gauge.NewIonGauge(model.GaugeID("ION-FORE"), clk, cfg.GaugeStaleAfter)
	reader := gauge.NewReader(gBase, gFore, model.PressureTorr(cfg.MaxBaseTorr))
	rough := roughing.NewController(clk, valves, reader, cfg.RoughTimeout)
	ch := chamber.NewManager(chamberID, st, reader, rough)
	bk := bake.NewController(clk, cfg.BakeSetpointC)
	prg := purge.NewCoordinator(cfg, clk, pumps, cryo, machine, j)
	reserve := purge.NewReserve(1000)
	purgeSvc := purge.NewService(reserve, cfg.ChamberID)
	tel := telemetry.NewCollector(clk, st, cfg.TelemetryEvery, 500)
	em.OnTransition(func(ctx context.Context, status model.PumpStatus) error { st.UpdatePump(status); return nil })
	return &Application{
		cfg: cfg, clock: clk, store: st, chamber: ch, gaugeBase: gBase, gaugeFore: gFore, gauges: reader,
		cryo: cryo, emitter: em, machine: machine, pumps: pumps, valves: valves, roughing: rough, bake: bk,
		purge: prg, purgeSvc: purgeSvc, journal: j, alarms: alarms, telemetry: tel,
	}
}

func (a *Application) Config() config.Config { return a.cfg }
func (a *Application) Journal() *journal.Journal { return a.journal }
func (a *Application) Alarms() *alarm.Manager { return a.alarms }
func (a *Application) Snapshot() model.ChamberSnapshot { return a.chamber.Snapshot() }
func (a *Application) Describe() string {
	return fmt.Sprintf("cryovac app chamber=%s listen=%s", a.cfg.ChamberID, a.cfg.ListenAddr)
}
