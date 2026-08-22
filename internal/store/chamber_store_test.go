package store_test

import (
	"testing"

	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/store"
)

func TestChamberStoreSnapshotDeepCopy(t *testing.T) {
	st := store.NewChamberStore("CH-1")
	st.UpdatePump(model.PumpStatus{ID: "CRYO-1", Phase: model.PhaseHighVac, TempKelvin: 12})

	snap := st.Snapshot()
	snap.Pumps["CRYO-1"] = model.PumpStatus{ID: "CRYO-1", Phase: model.PhaseFault}

	live := st.Snapshot()
	if live.Pumps["CRYO-1"].Phase != model.PhaseHighVac {
		t.Fatalf("snapshot mutation leaked into store: got %s want %s", live.Pumps["CRYO-1"].Phase, model.PhaseHighVac)
	}
}

func TestChamberStoreApplyClones(t *testing.T) {
	st := store.NewChamberStore("CH-2")
	state := model.NewChamberState("CH-2")
	state.BasePressure = model.PressureTorr(1e-6)
	st.Apply(state)

	state.BasePressure = model.PressureTorr(5)
	got := st.Snapshot()
	if got.BasePressure != model.PressureTorr(1e-6) {
		t.Fatalf("Apply did not clone input state")
	}
}
