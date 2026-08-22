package fsm

import (
	"context"
	"fmt"

	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/model"
)

type PumpMachine struct {
	pumpID  model.PumpID
	phase   model.PumpPhase
	emitter *cryopump.Emitter
	status  model.PumpStatus
}

func NewPumpMachine(pump model.PumpID, emitter *cryopump.Emitter) *PumpMachine {
	return &PumpMachine{pumpID: pump, phase: model.PhaseIdle, emitter: emitter, status: model.PumpStatus{ID: pump, Phase: model.PhaseIdle}}
}

func (m *PumpMachine) Phase() model.PumpPhase { return m.phase }
func (m *PumpMachine) Status() model.PumpStatus { return m.status }

func (m *PumpMachine) Transition(ctx context.Context, ev model.FSMEvent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	target, ok := model.TransitionTarget(m.phase, ev)
	if !ok {
		if m.emitter != nil {
			st := m.status
			st.Phase = m.phase
			_ = m.emitter.Emit(ctx, st)
		}
		return fmt.Errorf("%w: %s from %s", ErrIllegalTransition, ev, m.phase)
	}
	m.phase = target
	m.status.Phase = target
	if m.emitter != nil {
		return m.emitter.Emit(ctx, m.status)
	}
	return nil
}

func (m *PumpMachine) Can(ev model.FSMEvent) bool { return model.CanTransition(m.phase, ev) }
