// Package purge service façade with cross-package error wrapping.
package purge

import (
	"context"
	"fmt"

	"github.com/lacsar712/cryovac/internal/model"
)

type Service struct {
	plant *Plant
	damID string
}

func NewService(damID string, plant *Plant) *Service {
	return &Service{plant: plant, damID: damID}
}

func (s *Service) EnsureDelivery(ctx context.Context, req model.PurgeRequest) (model.PurgeDelivery, error) {
	select {
	case <-ctx.Done():
		return model.PurgeDelivery{}, fmt.Errorf("purge service cancelled: %w", ctx.Err())
	default:
	}
	if req.ChamberID == "" {
		req.ChamberID = s.damID
	}
	d, err := s.plant.Deliver(ctx, req)
	if err != nil {
		return model.PurgeDelivery{}, fmt.Errorf("purge service dam=%s: %w", s.damID, err)
	}
	return d, nil
}

func (s *Service) Healthy(outletID string) bool {
	inv, err := s.plant.Inventory(outletID)
	if err != nil {
		return false
	}
	return inv >= s.plant.MinInventoryM3()
}

func (s *Service) Plant() *Plant { return s.plant }
