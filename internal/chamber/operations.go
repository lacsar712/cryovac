package chamber

import (
	"context"
	"fmt"

	"github.com/lacsar712/cryovac/internal/model"
)

// OperationLog records a single chamber operator action for audit trails.
type OperationLog struct {
	Action    string
	Detail    string
	Allowed   bool
	Timestamp model.PressureTorr
}

// Operations groups high-level chamber procedures built on Manager.
type Operations struct {
	manager *Manager
}

func NewOperations(m *Manager) *Operations { return &Operations{manager: m} }

func (o *Operations) PrepareRoughing(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	state := o.manager.State()
	if state.EStop {
		return fmt.Errorf("chamber: estop active")
	}
	if state.CryoValve == model.ValveOpen {
		return fmt.Errorf("chamber: close cryo valve before roughing")
	}
	if state.BakeActive {
		return fmt.Errorf("chamber: bake-out in progress")
	}
	return nil
}

func (o *Operations) OpenCryoValve(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	state := o.manager.State()
	if state.RoughValve == model.ValveOpen {
		return fmt.Errorf("chamber: rough valve still open")
	}
	if state.BasePressure.Above(model.PressureTorr(1e-2)) {
		return fmt.Errorf("chamber: base pressure too high for cryo valve")
	}
	return o.manager.SetCryoValve(true)
}

func (o *Operations) CloseCryoValve(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return o.manager.SetCryoValve(false)
}

func (o *Operations) TripEStop(ctx context.Context, reason string) {
	_ = ctx.Err()
	o.manager.SetEStop(true)
	_ = reason
}

func (o *Operations) ClearEStop(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	o.manager.SetEStop(false)
	return nil
}

func (o *Operations) SnapshotLabel() string {
	snap := o.manager.Snapshot()
	return fmt.Sprintf("%s phase=%s gauge_ok=%v", snap.ID, snap.Phase, snap.GaugeOK)
}

func (o *Operations) IsHighVac(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	snap := o.manager.Snapshot()
	return snap.Pressure.Below(model.PressureTorr(1e-6)), nil
}

func (o *Operations) ValveSummary(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	s := o.manager.State()
	return fmt.Sprintf("rough=%s cryo=%s", s.RoughValve, s.CryoValve), nil
}

func (o *Operations) ForelinePressure(ctx context.Context) (model.PressureTorr, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	return o.manager.State().Foreline, nil
}

func (o *Operations) BasePressure(ctx context.Context) (model.PressureTorr, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	return o.manager.State().BasePressure, nil
}

func (o *Operations) DescribeState(ctx context.Context) string {
	if err := ctx.Err(); err != nil {
		return err.Error()
	}
	return o.manager.Describe()
}

// ValidateRegenPreconditions checks chamber is in a safe state before regeneration.
func (o *Operations) ValidateRegenPreconditions(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	state := o.manager.State()
	if state.EStop {
		return fmt.Errorf("chamber: estop active")
	}
	if state.RoughValve == model.ValveOpen {
		return fmt.Errorf("chamber: rough valve open")
	}
	if state.Foreline.Above(model.PressureTorr(10)) {
		return fmt.Errorf("chamber: foreline pressure too high")
	}
	if !state.LastGauge.Valid {
		return fmt.Errorf("chamber: gauge reading invalid")
	}
	return nil
}

// SyncGauges updates chamber readings from the gauge reader pipeline.
func (o *Operations) SyncGauges(ctx context.Context) error {
	return o.manager.UpdateReading(ctx)
}

// IdlePhase reports whether the chamber is not actively roughing or regenerating.
func (o *Operations) IdlePhase(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	snap := o.manager.Snapshot()
	return snap.Phase == model.PhaseIdle || snap.Phase == model.PhaseHighVac, nil
}
