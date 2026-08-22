package bake

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/model"
)

type Controller struct {
	clock clock.ProcessClock
	setpoint float64
	active bool
	duration time.Duration
}

func NewController(clk clock.ProcessClock, setpointC float64) *Controller {
	return &Controller{clock: clk, setpoint: setpointC, duration: 6 * time.Hour}
}

func (b *Controller) Start(ctx context.Context, duration time.Duration) error {
	if b.active { return fmt.Errorf("bake: already active") }
	b.active = true
	if duration > 0 { b.duration = duration }
	if err := b.clock.Sleep(ctx, b.duration); err != nil {
		b.active = false
		return err
	}
	b.active = false
	return nil
}

func (b *Controller) ApplyToState(state model.ChamberState) model.ChamberState {
	state.BakeActive = b.active
	return state
}
