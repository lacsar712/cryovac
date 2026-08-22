package chamber

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/gauge"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/roughing"
	"github.com/lacsar712/cryovac/internal/store"
	"github.com/lacsar712/cryovac/internal/vacuum"
)

type Manager struct {
	mu sync.Mutex
	id model.ChamberID
	state model.ChamberState
	store *store.ChamberStore
	gauges *gauge.Reader
	roughing *roughing.Controller
	builder *SnapshotBuilder
}

func NewManager(id model.ChamberID, st *store.ChamberStore, gauges *gauge.Reader, rough *roughing.Controller) *Manager {
	return &Manager{id: id, state: model.NewChamberState(id), store: st, gauges: gauges, roughing: rough, builder: NewSnapshotBuilder(id)}
}

func (m *Manager) State() model.ChamberState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.Clone()
}

func (m *Manager) UpdateReading(ctx context.Context) error {
	base, err := m.gauges.ReadBase(ctx)
	if err != nil { return err }
	fore, err := m.gauges.ReadForeline(ctx)
	if err != nil { return err }
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state.BasePressure = base.Pressure
	m.state.Foreline = fore.Pressure
	m.state.LastGauge = base
	m.store.Apply(m.state)
	return nil
}

func (m *Manager) StartRoughing(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	next, err := m.roughing.Begin(ctx, m.state)
	if err != nil { return err }
	m.state = next
	m.store.Apply(m.state)
	return nil
}

func (m *Manager) FinishRoughing(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	next, err := m.roughing.Complete(ctx, m.state)
	if err != nil { return err }
	m.state = next
	m.store.Apply(m.state)
	return nil
}

func (m *Manager) Snapshot() model.ChamberSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	snap := m.store.Snapshot()
	updated := snap.LastGauge.SampledAt
	if updated.IsZero() { updated = time.Now() }
	return m.builder.Build(snap, updated)
}

func (m *Manager) SetCryoValve(open bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if open {
		m.state.CryoValve = model.ValveOpen
	} else {
		m.state.CryoValve = model.ValveClosed
	}
	m.store.Apply(m.state)
	return nil
}

func (m *Manager) SetEStop(active bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state.EStop = active
	m.store.Apply(m.state)
}

func (m *Manager) Describe() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fmt.Sprintf("chamber %s base=%s", m.id, m.state.BasePressure)
}

func phaseFromState(s model.ChamberState) model.PumpPhase {
	if s.RoughValve == model.ValveOpen { return model.PhaseRoughing }
	if vacuum.IsHighVac(s.BasePressure) { return model.PhaseHighVac }
	return model.PhaseIdle
}
