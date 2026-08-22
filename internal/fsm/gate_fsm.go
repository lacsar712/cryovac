// Package fsm implements radial gate FSM with cryopump side effects.
package fsm

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/model"
)

var allowed = map[model.PumpPhase]map[model.PumpPhase]bool{
	model.PumpIdle:    {model.PumpOpening: true, model.PumpFault: true},
	model.PumpClosed:  {model.PumpOpening: true, model.PumpFault: true},
	model.PumpOpening: {model.PumpOpen: true, model.PumpFault: true, model.PumpClosed: true},
	model.PumpOpen:    {model.PumpClosing: true, model.PumpFault: true},
	model.PumpClosing: {model.PumpClosed: true, model.PumpFault: true},
	model.PumpFault:   {model.PumpClosed: true, model.PumpIdle: true},
}

var cryopumpOnTransition = map[model.PumpPhase]map[model.PumpPhase]bool{
	model.PumpClosed:  {model.PumpOpening: true},
	model.PumpOpening: {model.PumpOpen: true},
	model.PumpOpen:    {model.PumpClosing: true},
	model.PumpClosing: {model.PumpClosed: true},
}

type Machine struct {
	mu      sync.Mutex
	gateID  model.PumpID
	phase   model.PumpPhase
	emitter cryopump.Emitter
	history []string
}

func NewMachine(gateID model.PumpID, emitter cryopump.Emitter) *Machine {
	return &Machine{gateID: gateID, phase: model.PumpClosed, emitter: emitter}
}

func (m *Machine) Phase() model.PumpPhase {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.phase
}

func CanTransition(from, to model.PumpPhase) bool {
	next, ok := allowed[from]
	if !ok {
		return false
	}
	return next[to]
}

func (m *Machine) Transition(ctx context.Context, req model.PumpTransitionRequest) (model.PumpTransitionResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if req.PumpID != "" && req.PumpID != m.gateID {
		return model.PumpTransitionResult{PumpID: m.gateID, Phase: m.phase, Accepted: false, Reason: "gate id mismatch"},
			fmt.Errorf("gate id mismatch")
	}
	from := m.phase
	to := req.To
	if req.From != "" && req.From != from {
		return model.PumpTransitionResult{PumpID: m.gateID, Phase: m.phase, Accepted: false,
			Reason: fmt.Sprintf("expected from=%s have=%s", req.From, from)}, fmt.Errorf("from-phase mismatch")
	}
	if from == to {
		return model.PumpTransitionResult{PumpID: m.gateID, Phase: m.phase, Accepted: true, Reason: "noop"}, nil
	}
	if !CanTransition(from, to) {
		m.history = append(m.history, fmt.Sprintf("reject %s->%s", from, to))
		return model.PumpTransitionResult{PumpID: m.gateID, Phase: m.phase, Accepted: false, CryopumpEmitted: false,
			Reason: fmt.Sprintf("illegal transition %s -> %s", from, to)},
			fmt.Errorf("illegal gate transition %s -> %s", from, to)
	}

	shouldCryopump := cryopumpOnTransition[from][to]
	emitted := false
	if shouldCryopump && m.emitter != nil {
		cmd := model.CryopumpCommand{
			OperationID: model.OperationID(fmt.Sprintf("gate-%s-%s", m.gateID, to)),
			TargetKN: 800, StrokeMM: 15, RateMMPerS: 2, IssuedAt: time.Now().UTC(), Operator: req.Operator,
		}
		if cmd.Operator == "" {
			cmd.Operator = "gate-fsm"
		}
		if err := m.emitter.Emit(ctx, cmd); err != nil {
			return model.PumpTransitionResult{PumpID: m.gateID, Phase: m.phase, Accepted: false, Reason: err.Error()}, err
		}
		emitted = true
	}

	m.phase = to
	m.history = append(m.history, fmt.Sprintf("%s->%s cryopump=%v", from, to, emitted))
	return model.PumpTransitionResult{PumpID: m.gateID, Phase: m.phase, Accepted: true, CryopumpEmitted: emitted, Reason: "ok"}, nil
}

func (m *Machine) History() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, len(m.history))
	copy(out, m.history)
	return out
}

func (m *Machine) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.phase = model.PumpClosed
}

func (m *Machine) SetPumpID(id model.PumpID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gateID = id
	m.phase = model.PumpClosed
}
