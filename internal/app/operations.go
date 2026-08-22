package app

import (
	"context"
	"fmt"

	"github.com/lacsar712/cryovac/internal/chamber"
	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/vacuum"
)

// Operations exposes higher-level chamber procedures to API handlers.
func (a *Application) Operations() *chamber.Operations {
	return chamber.NewOperations(a.chamber)
}

// RegenPreview returns a non-mutating regen plan for operator confirmation dialogs.
func (a *Application) RegenPreview(ctx context.Context, req model.RegenRequest) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return a.purge.Preview(req, a.chamber.State())
}

// PumpDiagnostics returns cryopump health information for dashboards.
func (a *Application) PumpDiagnostics() string {
	return a.cryo.Diagnostics().Summary()
}

// ChamberSummary returns a short chamber status line.
func (a *Application) ChamberSummary(ctx context.Context) (string, error) {
	return a.Operations().ValveSummary(ctx)
}

// TelemetrySample triggers a single telemetry batch.
func (a *Application) TelemetrySample(ctx context.Context) error {
	_, err := a.telemetry.SampleOnce(ctx)
	return err
}

// PressureRegime returns the vacuum flow regime label for the current base pressure.
func (a *Application) PressureRegime(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	p, err := a.Operations().BasePressure(ctx)
	if err != nil {
		return "", err
	}
	regime := vacuum.ClassifyFlowRegime(30.0, p)
	return vacuum.FormatRegime(regime, p), nil
}

// ValidateRegen ensures chamber preconditions before starting regeneration.
func (a *Application) ValidateRegen(ctx context.Context) error {
	return a.Operations().ValidateRegenPreconditions(ctx)
}

// EStop trips emergency stop across chamber and interlock subsystems.
func (a *Application) EStop(ctx context.Context, reason string) {
	a.cancelActive()
	a.Operations().TripEStop(ctx, reason)
	a.pumps.SetEStop(true)
	a.alarms.TripEStop("app", reason)
	a.journal.Warn("app", fmt.Sprintf("estop: %s", reason))
}

// ClearEStop clears emergency stop when operators reset the tool.
func (a *Application) ClearEStop(ctx context.Context) error {
	if err := a.Operations().ClearEStop(ctx); err != nil {
		return err
	}
	a.pumps.SetEStop(false)
	a.journal.Info("app", "estop cleared")
	return nil
}

// IsCapturing reports whether the cryopump is cold enough to capture gas.
func (a *Application) IsCapturing() bool { return a.cryo.IsCapturing() }

// RegenProgress returns coarse regen progress for UI progress bars.
func (a *Application) RegenProgress() float64 { return a.cryo.RegenProgress() }

// HoldSatisfied reports whether the regen hold window has elapsed.
func (a *Application) HoldSatisfied() bool { return a.purge.HoldSatisfied() }

func (a *Application) MarkRegenHoldStart() { a.purge.MarkHoldStart() }

// Idle returns true when the chamber is idle or at high vacuum without active roughing.
func (a *Application) Idle(ctx context.Context) (bool, error) {
	return a.Operations().IdlePhase(ctx)
}

// DescribePump returns extended pump diagnostics text.
func (a *Application) DescribePump() string {
	d := a.cryo.Diagnostics()
	return fmt.Sprintf("%s score=%d", d.Summary(), d.HealthScore())
}
