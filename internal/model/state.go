package model

type ChamberState struct {
	ID           ChamberID
	BasePressure PressureTorr
	Foreline     PressureTorr
	RoughValve   ValveState
	CryoValve    ValveState
	BakeActive   bool
	EStop        bool
	LastGauge    GaugeReading
	Pumps        map[PumpID]PumpStatus
}

func NewChamberState(id ChamberID) ChamberState {
	return ChamberState{
		ID:         id,
		RoughValve: ValveClosed,
		CryoValve:  ValveClosed,
		Pumps:      make(map[PumpID]PumpStatus),
	}
}

func (c ChamberState) Clone() ChamberState {
	out := c
	if c.Pumps != nil {
		out.Pumps = make(map[PumpID]PumpStatus, len(c.Pumps))
		for k, v := range c.Pumps {
			out.Pumps[k] = v
		}
	}
	return out
}

type InterlockVerdict struct {
	Allowed bool
	Reason  string
	Code    string
}

func Allow(reason string) InterlockVerdict {
	return InterlockVerdict{Allowed: true, Reason: reason, Code: "ok"}
}

func Deny(code, reason string) InterlockVerdict {
	return InterlockVerdict{Allowed: false, Reason: reason, Code: code}
}

type FSMEvent string

const (
	EventStartRough   FSMEvent = "start_rough"
	EventRoughDone    FSMEvent = "rough_done"
	EventStartRegen   FSMEvent = "start_regen"
	EventWarmDone     FSMEvent = "warm_done"
	EventPurgeDone    FSMEvent = "purge_done"
	EventCooldownDone FSMEvent = "cooldown_done"
	EventAbort        FSMEvent = "abort"
	EventFault        FSMEvent = "fault"
	EventReset        FSMEvent = "reset"
)

var AllowedTransitions = map[PumpPhase][]FSMEvent{
	PhaseIdle:          {EventStartRough, EventStartRegen, EventFault},
	PhaseRoughing:      {EventRoughDone, EventAbort, EventFault},
	PhaseCryoCooling:   {EventCooldownDone, EventAbort, EventFault},
	PhaseRegenWarm:     {EventWarmDone, EventAbort, EventFault},
	PhaseRegenPurge:    {EventPurgeDone, EventAbort, EventFault},
	PhaseRegenCooldown: {EventCooldownDone, EventAbort, EventFault},
	PhaseHighVac:       {EventStartRegen, EventAbort, EventFault},
	PhaseFault:         {EventReset},
}

func CanTransition(from PumpPhase, ev FSMEvent) bool {
	allowed, ok := AllowedTransitions[from]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == ev {
			return true
		}
	}
	return false
}

func TransitionTarget(from PumpPhase, ev FSMEvent) (PumpPhase, bool) {
	if !CanTransition(from, ev) {
		return from, false
	}
	switch from {
	case PhaseIdle:
		switch ev {
		case EventStartRough:
			return PhaseRoughing, true
		case EventStartRegen:
			return PhaseRegenWarm, true
		}
	case PhaseRoughing:
		if ev == EventRoughDone {
			return PhaseCryoCooling, true
		}
	case PhaseCryoCooling, PhaseRegenCooldown:
		if ev == EventCooldownDone {
			return PhaseHighVac, true
		}
	case PhaseRegenWarm:
		if ev == EventWarmDone {
			return PhaseRegenPurge, true
		}
	case PhaseRegenPurge:
		if ev == EventPurgeDone {
			return PhaseRegenCooldown, true
		}
	case PhaseHighVac:
		if ev == EventStartRegen {
			return PhaseRegenWarm, true
		}
	case PhaseFault:
		if ev == EventReset {
			return PhaseIdle, true
		}
	}
	if ev == EventAbort {
		return PhaseIdle, true
	}
	if ev == EventFault {
		return PhaseFault, true
	}
	return from, false
}
