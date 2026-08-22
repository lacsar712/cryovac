package clock_test

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/cryovac/internal/clock"
)

func TestManualClockSleepAdvancesProcessTime(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewManual(start)
	mark := clk.Now()

	if err := clk.Sleep(context.Background(), 30*time.Second); err != nil {
		t.Fatal(err)
	}
	if clk.Since(mark) != 30*time.Second {
		t.Fatalf("since=%s", clk.Since(mark))
	}
}

func TestManualClockSleepCancelled(t *testing.T) {
	clk := clock.NewManual(time.Now())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := clk.Sleep(ctx, time.Second); err == nil {
		t.Fatal("expected cancel")
	}
}
