package fsm_test

import (
	"context"
	"testing"

	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/fsm"
	"github.com/lacsar712/cryovac/internal/model"
)

func TestCase(t *testing.T) {
	em := cryopump.NewEmitter()
	start := em.TransitionCount()
	m := fsm.NewPumpMachine(model.PumpID("CRYO-1"), em)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := m.Transition(ctx, model.EventStartRegen); err == nil {
		t.Fatal("expected cancelled transition to fail")
	}
	if em.TransitionCount() != start {
		t.Fatalf("pump emit on cancelled ctx, emits=%d", em.TransitionCount()-start)
	}
}
