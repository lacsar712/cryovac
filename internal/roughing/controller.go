package roughing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/gauge"
	"github.com/lacsar712/cryovac/internal/interlock"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/vacuum"
)

var ErrRoughingTimeout = errors.New("roughing: timeout waiting for pressure")

type Controller struct {
	clock clock.ProcessClock
	valves *interlock.ValveInterlock
	gauges *gauge.Reader
	timeout time.Duration
	target model.PressureTorr
}

func NewController(clk clock.ProcessClock, valves *interlock.ValveInterlock, gauges *gauge.Reader, timeout time.Duration) *Controller {
	return &Controller{clock: clk, valves: valves, gauges: gauges, timeout: timeout, target: vacuum.RoughTarget}
}

func (c *Controller) Begin(ctx context.Context, state model.ChamberState) (model.ChamberState, error) {
	if err := ctx.Err(); err != nil { return state, err }
	if v := c.valves.CanOpenRough(state); !v.Allowed { return state, fmt.Errorf("roughing: %s", v.Reason) }
	state.RoughValve = model.ValveOpen
	return state, nil
}

func (c *Controller) WaitForTarget(ctx context.Context) error {
	deadline := c.clock.Now().Add(c.timeout)
	for {
		if err := ctx.Err(); err != nil { return err }
		if c.clock.Now().After(deadline) { return ErrRoughingTimeout }
		reading, err := c.gauges.ReadBase(ctx)
		if err != nil {
			if errors.Is(err, gauge.ErrStaleReading) {
				if err := c.clock.Sleep(ctx, 500*time.Millisecond); err != nil { return err }
				continue
			}
			return err
		}
		if reading.Pressure.Below(c.target) { return nil }
		if err := c.clock.Sleep(ctx, time.Second); err != nil { return err }
	}
}

func (c *Controller) Complete(ctx context.Context, state model.ChamberState) (model.ChamberState, error) {
	if err := c.WaitForTarget(ctx); err != nil { return state, err }
	state.RoughValve = model.ValveClosed
	return state, nil
}
