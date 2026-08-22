package gauge_test

import (
	"context"
	"testing"

	"github.com/lacsar712/cryovac/internal/gauge"
)

func TestOpenSequenceStopsOnCancel(t *testing.T) {
	ch := gauge.NewChannel("left", 140, 100)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := ch.ApplyOpenSequence(ctx, []float64{10, 30, 50})
	if err == nil {
		t.Fatal("expected cancel")
	}
	if ch.OpenPct() != 10 {
		t.Fatalf("open=%v", ch.OpenPct())
	}
}
