package interlock

import (
	"fmt"

	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/vacuum"
)

type ValveInterlock struct{ minForeline model.PressureTorr }

func NewValveInterlock(minForeline float64) *ValveInterlock {
	return &ValveInterlock{minForeline: model.PressureTorr(minForeline)}
}

func (v *ValveInterlock) CanOpenRough(state model.ChamberState) model.InterlockVerdict {
	if state.EStop { return model.Deny("estop", "cannot open rough valve under estop") }
	if state.CryoValve == model.ValveOpen { return model.Deny("cryo_open", "close cryo valve before roughing") }
	if state.BakeActive { return model.Deny("bake_active", "bake cycle prevents rough valve open") }
	return model.Allow("rough valve may open")
}

func (v *ValveInterlock) CanOpenCryo(state model.ChamberState) model.InterlockVerdict {
	if state.EStop { return model.Deny("estop", "cannot open cryo valve under estop") }
	if state.RoughValve == model.ValveOpen { return model.Deny("rough_open", "close rough valve before cryo") }
	if !vacuum.ForelineOK(state.Foreline, float64(v.minForeline)) {
		return model.Deny("foreline", fmt.Sprintf("foreline above %.1f Torr", v.minForeline))
	}
	if state.BasePressure.Above(model.PressureTorr(1e-2)) {
		return model.Deny("base_pressure", "base pressure too high for cryo valve")
	}
	return model.Allow("cryo valve may open")
}
