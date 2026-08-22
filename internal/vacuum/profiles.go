package vacuum

import "github.com/lacsar712/cryovac/internal/model"

// Profile summarizes expected pressure bands for each chamber operating regime.
type Profile struct {
	Name       string
	MinForeline model.PressureTorr
	MaxBase     model.PressureTorr
	AllowRough  bool
	AllowRegen  bool
}

func DefaultProfiles() []Profile {
	return []Profile{
		{Name: "atm_vent", MinForeline: 100, MaxBase: 760, AllowRough: false, AllowRegen: false},
		{Name: "roughing", MinForeline: 0.5, MaxBase: 1e-2, AllowRough: true, AllowRegen: false},
		{Name: "high_vac", MinForeline: 0.1, MaxBase: 1e-6, AllowRough: false, AllowRegen: true},
		{Name: "cryo_regen", MinForeline: 0.1, MaxBase: 1e-3, AllowRough: false, AllowRegen: true},
	}
}

// MatchProfile returns the first profile matching foreline and base pressures.
func MatchProfile(fore, base model.PressureTorr) (Profile, bool) {
	for _, p := range DefaultProfiles() {
		if fore.Above(p.MinForeline) && base.Below(p.MaxBase) {
			return p, true
		}
	}
	return Profile{}, false
}

// RegenReady reports whether pressures are within cryo regeneration band.
func RegenReady(fore, base model.PressureTorr) bool {
	p, ok := MatchProfile(fore, base)
	return ok && p.AllowRegen
}

// RoughingReady reports whether roughing is permitted for current pressures.
func RoughingReady(fore, base model.PressureTorr) bool {
	p, ok := MatchProfile(fore, base)
	return ok && p.AllowRough
}

// DescribeProfile returns a human-readable label for diagnostics panels.
func DescribeProfile(fore, base model.PressureTorr) string {
	if p, ok := MatchProfile(fore, base); ok {
		return p.Name
	}
	return "unknown"
}
