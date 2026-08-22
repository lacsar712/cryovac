package model

import (
	"fmt"
	"time"
)

type ChamberID string

func (c ChamberID) String() string { return string(c) }

type PumpID string

func (p PumpID) String() string { return string(p) }

type GaugeID string

func (g GaugeID) String() string { return string(g) }

type PressureTorr float64

func (p PressureTorr) String() string {
	if p < 1e-6 {
		return fmt.Sprintf("%.2e Torr", float64(p))
	}
	return fmt.Sprintf("%.4f Torr", float64(p))
}

func (p PressureTorr) Below(threshold PressureTorr) bool { return p < threshold }
func (p PressureTorr) Above(threshold PressureTorr) bool { return p > threshold }

type ValveState int

const (
	ValveClosed ValveState = iota
	ValveOpen
	ValveFault
)

func (v ValveState) String() string {
	switch v {
	case ValveClosed:
		return "closed"
	case ValveOpen:
		return "open"
	case ValveFault:
		return "fault"
	default:
		return "unknown"
	}
}

type PumpPhase int

const (
	PhaseIdle PumpPhase = iota
	PhaseRoughing
	PhaseCryoCooling
	PhaseRegenWarm
	PhaseRegenPurge
	PhaseRegenCooldown
	PhaseHighVac
	PhaseFault
)

func (p PumpPhase) String() string {
	names := []string{
		"idle", "roughing", "cryo_cooling", "regen_warm",
		"regen_purge", "regen_cooldown", "high_vac", "fault",
	}
	if int(p) < 0 || int(p) >= len(names) {
		return "unknown"
	}
	return names[p]
}

type AlarmSeverity int

const (
	SeverityInfo AlarmSeverity = iota
	SeverityWarn
	SeverityTrip
)

func (s AlarmSeverity) String() string {
	switch s {
	case SeverityInfo:
		return "info"
	case SeverityWarn:
		return "warn"
	case SeverityTrip:
		return "trip"
	default:
		return "unknown"
	}
}

type RegenRequest struct {
	Chamber  ChamberID
	Pump     PumpID
	Operator string
	Reason   string
	At       time.Time
}

type ChamberSnapshot struct {
	ID          ChamberID
	Pressure    PressureTorr
	Phase       PumpPhase
	RoughValve  ValveState
	CryoValve   ValveState
	GaugeOK     bool
	EStopActive bool
	UpdatedAt   time.Time
}

type PumpStatus struct {
	ID          PumpID
	Phase       PumpPhase
	TempKelvin  float64
	RegenActive bool
	LastRegen   time.Time
	HoursSince  float64
}

type GaugeReading struct {
	ID        GaugeID
	Pressure  PressureTorr
	Valid     bool
	Stale     bool
	SampledAt time.Time
}

type TelemetryPoint struct {
	Name      string
	Value     float64
	Unit      string
	Timestamp time.Time
}

type JournalEntry struct {
	ID        string
	Level     string
	Source    string
	Message   string
	Timestamp time.Time
}
