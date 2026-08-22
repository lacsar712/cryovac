package cryopump

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
)

type RegenPlan struct {
	PumpID   model.PumpID
	Warm     time.Duration
	Purge    time.Duration
	Cooldown time.Duration
}

func NewRegenPlan(pump model.PumpID, warm, purge, cool time.Duration) RegenPlan {
	return RegenPlan{PumpID: pump, Warm: warm, Purge: purge, Cooldown: cool}
}

func (p RegenPlan) TotalDuration() time.Duration { return p.Warm + p.Purge + p.Cooldown }

func (p RegenPlan) Validate() error {
	if p.PumpID == "" {
		return fmt.Errorf("cryopump: plan pump id required")
	}
	if p.Warm <= 0 || p.Purge <= 0 || p.Cooldown <= 0 {
		return fmt.Errorf("cryopump: plan durations must be positive")
	}
	return nil
}

func (p RegenPlan) Execute(ctx context.Context, ctl *Controller) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if err := ctl.Start(ctx); err != nil {
		return err
	}
	if err := ctl.AdvanceWarm(ctx); err != nil {
		return err
	}
	if err := ctl.AdvancePurge(ctx); err != nil {
		return err
	}
	return ctl.AdvanceCooldown(ctx)
}
