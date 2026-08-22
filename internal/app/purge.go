package app

import (
	"context"

	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/purge"
)

func (a *Application) PurgeService() *purge.Service { return a.purgeSvc }

func (a *Application) GateRegen(ctx context.Context, req model.RegenRequest) error {
	return a.purge.GateRegen(ctx, req, a.chamber.State())
}
