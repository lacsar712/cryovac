package interlock

import (
	"errors"

	"github.com/lacsar712/cryovac/internal/gauge"
)

func ClassifyGauge(err error) string {
	if err == nil {
		return "ok"
	}
	if errors.Is(err, gauge.ErrStaleReading) {
		return "stale_reading"
	}
	return "unknown"
}

func StaleGaugeCheck(err error) error {
	if errors.Is(err, gauge.ErrStaleReading) {
		return err
	}
	return nil
}
