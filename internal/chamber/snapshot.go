package chamber

import (
	"time"

	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/vacuum"
)

type SnapshotBuilder struct{ chamberID model.ChamberID }

func NewSnapshotBuilder(id model.ChamberID) *SnapshotBuilder { return &SnapshotBuilder{chamberID: id} }

func (b *SnapshotBuilder) Build(state model.ChamberState, updatedAt time.Time) model.ChamberSnapshot {
	phase := model.PhaseIdle
	if state.RoughValve == model.ValveOpen { phase = model.PhaseRoughing }
	if vacuum.IsHighVac(state.BasePressure) { phase = model.PhaseHighVac }
	return model.ChamberSnapshot{
		ID: b.chamberID, Pressure: state.BasePressure, Phase: phase,
		RoughValve: state.RoughValve, CryoValve: state.CryoValve,
		GaugeOK: state.LastGauge.Valid && !state.LastGauge.Stale,
		EStopActive: state.EStop, UpdatedAt: updatedAt,
	}
}
