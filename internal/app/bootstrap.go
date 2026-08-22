package app

import (
	"context"

	"github.com/lacsar712/cryovac/internal/model"
)

func (a *Application) Bootstrap(ctx context.Context) error {
	if err := a.gaugeBase.EnableFilament(ctx); err != nil { return err }
	if err := a.gaugeFore.EnableFilament(ctx); err != nil { return err }
	if _, err := a.gaugeBase.Sample(ctx, model.PressureTorr(1e-7)); err != nil { return err }
	if _, err := a.gaugeFore.Sample(ctx, model.PressureTorr(0.5)); err != nil { return err }
	return a.chamber.UpdateReading(ctx)
}
