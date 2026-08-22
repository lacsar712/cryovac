package interlock

import (
	"context"
	"fmt"
	"sync"

	"github.com/lacsar712/cryovac/internal/model"
)

type PumpLease struct {
	pump model.PumpID
	manager *Pumps
}

func (l *PumpLease) Release() {
	if l.manager != nil { l.manager.unlock(l.pump) }
}

type Pumps struct {
	mu sync.Mutex
	held map[model.PumpID]string
	estop bool
}

func NewPumps() *Pumps { return &Pumps{held: make(map[model.PumpID]string)} }

func (p *Pumps) SetEStop(active bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.estop = active
}

func (p *Pumps) Acquire(ctx context.Context, pump model.PumpID, holder string) (*PumpLease, error) {
	if err := ctx.Err(); err != nil { return nil, err }
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.estop { return nil, fmt.Errorf("interlock: estop active") }
	if owner, busy := p.held[pump]; busy {
		return nil, fmt.Errorf("interlock: pump %s held by %s", pump, owner)
	}
	p.held[pump] = holder
	return &PumpLease{pump: pump, manager: p}, nil
}

func (p *Pumps) unlock(pump model.PumpID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.held, pump)
}

func (p *Pumps) Verdict(state model.ChamberState, pump model.PumpID) model.InterlockVerdict {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.estop || state.EStop { return model.Deny("estop", "emergency stop active") }
	if owner, busy := p.held[pump]; busy {
		return model.Deny("pump_busy", fmt.Sprintf("pump held by %s", owner))
	}
	if state.Foreline.Above(model.PressureTorr(10)) {
		return model.Deny("foreline_high", "foreline pressure too high for regen")
	}
	return model.Allow("pump available")
}
