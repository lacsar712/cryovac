package store

import (
	"sync"

	"github.com/lacsar712/cryovac/internal/model"
)

type ChamberStore struct {
	mu sync.Mutex
	state model.ChamberState
}

func NewChamberStore(id model.ChamberID) *ChamberStore {
	return &ChamberStore{state: model.NewChamberState(id)}
}

func (s *ChamberStore) Apply(state model.ChamberState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = state.Clone()
}

func (s *ChamberStore) Snapshot() model.ChamberState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.Clone()
}

func (s *ChamberStore) UpdatePump(status model.PumpStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Pumps == nil { s.state.Pumps = make(map[model.PumpID]model.PumpStatus) }
	s.state.Pumps[status.ID] = status
}
