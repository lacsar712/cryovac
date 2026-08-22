package gauge

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/vacuum"
)

type IonGauge struct {
	id model.GaugeID
	clock clock.ProcessClock
	stale time.Duration
	last model.GaugeReading
	filament bool
}

func NewIonGauge(id model.GaugeID, clk clock.ProcessClock, staleAfter time.Duration) *IonGauge {
	return &IonGauge{
		id: id, clock: clk, stale: staleAfter,
		last: model.GaugeReading{ID: id, Pressure: model.PressureTorr(vacuum.AtmTorr), SampledAt: clk.Now()},
	}
}

func (g *IonGauge) EnableFilament(ctx context.Context) error {
	if err := ctx.Err(); err != nil { return err }
	g.filament = true
	return nil
}

func (g *IonGauge) Sample(ctx context.Context, pressure model.PressureTorr) (model.GaugeReading, error) {
	if err := ctx.Err(); err != nil { return model.GaugeReading{}, err }
	if !g.filament { return model.GaugeReading{}, fmt.Errorf("gauge: filament off") }
	reading := model.GaugeReading{ID: g.id, Pressure: pressure, Valid: true, SampledAt: g.clock.Now()}
	g.last = reading
	return reading, nil
}

func (g *IonGauge) LastReading() model.GaugeReading {
	r := g.last
	if g.clock.Since(r.SampledAt) > g.stale { r.Stale = true }
	return r
}

func (g *IonGauge) Degas(ctx context.Context, duration time.Duration) error {
	if err := ctx.Err(); err != nil { return err }
	return g.clock.Sleep(ctx, duration)
}
