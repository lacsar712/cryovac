package vacuum

import (
	"math"

	"github.com/lacsar712/cryovac/internal/model"
)

func MolecularFlowConductance(diameterCM, lengthCM float64, tempKelvin float64) float64 {
	if diameterCM <= 0 || lengthCM <= 0 || tempKelvin <= 0 {
		return 0
	}
	return 3.7 * math.Pow(diameterCM, 3) / lengthCM * math.Sqrt(tempKelvin/293.0)
}

func EffectivePumpSpeed(pumpLPerS, conductanceLPerS float64) float64 {
	if pumpLPerS <= 0 || conductanceLPerS <= 0 {
		return 0
	}
	return 1.0 / (1.0/pumpLPerS + 1.0/conductanceLPerS)
}

func PressureRatioFromConductance(pumpSpeed, conductance, gasLoad float64) float64 {
	if gasLoad <= 0 {
		return 1
	}
	downstream := gasLoad / pumpSpeed
	upstream := gasLoad / conductance
	if downstream <= 0 {
		return 1
	}
	return upstream / downstream
}

func ChamberVolumeLiters(diameterCM, heightCM float64) float64 {
	r := diameterCM / 2.0
	return math.Pi * r * r * heightCM
}

func TimeConstant(volumeL, speedLPerS float64) float64 {
	if speedLPerS <= 0 {
		return 0
	}
	return volumeL / speedLPerS
}

func ProjectPressure(p0, target model.PressureTorr, elapsedSec, tauSec float64) model.PressureTorr {
	if tauSec <= 0 {
		return p0
	}
	ratio := math.Exp(-elapsedSec / tauSec)
	p := float64(p0) - (float64(p0)-float64(target))*ratio
	if p < float64(target) {
		return target
	}
	return model.PressureTorr(p)
}

// SeriesConductance combines two conductances in series.
func SeriesConductance(c1, c2 float64) float64 {
	if c1 <= 0 || c2 <= 0 {
		return 0
	}
	return 1.0 / (1.0/c1 + 1.0/c2)
}

// ParallelConductance combines two conductances in parallel.
func ParallelConductance(c1, c2 float64) float64 { return c1 + c2 }
