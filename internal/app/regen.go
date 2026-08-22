package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/fsm"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/purge"
)

func (a *Application) RequestRegen(ctx context.Context, req model.RegenRequest) error {
	if err := ctx.Err(); err != nil { return err }
	if req.Pump == "" { return fmt.Errorf("app: pump id required") }
	state := a.chamber.State()
	a.journal.Info("app", fmt.Sprintf("regen requested pump=%s", req.Pump))
	a.purge.MarkHoldStart()
	ctx, cancel := a.bindActive(ctx)
	defer a.clearActive(cancel)
	if err := a.purge.RunRegen(ctx, req, state); err != nil {
		if errors.Is(err, purge.ErrInterlockDeny) {
			a.alarms.Raise("regen_denied", model.SeverityWarn, "app", err.Error())
		}
		if errors.Is(err, fsm.ErrIllegalTransition) || errors.Is(err, cryopump.ErrRegenActive) {
			return err
		}
		return err
	}
	a.store.UpdatePump(a.cryo.Status())
	return nil
}
