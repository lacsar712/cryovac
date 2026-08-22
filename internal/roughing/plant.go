package roughing

import (
	"context"
	"fmt"

	"github.com/lacsar712/cryovac/internal/model"
)

// Plant wraps roughing valve delivery so cancellation can stop precheck paths.
type Plant struct {
	ctrl *Controller
}

func NewPlant(ctrl *Controller) *Plant { return &Plant{ctrl: ctrl} }

func (p *Plant) Deliver(ctx context.Context, state model.ChamberState) (model.ChamberState, error) {
	select {
	case <-ctx.Done():
		return state, fmt.Errorf("roughing plant cancelled: %w", ctx.Err())
	default:
	}
	return p.ctrl.Begin(ctx, state)
}
