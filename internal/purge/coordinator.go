// Package purge coordinates exclusive regen leases with defer-safe locking.
package purge

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/cryopump"
	"github.com/lacsar712/cryovac/internal/model"
)

type Coordinator struct {
	mu      sync.Mutex
	lease   *model.OperationLease
	ttl     time.Duration
	cryopump   *cryopump.Controller
	purge   *Service
	outlet  string
	lastErr string
	cycles  int
	holds   int
}

func NewCoordinator(ttl time.Duration, h *cryopump.Controller, purgeSvc *Service, outlet string) *Coordinator {
	return &Coordinator{ttl: ttl, cryopump: h, purge: purgeSvc, outlet: outlet}
}

func (c *Coordinator) RunRegen(ctx context.Context, cmd model.CryopumpCommand, flowCMS, headM float64) (model.CryopumpResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.holds++

	if err := c.ensureLeaseLocked(cmd.OperationID, cmd.Operator, time.Now().UTC()); err != nil {
		c.lastErr = err.Error()
		return model.CryopumpResult{OperationID: cmd.OperationID, Phase: model.CryopumpAborted, Message: err.Error()}, err
	}

	select {
	case <-ctx.Done():
		c.clearLeaseLocked()
		c.lastErr = ctx.Err().Error()
		return model.CryopumpResult{
			OperationID: cmd.OperationID, Phase: model.CryopumpAborted, Cancelled: true,
			Message: "estop before purge", CompletedAt: time.Now().UTC(),
		}, fmt.Errorf("regen cancelled: %w", ctx.Err())
	default:
	}

	if c.purge != nil {
		_, err := c.purge.EnsureDelivery(ctx, model.PurgeRequest{
			ChamberID: "", OutletID: c.outlet, FlowCMS: flowCMS, HeadM: headM,
		})
		if err != nil {
			c.clearLeaseLocked()
			c.lastErr = err.Error()
			return model.CryopumpResult{
				OperationID: cmd.OperationID, Phase: model.CryopumpAborted, Message: err.Error(),
				CompletedAt: time.Now().UTC(),
			}, fmt.Errorf("regen purge precheck: %w", err)
		}
	}

	res, err := c.cryopump.Lift(ctx, cmd)
	if err != nil {
		c.clearLeaseLocked()
		c.lastErr = err.Error()
		return res, err
	}
	c.cycles++
	c.clearLeaseLocked()
	return res, nil
}

func (c *Coordinator) TryBusy() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lease != nil && time.Now().Before(c.lease.Expires)
}

func (c *Coordinator) LastError() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastErr
}

func (c *Coordinator) Cycles() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cycles
}

func (c *Coordinator) ensureLeaseLocked(id model.OperationID, holder string, now time.Time) error {
	if c.lease != nil && now.Before(c.lease.Expires) && c.lease.OperationID != id {
		return fmt.Errorf("operation lease held by %s until %s", c.lease.Holder, c.lease.Expires.Format(time.RFC3339))
	}
	if holder == "" {
		holder = "system"
	}
	c.lease = &model.OperationLease{
		OperationID: id, Holder: holder, Acquired: now, Expires: now.Add(c.ttl),
	}
	return nil
}

func (c *Coordinator) clearLeaseLocked() { c.lease = nil }

func (c *Coordinator) ForceExpire() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lease = nil
}
