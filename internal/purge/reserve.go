package purge

import (
	"context"
	"errors"
	"fmt"
)

var ErrPurgeStarved = errors.New("purge: reserve starved")

type Reserve struct {
	capacity float64
	held     map[string]float64
}

func NewReserve(capacity float64) *Reserve {
	return &Reserve{capacity: capacity, held: make(map[string]float64)}
}

func (r *Reserve) SetInventory(chamber string, amount float64) {
	if r.held == nil {
		r.held = make(map[string]float64)
	}
	r.held[chamber] = amount
}

func (r *Reserve) Inventory(chamber string) float64 {
	if r.held == nil {
		return 0
	}
	return r.held[chamber]
}

func (r *Reserve) Ensure(ctx context.Context, chamber string, need float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	avail := r.Inventory(chamber)
	if avail < need {
		return fmt.Errorf("chamber %s reserve %.1f need %.1f: %w", chamber, avail, need, ErrPurgeStarved)
	}
	r.held[chamber] = avail - need
	return nil
}

func Classify(err error) string {
	if err == nil {
		return "ok"
	}
	if errors.Is(err, ErrPurgeStarved) {
		return "starved"
	}
	if errors.Is(err, ErrInterlockDeny) {
		return "interlock"
	}
	return "unknown"
}
