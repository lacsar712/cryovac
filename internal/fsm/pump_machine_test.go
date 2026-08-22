package fsm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/fsm"
	"github.com/lacsar712/cryovac/internal/model"
)

func TestPumpMachineIllegalTransitionNoEmit(t *testing.T) {
	em := cryopump.NewEmitter()
	var emits int
	em.OnTransition(func(context.Context, model.PumpStatus) error {
		emits++
		return nil
	})
	m := fsm.NewPumpMachine("CRYO-1", em)

	err := m.Transition(context.Background(), model.EventWarmDone)
	if !errors.Is(err, fsm.ErrIllegalTransition) {
		t.Fatalf("expected illegal transition, got %v", err)
	}
	if emits != 0 {
		t.Fatalf("illegal transition should not emit valve commands")
	}
}

func TestPumpMachineLegalTransitionEmits(t *testing.T) {
	em := cryopump.NewEmitter()
	var emits int
	em.OnTransition(func(context.Context, model.PumpStatus) error {
		emits++
		return nil
	})
	m := fsm.NewPumpMachine("CRYO-1", em)

	if err := m.Transition(context.Background(), model.EventStartRegen); err != nil {
		t.Fatal(err)
	}
	if m.Phase() != model.PhaseRegenWarm {
		t.Fatalf("phase=%s", m.Phase())
	}
	if emits == 0 {
		t.Fatal("expected emitter side effect on legal transition")
	}
}

func TestPumpMachineRespectsContext(t *testing.T) {
	em := cryopump.NewEmitter()
	m := fsm.NewPumpMachine("CRYO-1", em)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := m.Transition(ctx, model.EventStartRegen)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
