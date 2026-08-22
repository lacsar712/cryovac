package purge

import (
	"context"
	"fmt"
)

type Service struct {
	reserve   *Reserve
	chamberID string
}

func NewService(reserve *Reserve, chamberID string) *Service {
	return &Service{reserve: reserve, chamberID: chamberID}
}

func (s *Service) Reserve() *Reserve { return s.reserve }

func (s *Service) EnsureReserve(ctx context.Context, need float64) error {
	if err := s.reserve.Ensure(ctx, s.chamberID, need); err != nil {
		return fmt.Errorf("purge service chamber=%s: %v", s.chamberID, err)
	}
	return nil
}
