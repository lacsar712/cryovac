package cryopump

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/model"
)

type Controller struct {
	id model.PumpID
	clock clock.ProcessClock
	emitter *Emitter
	phase model.PumpPhase
	tempK float64
	regen bool
	started time.Time
	warmDur, purgeDur, coolDur time.Duration
}

func NewController(id model.PumpID, clk clock.ProcessClock, em *Emitter, warm, purge, cool time.Duration) *Controller {
	return &Controller{id: id, clock: clk, emitter: em, phase: model.PhaseIdle, tempK: 300, warmDur: warm, purgeDur: purge, coolDur: cool}
}

func (c *Controller) Status() model.PumpStatus {
	return model.PumpStatus{ID: c.id, Phase: c.phase, TempKelvin: c.tempK, RegenActive: c.regen, LastRegen: c.started}
}

func (c *Controller) Start(ctx context.Context) error {
	if c.regen { return ErrRegenActive }
	c.regen = true
	c.started = c.clock.Now()
	c.phase = model.PhaseRegenWarm
	if c.emitter != nil { return c.emitter.Emit(ctx, c.Status()) }
	return nil
}

func (c *Controller) AdvanceWarm(ctx context.Context) error {
	if err := c.clock.Sleep(ctx, c.warmDur); err != nil { return err }
	c.phase = model.PhaseRegenPurge
	return c.emit(ctx)
}

func (c *Controller) AdvancePurge(ctx context.Context) error {
	if err := c.clock.Sleep(ctx, c.purgeDur); err != nil { return err }
	c.phase = model.PhaseRegenCooldown
	return c.emit(ctx)
}

func (c *Controller) AdvanceCooldown(ctx context.Context) error {
	if err := c.clock.Sleep(ctx, c.coolDur); err != nil { return err }
	c.phase = model.PhaseHighVac
	c.regen = false
	return c.emit(ctx)
}

func (c *Controller) Abort(ctx context.Context) error {
	c.regen = false
	c.phase = model.PhaseIdle
	return c.emit(ctx)
}

func (c *Controller) emit(ctx context.Context) error {
	if c.emitter == nil { return nil }
	return c.emitter.Emit(ctx, c.Status())
}

func (c *Controller) Describe() string {
	return fmt.Sprintf("cryopump %s phase=%s", c.id, c.phase)
}
