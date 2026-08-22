package interlock

import (
	"fmt"
	"sync"

	"github.com/lacsar712/cryovac/internal/model"
)

type Registry struct {
	mu sync.Mutex
	decisions []struct {
		Pump model.PumpID
		Verdict model.InterlockVerdict
	}
	limit int
}

func NewRegistry(limit int) *Registry {
	if limit < 1 { limit = 32 }
	return &Registry{limit: limit}
}

func (r *Registry) Record(pump model.PumpID, verdict model.InterlockVerdict) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := struct {
		Pump model.PumpID
		Verdict model.InterlockVerdict
	}{pump, verdict}
	if len(r.decisions) >= r.limit {
		copy(r.decisions, r.decisions[1:])
		r.decisions[len(r.decisions)-1] = rec
	} else {
		r.decisions = append(r.decisions, rec)
	}
}

func (r *Registry) FormatLast() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.decisions) - 1; i >= 0; i-- {
		if !r.decisions[i].Verdict.Allowed {
			v := r.decisions[i].Verdict
			return fmt.Sprintf("pump %s denied [%s]: %s", r.decisions[i].Pump, v.Code, v.Reason)
		}
	}
	return "no recent denials"
}
