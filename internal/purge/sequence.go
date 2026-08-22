package purge

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
)

// SequenceStep names a purge coordinator phase for operator messaging.
type SequenceStep string

const (
	StepHold    SequenceStep = "hold_window"
	StepWarm    SequenceStep = "warm"
	StepPurge   SequenceStep = "purge"
	StepCool    SequenceStep = "cooldown"
	StepComplete SequenceStep = "complete"
)

// SequencePlan documents the ordered regen sequence shown in operator runbooks.
type SequencePlan struct {
	HoldWindow time.Duration
	Warm       time.Duration
	Purge      time.Duration
	Cooldown   time.Duration
}

func DefaultSequencePlan(hold, warm, purge, cool time.Duration) SequencePlan {
	return SequencePlan{HoldWindow: hold, Warm: warm, Purge: purge, Cooldown: cool}
}

func (p SequencePlan) Total() time.Duration {
	return p.HoldWindow + p.Warm + p.Purge + p.Cooldown
}

func (p SequencePlan) Steps() []SequenceStep {
	return []SequenceStep{StepHold, StepWarm, StepPurge, StepCool, StepComplete}
}

func (p SequencePlan) Describe() string {
	return fmt.Sprintf("hold=%s warm=%s purge=%s cool=%s", p.HoldWindow, p.Warm, p.Purge, p.Cooldown)
}

// Preview returns human-readable milestones for a regen request without executing it.
func (c *Coordinator) Preview(req model.RegenRequest, state model.ChamberState) ([]string, error) {
	if req.Pump == "" {
		return nil, fmt.Errorf("purge: pump id required")
	}
	verdict := c.pumps.Verdict(state, req.Pump)
	if !verdict.Allowed {
		return nil, fmt.Errorf("%w: %s", ErrInterlockDeny, verdict.Reason)
	}
	plan := DefaultSequencePlan(c.cfg.RegenHoldWindowDuration(), c.cfg.WarmupDuration, c.cfg.PurgeDuration, c.cfg.CooldownDuration)
	out := []string{
		fmt.Sprintf("operator %s requested regen on %s", req.Operator, req.Pump),
		fmt.Sprintf("hold window %s", plan.HoldWindow),
		fmt.Sprintf("warm %s then purge %s", plan.Warm, plan.Purge),
		fmt.Sprintf("cooldown %s", plan.Cooldown),
	}
	return out, nil
}

// ElapsedHold reports how much of the configured hold window has elapsed.
func (c *Coordinator) ElapsedHold() time.Duration {
	if c.holdStart.IsZero() {
		return 0
	}
	return c.clock.Since(c.holdStart)
}

// HoldSatisfied returns true when the regen hold window has been met.
func (c *Coordinator) HoldSatisfied() bool {
	return c.ElapsedHold() >= c.cfg.RegenHoldWindowDuration()
}

// AbortRequested is a cooperative cancellation helper for upstream contexts.
func AbortRequested(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	default:
		return false
	}
}

// StepLabel maps internal phases to operator sequence labels.
func StepLabel(phase model.PumpPhase) SequenceStep {
	switch phase {
	case model.PhaseRegenWarm:
		return StepWarm
	case model.PhaseRegenPurge:
		return StepPurge
	case model.PhaseRegenCooldown:
		return StepCool
	case model.PhaseHighVac:
		return StepComplete
	default:
		return StepHold
	}
}

// FormatSequence returns a single-line sequence summary for journal entries.
func FormatSequence(req model.RegenRequest, plan SequencePlan) string {
	return fmt.Sprintf("regen %s by %s (%s)", req.Pump, req.Operator, plan.Describe())
}

// CooldownRemaining estimates cooldown time left using configured duration.
func (c *Coordinator) CooldownRemaining(phase model.PumpPhase) time.Duration {
	if phase != model.PhaseRegenCooldown {
		return 0
	}
	return c.cfg.CooldownDuration
}

// InterlockSnapshot returns the latest pump interlock verdict without acquiring a lease.
func (c *Coordinator) InterlockSnapshot(state model.ChamberState, pump model.PumpID) model.InterlockVerdict {
	return c.pumps.Verdict(state, pump)
}
