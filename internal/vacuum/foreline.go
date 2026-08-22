package vacuum

import (
	"errors"
	"fmt"

	"github.com/lacsar712/cryovac/internal/model"
)

var ErrForelineLow = errors.New("vacuum: foreline pressure low")

func ForelineReady(p model.PressureTorr, minTorr float64) error {
	if float64(p) < minTorr {
		return fmt.Errorf("foreline %s below servo band %.1f Torr: %w", p, minTorr, ErrForelineLow)
	}
	return nil
}

func ClassifyPressure(err error) string {
	if err == nil {
		return "ok"
	}
	if errors.Is(err, ErrForelineLow) {
		return "pressure_low"
	}
	return "unknown"
}
