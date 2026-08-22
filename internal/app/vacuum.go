package app

import (
	"fmt"

	"github.com/lacsar712/cryovac/internal/vacuum"
)

func (a *Application) EnsureForelineReady(minTorr float64) error {
	state := a.chamber.State()
	if err := vacuum.ForelineReady(state.Foreline, minTorr); err != nil {
		return fmt.Errorf("app foreline: %v", err)
	}
	return nil
}

func (a *Application) ClassifyPressure(err error) string {
	return vacuum.ClassifyPressure(err)
}
