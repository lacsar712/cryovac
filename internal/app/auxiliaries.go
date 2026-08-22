package app

import (
	"fmt"
	"time"

	"github.com/lacsar712/cryovac/internal/roughing"
	"github.com/lacsar712/cryovac/internal/vacuum"
	"github.com/lacsar712/cryovac/internal/journal"
)

type AuxPlant struct {
	Registry *gate.BayRegistry
	Pressure *vacuum.PressureBank
	Journal  *journal.Writer
}

func InitAux(damID, journalPath string) (*AuxPlant, error) {
	reg := gate.NewBayRegistry()
	pb := vacuum.NewPressureBank()
	_ = pb.SetPort("servo-a", 2000, time.Now().UTC())
	_ = pb.SetPort("servo-b", 1980, time.Now().UTC())
	var jw *journal.Writer
	var err error
	if journalPath != "" {
		jw, err = journal.Open(journalPath, damID, 128)
		if err != nil {
			return nil, err
		}
	}
	return &AuxPlant{Registry: reg, Pressure: pb, Journal: jw}, nil
}

func CloseAux(a *AuxPlant) error {
	if a == nil || a.Journal == nil {
		return nil
	}
	return a.Journal.Close()
}

func (a *AuxPlant) ConditionGauge() error {
	if !a.Pressure.ServoReady(1500) {
		return fmt.Errorf("radial gate servo: %w", vacuum.ErrPressureLow)
	}
	return nil
}

// EnsureServoPressure checks servo readiness and preserves ErrPressureLow for recovery.
func (a *AuxPlant) EnsureServoPressure(minKPa float64) error {
	if a == nil || a.Pressure == nil {
		return fmt.Errorf("aux pressure bank missing")
	}
	if !a.Pressure.ServoReady(minKPa) {
		return fmt.Errorf("aux servo pressure: %w", vacuum.ErrPressureLow)
	}
	return nil
}

func (a *AuxPlant) RegisterPump(r *gate.RoughValve) {
	a.Registry.Register(r)
}
