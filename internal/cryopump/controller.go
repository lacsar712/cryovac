// Package cryopump provides hydraulic lift side-effect emission for radial gates.
package cryopump

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
)

var (
	ErrCryopumpOverrun   = errors.New("cryopump: target overrun")
	ErrCryopumpCancelled = errors.New("cryopump: operation cancelled")
	ErrCryopumpArming    = errors.New("cryopump: arming failed")
)

// Emitter emits cryopump side effects when the gate FSM permits.
type Emitter interface {
	Emit(ctx context.Context, cmd model.CryopumpCommand) error
}

// CountingEmitter records emissions for diagnostics.
type CountingEmitter struct {
	mu    sync.Mutex
	count int64
	last  model.CryopumpCommand
}

// NewCountingEmitter creates a cryopump emitter.
func NewCountingEmitter(seed int64) *CountingEmitter {
	return &CountingEmitter{count: seed}
}

// Emit applies a cryopump pulse when context is live.
func (e *CountingEmitter) Emit(ctx context.Context, cmd model.CryopumpCommand) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("cryopump emit: %w", ctx.Err())
	default:
	}
	if cmd.TargetKN <= 0 {
		return fmt.Errorf("cryopump emit: %w", ErrCryopumpArming)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.count++
	e.last = cmd
	return nil
}

// Count returns emission count.
func (e *CountingEmitter) Count() int64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.count
}

// LastCommand returns the most recent command copy.
func (e *CountingEmitter) LastCommand() model.CryopumpCommand {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.last
}

// Controller drives cryopump lifecycle for regen operations.
type Controller struct {
	mu      sync.Mutex
	emitter Emitter
	maxKN   float64
	maxRate float64
	phase   model.CryopumpPhase
	cycles  int64
	aborted atomic.Bool
}

// NewController builds a cryopump controller.
func NewController(em Emitter, maxKN, maxRate float64) *Controller {
	return &Controller{emitter: em, maxKN: maxKN, maxRate: maxRate, phase: model.CryopumpIdle}
}

// Phase returns current cryopump phase.
func (c *Controller) Phase() model.CryopumpPhase {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.phase
}

// Lift runs a cryopump cycle respecting context cancellation.
func (c *Controller) Lift(ctx context.Context, cmd model.CryopumpCommand) (model.CryopumpResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if cmd.TargetKN > c.maxKN {
		c.phase = model.CryopumpAborted
		return model.CryopumpResult{
			OperationID: cmd.OperationID, Phase: model.CryopumpAborted,
			Message: "over max kn", CompletedAt: time.Now().UTC(),
		}, fmt.Errorf("cryopump lift: %w", ErrCryopumpOverrun)
	}

	select {
	case <-ctx.Done():
		c.phase = model.CryopumpAborted
		return model.CryopumpResult{
			OperationID: cmd.OperationID, Phase: model.CryopumpAborted, Cancelled: true,
			Message: ctx.Err().Error(), CompletedAt: time.Now().UTC(),
		}, fmt.Errorf("cryopump lift: %w", ErrCryopumpCancelled)
	default:
	}

	c.phase = model.CryopumpArming
	if c.emitter == nil {
		return model.CryopumpResult{
			OperationID: cmd.OperationID, Phase: model.CryopumpAborted,
			Message: "no emitter", CompletedAt: time.Now().UTC(),
		}, fmt.Errorf("cryopump lift: %w", ErrCryopumpArming)
	}

	c.phase = model.CryopumpLifting
	if err := c.emitter.Emit(ctx, cmd); err != nil {
		c.phase = model.CryopumpAborted
		return model.CryopumpResult{
			OperationID: cmd.OperationID, Phase: model.CryopumpAborted,
			Message: err.Error(), CompletedAt: time.Now().UTC(),
		}, fmt.Errorf("cryopump lift emit: %w", err)
	}

	c.phase = model.CryopumpHolding
	c.cycles++
	return model.CryopumpResult{
		OperationID: cmd.OperationID, Phase: model.CryopumpHolding,
		AppliedKN: cmd.TargetKN, Emitted: true, CompletedAt: time.Now().UTC(),
		Message: "ok",
	}, nil
}

// Abort forces aborted phase.
func (c *Controller) Abort() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.phase = model.CryopumpAborted
	c.aborted.Store(true)
}

// Idle resets to idle.
func (c *Controller) Idle() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.phase = model.CryopumpIdle
	c.aborted.Store(false)
}

// Cycles returns successful lift count.
func (c *Controller) Cycles() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cycles
}
