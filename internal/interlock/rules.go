// Package interlock evaluates pre-regen gauge safety gates.
package interlock

import (
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
)

type Pumps struct {
	mu            sync.RWMutex
	estop         bool
	trashRackClear bool
	servoReady    bool
	powerOK       bool
	purgeOK       bool
	strict        bool
	lastEval      time.Time
	lastDecision  model.InterlockDecision
}

func NewPumps(strict bool) *Pumps {
	return &Pumps{trashRackClear: true, servoReady: true, powerOK: true, purgeOK: true, strict: strict}
}

func (g *Pumps) SetEStop(v bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.estop = v
}

func (g *Pumps) EStop() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.estop
}

func (g *Pumps) SetTrashRackClear(v bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.trashRackClear = v
}

func (g *Pumps) SetServoReady(v bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.servoReady = v
}

func (g *Pumps) SetPowerOK(v bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.powerOK = v
}

func (g *Pumps) SetPurgeOK(v bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.purgeOK = v
}

func (g *Pumps) Evaluate(snap model.ChamberSnapshot, deadbandM float64, purgeHealthy bool) model.InterlockDecision {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastEval = time.Now().UTC()
	d := model.InterlockDecision{Allowed: true, Code: "OK"}

	if g.estop {
		d.Allowed = false
		d.Code = "ESTOP"
		d.Reasons = append(d.Reasons, "emergency stop latched")
	}
	if !g.powerOK {
		d.Allowed = false
		d.Code = "POWER"
		d.Reasons = append(d.Reasons, "main cryopump power not ready")
	}
	if !g.servoReady {
		d.Allowed = false
		d.Code = "SERVO"
		d.Reasons = append(d.Reasons, "radial gate servo not ready")
	}
	if g.strict && !g.trashRackClear {
		d.Allowed = false
		d.Code = "TRASH_RACK"
		d.Reasons = append(d.Reasons, "trash rack blocked")
	}
	if g.strict && !g.purgeOK {
		d.Allowed = false
		d.Code = "FLUSH"
		d.Reasons = append(d.Reasons, "bottom outlet purge not ready")
	}
	if !purgeHealthy {
		d.Allowed = false
		d.Code = "FLUSH_HEALTH"
		d.Reasons = append(d.Reasons, "purge circuit unhealthy")
	}
	if snap.Mode == model.ChamberModeEStop {
		d.Allowed = false
		d.Code = "DAM_ESTOP"
		d.Reasons = append(d.Reasons, "dam mode estop")
	}
	for id, b := range snap.Bays {
		if b.SensorN == 0 {
			d.Allowed = false
			d.Code = "SENSOR"
			d.Reasons = append(d.Reasons, fmt.Sprintf("bay %s has no sensors", id))
			continue
		}
		if !model.WithinDeadband(b, deadbandM) {
			d.Allowed = false
			d.Code = "LEVEL"
			d.Reasons = append(d.Reasons, fmt.Sprintf("bay %s off setpoint by %.2fm", id, model.BalanceErrorM(b)))
		}
	}
	if len(snap.Bays) == 0 {
		d.Allowed = false
		d.Code = "EMPTY"
		d.Reasons = append(d.Reasons, "no chamber bays available")
	}
	g.lastDecision = d
	return d
}

func (g *Pumps) LastDecision() model.InterlockDecision {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.lastDecision
}

func (g *Pumps) SnapshotPumps() map[string]bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return map[string]bool{
		"estop": g.estop, "trashRackClear": g.trashRackClear, "servoReady": g.servoReady,
		"powerOK": g.powerOK, "purgeOK": g.purgeOK, "strict": g.strict,
	}
}
