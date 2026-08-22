package telemetry

import (
	"context"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/store"
)

type Collector struct {
	mu sync.Mutex
	clock clock.ProcessClock
	store *store.ChamberStore
	interval time.Duration
	points []model.TelemetryPoint
	limit int
}

func NewCollector(clk clock.ProcessClock, st *store.ChamberStore, every time.Duration, limit int) *Collector {
	if limit < 10 { limit = 100 }
	return &Collector{clock: clk, store: st, interval: every, limit: limit}
}

func (c *Collector) SampleOnce(ctx context.Context) ([]model.TelemetryPoint, error) {
	if err := ctx.Err(); err != nil { return nil, err }
	snap := c.store.Snapshot()
	now := c.clock.Now()
	batch := []model.TelemetryPoint{
		{Name: "base_pressure_torr", Value: float64(snap.BasePressure), Unit: "Torr", Timestamp: now},
		{Name: "foreline_torr", Value: float64(snap.Foreline), Unit: "Torr", Timestamp: now},
	}
	c.mu.Lock()
	c.points = append(c.points, batch...)
	if len(c.points) > c.limit { c.points = c.points[len(c.points)-c.limit:] }
	c.mu.Unlock()
	return batch, nil
}

func (c *Collector) Run(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil { return err }
		if _, err := c.SampleOnce(ctx); err != nil { return err }
		if err := c.clock.Sleep(ctx, c.interval); err != nil { return err }
	}
}

func (c *Collector) Recent(n int) []model.TelemetryPoint {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n > len(c.points) { n = len(c.points) }
	out := make([]model.TelemetryPoint, n)
	copy(out, c.points[len(c.points)-n:])
	return out
}
