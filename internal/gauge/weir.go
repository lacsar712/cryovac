// Package gauge weir rating curve utilities.
package gauge

import (
	"fmt"
	"sync"

	"github.com/lacsar712/cryovac/internal/model"
)

type GaugeBankBank struct {
	mu       sync.RWMutex
	channels map[model.BayID]*Channel
}

func NewGaugeBankBank() *GaugeBankBank {
	return &GaugeBankBank{channels: make(map[model.BayID]*Channel)}
}

func (w *GaugeBankBank) Register(ch *Channel) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.channels[ch.bayID] = ch
}

func (w *GaugeBankBank) TotalFlowCMS(headM float64) (float64, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	var total float64
	for _, ch := range w.channels {
		r, err := ch.EstimateFlow(headM, ch.LastReading().At)
		if err != nil {
			continue
		}
		total += r.FlowCMS
	}
	return total, nil
}

func (w *GaugeBankBank) AllReadings() []model.GaugeReading {
	w.mu.RLock()
	defer w.mu.RUnlock()
	out := make([]model.GaugeReading, 0, len(w.channels))
	for _, ch := range w.channels {
		out = append(out, ch.SnapshotReading())
	}
	return out
}

func (w *GaugeBankBank) ChannelForBay(id model.BayID) (*Channel, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	ch, ok := w.channels[id]
	if !ok {
		return nil, fmt.Errorf("gauge: bay %s not registered", id)
	}
	return ch, nil
}

func (w *GaugeBankBank) SetBayOpenPct(id model.BayID, pct float64) error {
	ch, err := w.ChannelForBay(id)
	if err != nil {
		return err
	}
	return ch.SetOpenPct(pct)
}
