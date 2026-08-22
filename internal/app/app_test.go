package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lacsar712/cryovac/internal/app"
	"github.com/lacsar712/cryovac/internal/config"
	"github.com/lacsar712/cryovac/internal/purge"
	"github.com/lacsar712/cryovac/internal/vacuum"
	"github.com/lacsar712/cryovac/internal/interlock"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/chamber"
)

func TestAppSeedAndRegen(t *testing.T) {
	cfg := config.Default()
	cfg.JournalPath = ""
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	now := time.Now().UTC()
	if err := a.SeedSensors(now); err != nil {
		t.Fatal(err)
	}
	cmd := model.CryopumpCommand{
		OperationID: "op-1", TargetKN: 500, StrokeMM: 10, RateMMPerS: 2, IssuedAt: now,
	}
	res, err := a.RequestRegen(cmd, 5, 12)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Emitted {
		t.Fatal("expected cryopump emitted")
	}
}

func TestEmergencyStopCancelsContext(t *testing.T) {
	cfg := config.Default()
	cfg.JournalPath = ""
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	_ = a.SeedSensors(time.Now().UTC())
	before := a.EmitterCount()
	if err := a.EmergencyStop(); err != nil {
		t.Fatal(err)
	}
	st := a.Status()
	if st.Mode != model.ChamberModeEStop {
		t.Fatalf("mode=%s", st.Mode)
	}
	_, err = a.PumpTransition(model.PumpTransitionRequest{To: model.PumpOpening})
	if err == nil {
		t.Fatal("expected gate transition to fail after estop cancel")
	}
	if a.EmitterCount() != before {
		t.Fatalf("cryopump still emitted after estop, before=%d after=%d", before, a.EmitterCount())
	}
}

func TestPurgeDeliveryHonorsCancel(t *testing.T) {
	cfg := config.Default()
	cfg.JournalPath = ""
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = a.PurgeService().EnsureDelivery(ctx, model.PurgeRequest{
		OutletID: "outlet-1", FlowCMS: 5, HeadM: 12,
	})
	if err == nil {
		t.Fatal("expected cancel on purge delivery")
	}
	if a.PurgePlant().Deliveries() != 0 {
		t.Fatal("purge delivered after cancel")
	}
}

func TestGaugeSequenceHonorsCancel(t *testing.T) {
	cfg := config.Default()
	cfg.JournalPath = ""
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = a.ApplyGaugeSequence(ctx, "left", []float64{20, 40})
	if err == nil {
		t.Fatal("expected cancel on second gauge step")
	}
	ch, err := a.GaugeBank().ChannelForBay("left")
	if err != nil {
		t.Fatal(err)
	}
	if ch.OpenPct() != 20 {
		t.Fatalf("openPct=%v want first step only", ch.OpenPct())
	}
}

func TestPurgeStarvedErrorsIs(t *testing.T) {
	cfg := config.Default()
	cfg.JournalPath = ""
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	_ = a.PurgePlant().SetInventory("outlet-1", 10)
	_, err = a.PurgeService().EnsureDelivery(context.Background(), model.PurgeRequest{
		OutletID: "outlet-1", FlowCMS: 50, HeadM: 12,
	})
	if err == nil {
		t.Fatal("expected starved")
	}
	if !errors.Is(err, purge.ErrPurgeStarved) {
		t.Fatalf("errors.Is ErrPurgeStarved failed: %v", err)
	}
	if purge.Classify(err) != "starved" {
		t.Fatalf("classify=%s", purge.Classify(err))
	}
}

func TestPressureLowErrorsIs(t *testing.T) {
	cfg := config.Default()
	cfg.JournalPath = ""
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	if err := a.SetServoPressure("servo-a", 100); err != nil {
		t.Fatal(err)
	}
	err = a.EnsureServoReady(1800)
	if err == nil {
		t.Fatal("expected pressure low")
	}
	if !errors.Is(err, vacuum.ErrPressureLow) {
		t.Fatalf("errors.Is ErrPressureLow failed: %v", err)
	}
	if vacuum.Classify(err) != "pressure_low" {
		t.Fatalf("classify=%s", vacuum.Classify(err))
	}
}

func TestStaleSampleErrorsIs(t *testing.T) {
	cfg := config.Default()
	cfg.JournalPath = ""
	cfg.SensorStaleAfter = time.Second
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	err = a.IngestLevel(model.LevelSample{
		BayID: "left", SensorID: "left-s1", Meters: 142.5,
		At: time.Now().UTC().Add(-time.Hour), Quality: 0.9, Source: "stale",
	})
	if err == nil {
		t.Fatal("expected stale")
	}
	if !errors.Is(err, chamber.ErrStaleSample) {
		t.Fatalf("errors.Is ErrStaleSample failed: %v", err)
	}
	if interlock.ClassifyIngest(err) != "stale_sample" {
		t.Fatalf("classify=%s", interlock.ClassifyIngest(err))
	}
}

func TestLeaseReleasedAfterPurgeDeny(t *testing.T) {
	cfg := config.Default()
	cfg.JournalPath = ""
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	_ = a.SeedSensors(time.Now().UTC())
	// Keep Healthy true (inv >= min 800) but starve EnsureDelivery (need = flow*10).
	_ = a.PurgePlant().SetInventory("outlet-1", 900)
	cmd := model.CryopumpCommand{OperationID: "deny-1", TargetKN: 400, StrokeMM: 8, RateMMPerS: 2, IssuedAt: time.Now().UTC()}
	_, err = a.RequestRegen(cmd, 100, 12)
	if err == nil {
		t.Fatal("expected purge deny")
	}
	done := make(chan struct{})
	go func() {
		_ = a.PurgePlant().SetInventory("outlet-1", 2000)
		cmd2 := model.CryopumpCommand{OperationID: "ok-2", TargetKN: 400, StrokeMM: 8, RateMMPerS: 2, IssuedAt: time.Now().UTC()}
		_, _ = a.RequestRegen(cmd2, 5, 12)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("second regen blocked; lease lock not released")
	}
}

func TestProcessClockHoldConfirm(t *testing.T) {
	cfg := config.Default()
	cfg.JournalPath = ""
	cfg.UseProcessClock = true
	cfg.HoldOpenWindow = 30 * time.Second
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	a.OpenHoldConfirm()
	if a.HoldConfirmClosed() {
		t.Fatal("window should stay open before process advance")
	}
	time.Sleep(50 * time.Millisecond)
	if a.HoldConfirmClosed() {
		t.Fatal("wall time alone must not close confirm window")
	}
	a.ProcessClock().Advance(31 * time.Second)
	if !a.HoldConfirmClosed() {
		t.Fatal("process clock advance should close confirm window")
	}
}
