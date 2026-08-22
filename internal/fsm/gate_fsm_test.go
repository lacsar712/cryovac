package fsm_test

import (
	"context"
	"testing"

	"github.com/lacsar712/cryovac/internal/fsm"
	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/model"
)

func TestIllegalTransitionNoCryopump(t *testing.T) {
	em := cryopump.NewCountingEmitter(0)
	m := fsm.NewMachine("G1", em)
	_, err := m.Transition(context.Background(), model.PumpTransitionRequest{To: model.PumpOpen})
	if err == nil {
		t.Fatal("expected illegal transition error")
	}
	if em.Count() != 0 {
		t.Fatalf("cryopump emitted on illegal transition, count=%d", em.Count())
	}
}

func TestLegalOpeningEmitsCryopump(t *testing.T) {
	em := cryopump.NewCountingEmitter(0)
	m := fsm.NewMachine("G1", em)
	res, err := m.Transition(context.Background(), model.PumpTransitionRequest{To: model.PumpOpening})
	if err != nil {
		t.Fatal(err)
	}
	if !res.CryopumpEmitted {
		t.Fatal("expected cryopump on closed->opening")
	}
	if em.Count() != 1 {
		t.Fatalf("count=%d", em.Count())
	}
}

func TestTransitionHonorsCancel(t *testing.T) {
	em := cryopump.NewCountingEmitter(0)
	m := fsm.NewMachine("G1", em)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := m.Transition(ctx, model.PumpTransitionRequest{To: model.PumpOpening})
	if err == nil {
		t.Fatal("expected cancel error")
	}
	if em.Count() != 0 {
		t.Fatalf("cryopump emitted after cancel, count=%d", em.Count())
	}
}
