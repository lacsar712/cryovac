package app

import (
	"context"
	"fmt"

	"github.com/lacsar712/cryovac/internal/interlock"
	"github.com/lacsar712/cryovac/internal/model"
)

func (a *Application) SeedGauge(ctx context.Context, base, fore model.PressureTorr) error {
	if err := a.gaugeBase.EnableFilament(ctx); err != nil {
		return err
	}
	if err := a.gaugeFore.EnableFilament(ctx); err != nil {
		return err
	}
	if _, err := a.gaugeBase.Sample(ctx, base); err != nil {
		return err
	}
	if _, err := a.gaugeFore.Sample(ctx, fore); err != nil {
		return err
	}
	return a.chamber.UpdateReading(ctx)
}

func (a *Application) RunGaugeSequence(ctx context.Context, steps []model.PressureTorr) error {
	return a.gauges.RunSampleSequence(ctx, steps)
}

func (a *Application) IngestGauge(ctx context.Context) error {
	if err := a.chamber.UpdateReading(ctx); err != nil {
		return fmt.Errorf("app ingest gauge: %v", err)
	}
	return nil
}

func (a *Application) ClassifyGauge(err error) string {
	return interlock.ClassifyGauge(err)
}

func (a *Application) ReadBaseGauge(ctx context.Context) (model.PressureTorr, error) {
	r, err := a.gauges.ReadBase(ctx)
	if err != nil {
		return 0, err
	}
	return r.Pressure, nil
}
