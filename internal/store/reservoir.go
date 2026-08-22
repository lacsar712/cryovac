// Package store holds deep-copied chamber snapshots.
package store

import (
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
	"github.com/lacsar712/cryovac/internal/chamber"
)

type ChamberStore struct {
	mu    sync.RWMutex
	damID string
	bays  map[model.BayID]model.BayLevel
	mode  model.ChamberMode
}

func NewChamberStore(damID string) *ChamberStore {
	return &ChamberStore{damID: damID, bays: make(map[model.BayID]model.BayLevel)}
}

func (s *ChamberStore) ReplaceAll(bays map[model.BayID]model.BayLevel, mode model.ChamberMode) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bays = chamber.CloneBayMap(bays)
	s.mode = mode
}

func (s *ChamberStore) Snapshot(at time.Time) model.ChamberSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.ChamberSnapshot{
		Bays: chamber.CloneBayMap(s.bays), CapturedAt: at, Mode: s.mode, ChamberID: s.damID,
	}
}

func (s *ChamberStore) BayCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.bays)
}

func (s *ChamberStore) Mode() model.ChamberMode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.mode
}
