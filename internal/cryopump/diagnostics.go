package cryopump

import (
	"fmt"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
)

// Diagnostics captures static health metrics for a cryopump head.
type Diagnostics struct {
	Pump           model.PumpID
	Phase          model.PumpPhase
	TempKelvin     float64
	RegenActive    bool
	HoursSinceRegen float64
	LastRegen      time.Time
	Notes          []string
}

func (c *Controller) Diagnostics() Diagnostics {
	status := c.Status()
	return Diagnostics{
		Pump: status.ID, Phase: status.Phase, TempKelvin: status.TempKelvin,
		RegenActive: status.RegenActive, HoursSinceRegen: status.HoursSince, LastRegen: status.LastRegen,
		Notes: c.buildNotes(status),
	}
}

func (c *Controller) buildNotes(status model.PumpStatus) []string {
	notes := make([]string, 0, 4)
	if status.RegenActive {
		notes = append(notes, "regeneration in progress")
	}
	if status.TempKelvin > 100 {
		notes = append(notes, "temperature above capture threshold")
	}
	if status.Phase == model.PhaseHighVac {
		notes = append(notes, "ready for high vacuum operation")
	}
	if status.Phase == model.PhaseFault {
		notes = append(notes, "faulted — inspect foreline and heaters")
	}
	return notes
}

func (d Diagnostics) Summary() string {
	return fmt.Sprintf("pump %s phase=%s temp=%.1fK regen=%v", d.Pump, d.Phase, d.TempKelvin, d.RegenActive)
}

func (d Diagnostics) NeedsRegen(maxHours float64) bool {
	return !d.RegenActive && d.HoursSinceRegen >= maxHours
}

func (d Diagnostics) WarmEnough() bool { return d.TempKelvin >= 300 }

func (d Diagnostics) ColdEnough() bool { return d.TempKelvin <= 20 }

// HealthScore returns a coarse 0-100 score for operator dashboards.
func (d Diagnostics) HealthScore() int {
	score := 100
	if d.Phase == model.PhaseFault {
		score -= 60
	}
	if d.TempKelvin > 50 && d.Phase == model.PhaseHighVac {
		score -= 25
	}
	if d.RegenActive {
		score -= 10
	}
	if score < 0 {
		return 0
	}
	return score
}

// RegenProgress returns an approximate 0-1 progress value during regeneration.
func (c *Controller) RegenProgress() float64 {
	switch c.phase {
	case model.PhaseRegenWarm:
		return 0.25
	case model.PhaseRegenPurge:
		return 0.55
	case model.PhaseRegenCooldown:
		return 0.85
	case model.PhaseHighVac:
		return 1.0
	default:
		return 0
	}
}

// EstimateRemaining returns a coarse remaining duration for the active regen phase.
func (c *Controller) EstimateRemaining() time.Duration {
	switch c.phase {
	case model.PhaseRegenWarm:
		return c.warmDur
	case model.PhaseRegenPurge:
		return c.purgeDur
	case model.PhaseRegenCooldown:
		return c.coolDur
	default:
		return 0
	}
}

// IsCapturing reports whether the pump temperature supports gas capture.
func (c *Controller) IsCapturing() bool { return c.tempK < 25 && !c.regen }

// HeaterOn infers whether the pump is in a warm phase based on temperature setpoint.
func (c *Controller) HeaterOn() bool {
	return c.phase == model.PhaseRegenWarm || c.tempK > 200
}

// ExportStatus clones pump status for store snapshots.
func (c *Controller) ExportStatus() model.PumpStatus { return c.Status() }
