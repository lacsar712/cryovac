// Package bake monitors bottom outlet turbidity for purge cycles.
package bake

import (
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
)

type Monitor struct {
	mu         sync.RWMutex
	outletID   string
	alertNTU   float64
	last       model.BakeReport
	history    []model.BakeReport
	maxHistory int
}

func NewMonitor(outletID string, alertNTU float64) *Monitor {
	return &Monitor{outletID: outletID, alertNTU: alertNTU, maxHistory: 128}
}

func (m *Monitor) Ingest(ntu float64, at time.Time) model.BakeReport {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := model.BakeReport{
		OutletID: m.outletID, TurbidityNTU: ntu, At: at, Alert: ntu >= m.alertNTU,
	}
	m.last = r
	m.history = append(m.history, r)
	if len(m.history) > m.maxHistory {
		m.history = m.history[len(m.history)-m.maxHistory:]
	}
	return r
}

func (m *Monitor) Last() model.BakeReport {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.last
}

func (m *Monitor) History() []model.BakeReport {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.BakeReport, len(m.history))
	copy(out, m.history)
	return out
}

func (m *Monitor) AlertActive() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.last.Alert
}

func (m *Monitor) Summary() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return fmt.Sprintf("outlet=%s turbidity=%.1f ntu alert=%v", m.outletID, m.last.TurbidityNTU, m.last.Alert)
}
