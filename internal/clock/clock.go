package clock

import (
	"context"
	"time"
)

type ProcessClock interface {
	Now() time.Time
	Since(t time.Time) time.Duration
	Until(t time.Time) time.Duration
	After(d time.Duration) <-chan time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

type RealClock struct{}

func NewReal() RealClock { return RealClock{} }

func (RealClock) Now() time.Time                         { return time.Now() }
func (RealClock) Since(t time.Time) time.Duration        { return time.Since(t) }
func (RealClock) Until(t time.Time) time.Duration        { return time.Until(t) }
func (RealClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

func (RealClock) Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

type ManualClock struct{ now time.Time }

func NewManual(start time.Time) *ManualClock { return &ManualClock{now: start} }

func (m *ManualClock) Now() time.Time                         { return m.now }
func (m *ManualClock) Since(t time.Time) time.Duration        { return m.now.Sub(t) }
func (m *ManualClock) Until(t time.Time) time.Duration        { return t.Sub(m.now) }
func (m *ManualClock) After(d time.Duration) <-chan time.Time { ch := make(chan time.Time, 1); ch <- m.now.Add(d); return ch }

func (m *ManualClock) Sleep(ctx context.Context, d time.Duration) error {
	m.now = m.now.Add(d)
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func (m *ManualClock) Advance(d time.Duration) { m.now = m.now.Add(d) }
