package alarm

import (
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
)

type Alarm struct {
	ID string
	Severity model.AlarmSeverity
	Message string
	Source string
	Active bool
	RaisedAt time.Time
}

type Manager struct {
	mu sync.Mutex
	alarms map[string]Alarm
}

func NewManager() *Manager { return &Manager{alarms: make(map[string]Alarm)} }

func (m *Manager) Raise(id string, sev model.AlarmSeverity, source, msg string) Alarm {
	m.mu.Lock()
	defer m.mu.Unlock()
	a := Alarm{ID: id, Severity: sev, Message: msg, Source: source, Active: true, RaisedAt: time.Now()}
	m.alarms[id] = a
	return a
}

func (m *Manager) Active() []Alarm {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Alarm, 0)
	for _, a := range m.alarms {
		if a.Active { out = append(out, a) }
	}
	return out
}

func (m *Manager) WarnPressure(source string, p model.PressureTorr) Alarm {
	return m.Raise("pressure_high", model.SeverityWarn, source, fmt.Sprintf("pressure elevated: %s", p))
}

func (m *Manager) TripEStop(source, reason string) Alarm {
	return m.Raise("estop", model.SeverityTrip, source, reason)
}
