package vacuum_test

import (
	"testing"

	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/vacuum"
)

func TestRegenReadyHighVacBand(t *testing.T) {
	if !vacuum.RegenReady(model.PressureTorr(0.2), model.PressureTorr(1e-6)) {
		t.Fatal("expected regen ready in high vac band")
	}
}

func TestRoughingReadyRejectsAtm(t *testing.T) {
	if vacuum.RoughingReady(model.PressureTorr(200), model.PressureTorr(500)) {
		t.Fatal("atm vent should not allow roughing profile")
	}
}

func TestMatchProfileRoughing(t *testing.T) {
	p, ok := vacuum.MatchProfile(model.PressureTorr(2), model.PressureTorr(1e-3))
	if !ok || p.Name != "roughing" {
		t.Fatalf("profile=%+v ok=%v", p, ok)
	}
}
