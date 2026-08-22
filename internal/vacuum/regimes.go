package vacuum

import (
	"fmt"
	"math"

	"github.com/lacsar712/cryovac/internal/model"
)

// Regime describes the dominant gas flow physics for a pressure band.
type Regime string

const (
	RegimeViscous   Regime = "viscous"
	RegimeMolecular Regime = "molecular"
	RegimeTransition Regime = "transition"
)

// ClassifyFlowRegime estimates flow regime from chamber diameter and pressure.
func ClassifyFlowRegime(diameterCM float64, pressure model.PressureTorr) Regime {
	// Mean free path lambda ~ 5/P (cm) rough air estimate at room temperature.
	mfp := 5.0 / math.Max(float64(pressure), 1e-12)
	kn := mfp / math.Max(diameterCM, 1e-6)
	switch {
	case kn < 0.01:
		return RegimeViscous
	case kn > 1.0:
		return RegimeMolecular
	default:
		return RegimeTransition
	}
}

// MeanFreePathCM returns a coarse mean-free-path estimate in centimeters.
func MeanFreePathCM(pressure model.PressureTorr) float64 {
	return 5.0 / math.Max(float64(pressure), 1e-12)
}

// ThroughputTorrLPerS computes gas throughput from pressure and pump speed.
func ThroughputTorrLPerS(pressure model.PressureTorr, speedLPerS float64) float64 {
	return float64(pressure) * speedLPerS
}

// RequiredSpeedForTarget returns pump speed needed to hold target pressure at given gas load.
func RequiredSpeedForTarget(target model.PressureTorr, gasLoadTorrLPerS float64) float64 {
	if target <= 0 {
		return 0
	}
	return gasLoadTorrLPerS / float64(target)
}

// CrossoverPressure estimates the pressure where two pumps hand off effectively.
func CrossoverPressure(primarySpeed, boosterSpeed float64) model.PressureTorr {
	if primarySpeed <= 0 || boosterSpeed <= 0 {
		return 0
	}
	ratio := primarySpeed / boosterSpeed
	return model.PressureTorr(math.Max(1e-6, ratio*1e-3))
}

// BakeoutGasLoad models desorption gas load decay during chamber bake-out.
func BakeoutGasLoad(initialTorrLPerS, elapsedHours, tauHours float64) float64 {
	if tauHours <= 0 {
		return initialTorrLPerS
	}
	return initialTorrLPerS * math.Exp(-elapsedHours/tauHours)
}

// ForelineProtectionRequired returns true when base pressure requires keeping foreline isolated.
func ForelineProtectionRequired(base, limit model.PressureTorr) bool {
	return base.Above(limit)
}

// FormatRegime returns operator-facing text for dashboards.
func FormatRegime(r Regime, p model.PressureTorr) string {
	return fmt.Sprintf("%s @ %s", r, p)
}

// PumpDownSteps yields decade targets from atmosphere toward high vacuum.
func PumpDownSteps(from, to model.PressureTorr) []model.PressureTorr {
	if from <= to {
		return []model.PressureTorr{to}
	}
	steps := make([]model.PressureTorr, 0, 8)
	current := float64(from)
	target := float64(to)
	for current > target*10 {
		current /= 10
		steps = append(steps, model.PressureTorr(current))
	}
	steps = append(steps, model.PressureTorr(target))
	return steps
}

// IsolationMargin returns ratio between measured pressure and interlock threshold.
func IsolationMargin(measured, threshold model.PressureTorr) float64 {
	if threshold <= 0 {
		return 0
	}
	return float64(measured) / float64(threshold)
}

// CryoCaptureProbability is a coarse model of cryopump capture vs species mass.
func CryoCaptureProbability(relativeMass float64) float64 {
	if relativeMass <= 0 {
		return 0
	}
	return math.Min(0.99, 0.35+0.15*math.Log(relativeMass))
}

// RegenGasRelease estimates gas burst during cryopump regen warm phase.
func RegenGasRelease(adsorbedTorrL, warmFraction float64) float64 {
	if warmFraction < 0 {
		warmFraction = 0
	}
	if warmFraction > 1 {
		warmFraction = 1
	}
	return adsorbedTorrL * warmFraction
}

// ValveConductanceFactor scales effective conductance when a valve is partially open.
func ValveConductanceFactor(openPercent float64) float64 {
	if openPercent <= 0 {
		return 0
	}
	if openPercent >= 100 {
		return 1
	}
	return openPercent / 100.0
}

// UltrahighVacuumThreshold is the canonical UHV boundary used for telemetry tagging.
const UltrahighVacuumThreshold = 1e-9

// IsUHV reports whether pressure is in the ultrahigh vacuum band.
func IsUHV(p model.PressureTorr) bool { return p.Below(model.PressureTorr(UltrahighVacuumThreshold)) }
