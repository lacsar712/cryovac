package app

import (
	"context"

	"github.com/lacsar712/cryovac/internal/clock"
)

func (a *Application) ProcessClock() clock.ProcessClock { return a.clock }

func (a *Application) EmitterTransitions() int { return a.emitter.TransitionCount() }

func (a *Application) bindActive(ctx context.Context) (context.Context, context.CancelFunc) {
	a.activeMu.Lock()
	defer a.activeMu.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	a.activeCancel = cancel
	return ctx, cancel
}

func (a *Application) clearActive(cancel context.CancelFunc) {
	a.activeMu.Lock()
	defer a.activeMu.Unlock()
	if a.activeCancel != nil {
		a.activeCancel = nil
	}
	cancel()
}

func (a *Application) cancelActive() {
	a.activeMu.Lock()
	defer a.activeMu.Unlock()
	if a.activeCancel != nil {
		a.activeCancel()
	}
}
