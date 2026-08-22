package vacuum

import (
	"fmt"
	"math"

	"github.com/lacsar712/cryovac/internal/model"
)

const (
	AtmTorr       = 760.0
	HighVacTorr   = 1e-6
	RoughTarget   = 1e-3
	ForelineLimit = 5.0
)

func ConductanceLoss(base model.PressureTorr, openness float64) model.PressureTorr {
	if openness <= 0 {
		return base
	}
	if openness >= 1 {
		return base
	}
	return model.PressureTorr(float64(base) / openness)
}

func LogMeanPressure(a, b model.PressureTorr) model.PressureTorr {
	la := math.Log10(math.Max(float64(a), 1e-12))
	lb := math.Log10(math.Max(float64(b), 1e-12))
	return model.PressureTorr(math.Pow(10, (la+lb)/2))
}

func DecadeDrop(high, low model.PressureTorr) float64 {
	if low <= 0 || high <= 0 {
		return 0
	}
	return math.Log10(float64(high) / float64(low))
}

func ValidateRoughTarget(current, target model.PressureTorr) error {
	if current.Above(target) {
		return fmt.Errorf("vacuum: pressure %s above rough target %s", current, target)
	}
	return nil
}

func IsHighVac(p model.PressureTorr) bool { return p.Below(HighVacTorr) }

func ForelineOK(p model.PressureTorr, limit float64) bool { return float64(p) <= limit }

func PumpDownETA(current, target model.PressureTorr, ratePerMinute float64) float64 {
	if ratePerMinute <= 0 || current <= target {
		return 0
	}
	ratio := float64(current) / float64(target)
	if ratio <= 1 {
		return 0
	}
	return math.Log(ratio) / ratePerMinute
}

// ClassifyRegime returns a human-readable vacuum regime label for telemetry tagging.
func ClassifyRegime(p model.PressureTorr) string {
	switch {
	case p.Above(model.PressureTorr(1)):
		return "rough"
	case p.Above(model.PressureTorr(1e-3)):
		return "medium_vac"
	case p.Above(HighVacTorr):
		return "high_vac"
	default:
		return "ultra_high_vac"
	}
}

// LeakRate estimates apparent leak rate from two pressure samples and elapsed seconds.
func LeakRate(p1, p2 model.PressureTorr, volumeL, elapsedSec float64) float64 {
	if elapsedSec <= 0 || volumeL <= 0 {
		return 0
	}
	delta := float64(p2) - float64(p1)
	return delta * volumeL / elapsedSec
}
