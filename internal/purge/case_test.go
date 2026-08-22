package purge_test

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/cryovac/internal/config"
	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/fsm"
	"github.com/lacsar712/cryovac/internal/interlock"
	"github.com/lacsar712/cryovac/internal/journal"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/purge"
)

func TestCase(t *testing.T) {
	cfg := config.Default()
	clk := clock.NewManual(time.Now())
	em := cryopump.NewEmitter()
	pumps := interlock.NewPumps()
	cryo := cryopump.NewController(model.PumpID("CRYO-1"), clk, em, cfg.WarmupDuration, cfg.PurgeDuration, cfg.CooldownDuration)
	machine := fsm.NewPumpMachine(model.PumpID("CRYO-1"), em)
	coord := purge.NewCoordinator(cfg, clk, pumps, cryo, machine, journal.New(100))
	req := model.RegenRequest{Pump: model.PumpID("CRYO-1"), Operator: "op"}
	deny := model.NewChamberState(model.ChamberID("CH-A1"))
	deny.Foreline = model.PressureTorr(20)
	if err := coord.GateRegen(context.Background(), req, deny); err == nil {
		t.Fatal("expected interlock deny")
	}
	done := make(chan error, 1)
	go func() {
		ok := model.NewChamberState(model.ChamberID("CH-A1"))
		ok.Foreline = model.PressureTorr(1)
		coord.MarkHoldStart()
		clk.Advance(cfg.RegenHoldWindowDuration() + time.Second)
		done <- coord.GateRegen(context.Background(), req, ok)
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("second regen gate blocked: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("second regen gate blocked; coordinator lock not released")
	}
}
