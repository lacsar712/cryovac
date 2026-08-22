package interlock_test

import (
	"context"
	"testing"

	"github.com/lacsar712/cryovac/internal/interlock"
	"github.com/lacsar712/cryovac/internal/model"
)

func TestPumpsLeaseDeferRelease(t *testing.T) {
	pumps := interlock.NewPumps()
	ctx := context.Background()

	lease, err := pumps.Acquire(ctx, "CRYO-1", "op-a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pumps.Acquire(ctx, "CRYO-1", "op-b"); err == nil {
		t.Fatal("expected busy pump")
	}
	lease.Release()

	if _, err := pumps.Acquire(ctx, "CRYO-1", "op-b"); err != nil {
		t.Fatalf("lease not released: %v", err)
	}
}

func TestPumpsVerdictEStop(t *testing.T) {
	pumps := interlock.NewPumps()
	pumps.SetEStop(true)
	state := model.NewChamberState("CH-1")
	v := pumps.Verdict(state, "CRYO-1")
	if v.Allowed {
		t.Fatal("expected estop deny")
	}
}

func TestPumpsVerdictForelineHigh(t *testing.T) {
	pumps := interlock.NewPumps()
	state := model.NewChamberState("CH-1")
	state.Foreline = model.PressureTorr(50)
	v := pumps.Verdict(state, "CRYO-1")
	if v.Allowed {
		t.Fatal("expected foreline deny")
	}
}
