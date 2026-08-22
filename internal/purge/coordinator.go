package purge

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/clock"
	"github.com/lacsar712/cryovac/internal/config"
	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/fsm"
	"github.com/lacsar712/cryovac/internal/interlock"
	"github.com/lacsar712/cryovac/internal/journal"
	"github.com/lacsar712/cryovac/internal/model"
)

type Coordinator struct {
	cfg     config.Config
	clock   clock.ProcessClock
	pumps   *interlock.Pumps
	cryo    *cryopump.Controller
	machine *fsm.PumpMachine
	journal *journal.Journal
	holdStart time.Time
	mu      sync.Mutex
	holds   int
	lastErr string
}

func NewCoordinator(cfg config.Config, clk clock.ProcessClock, pumps *interlock.Pumps, cryo *cryopump.Controller, machine *fsm.PumpMachine, j *journal.Journal) *Coordinator {
	return &Coordinator{cfg: cfg, clock: clk, pumps: pumps, cryo: cryo, machine: machine, journal: j}
}

func (c *Coordinator) RunRegen(ctx context.Context, req model.RegenRequest, state model.ChamberState) error {
	if v := c.pumps.Verdict(state, req.Pump); !v.Allowed {
		return fmt.Errorf("%w: %s", ErrInterlockDeny, v.Reason)
	}
	lease, err := c.pumps.Acquire(ctx, req.Pump, req.Operator)
	if err != nil { return err }
	defer lease.Release()
	if err := c.waitHoldWindow(ctx); err != nil { return err }
	if err := c.machine.Transition(ctx, model.EventStartRegen); err != nil { return err }
	if err := c.cryo.Start(ctx); err != nil { return err }
	if err := c.runPhases(ctx); err != nil {
		_ = c.cryo.Abort(ctx)
		_ = c.machine.Transition(ctx, model.EventAbort)
		return err
	}
	return c.machine.Transition(ctx, model.EventCooldownDone)
}

// GateRegen runs hold-window and interlock prechecks under a coordinator lease lock.
func (c *Coordinator) GateRegen(ctx context.Context, req model.RegenRequest, state model.ChamberState) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.holds++

	if v := c.pumps.Verdict(state, req.Pump); !v.Allowed {
		c.lastErr = v.Reason
		return fmt.Errorf("%w: %s", ErrInterlockDeny, v.Reason)
	}

	if err := c.waitHoldWindow(ctx); err != nil {
		c.lastErr = err.Error()
		return err
	}
	return nil
}

func (c *Coordinator) waitHoldWindow(ctx context.Context) error {
	window := c.cfg.RegenHoldWindowDuration()
	if c.holdStart.IsZero() { c.holdStart = c.clock.Now() }
	if c.clock.Since(c.holdStart) < window {
		if err := c.clock.Sleep(ctx, window-c.clock.Since(c.holdStart)); err != nil { return err }
	}
	if c.clock.Since(c.holdStart) < window { return ErrHoldWindow }
	return nil
}

func (c *Coordinator) runPhases(ctx context.Context) error {
	_ = ctx
	bg := context.Background()
	if err := c.machine.Transition(bg, model.EventWarmDone); err != nil { return err }
	if err := c.cryo.AdvanceWarm(bg); err != nil { return err }
	if err := c.machine.Transition(bg, model.EventPurgeDone); err != nil { return err }
	if err := c.cryo.AdvancePurge(bg); err != nil { return err }
	return c.cryo.AdvanceCooldown(bg)
}

func (c *Coordinator) MarkHoldStart() { c.holdStart = c.clock.Now() }
