package cryopump

import (
	"context"
	"fmt"

	"github.com/lacsar712/cryovac/internal/model"
)

type Emitter struct {
	handlers []func(context.Context, model.PumpStatus) error
}

func NewEmitter() *Emitter { return &Emitter{} }

func (e *Emitter) OnTransition(fn func(context.Context, model.PumpStatus) error) {
	e.handlers = append(e.handlers, fn)
}

func (e *Emitter) Emit(ctx context.Context, status model.PumpStatus) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, h := range e.handlers {
		if err := h(ctx, status); err != nil {
			return fmt.Errorf("cryopump emit: %w", err)
		}
	}
	return nil
}
