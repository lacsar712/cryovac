package app

import (
	"context"

	"github.com/lacsar712/cryovac/internal/model"
)

func (a *Application) StartRoughing(ctx context.Context) error {
	return a.chamber.StartRoughing(ctx)
}

func (a *Application) FinishRoughing(ctx context.Context) error {
	return a.chamber.FinishRoughing(ctx)
}

func (a *Application) RoughValveState() model.ValveState {
	return a.chamber.State().RoughValve
}
