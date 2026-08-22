// Package model holds shared hydroelectric gauge gate domain types.
package model

import "time"

// BayID identifies a gauge bay.
type BayID string

// SensorID identifies a chamber level transducer.
type SensorID string

// PumpID identifies a radial gate leaf.
type PumpID string

// OperationID identifies a cryopump/purge command cycle.
type OperationID string

// ChamberMode is the operating mode of the gauge plant.
type ChamberMode string

const (
	ChamberModeStandby   ChamberMode = "standby"
	ChamberModeRegen ChamberMode = "regen"
	ChamberModePurge     ChamberMode = "purge"
	ChamberModeHold      ChamberMode = "hold"
	ChamberModeEStop     ChamberMode = "estop"
)

// PumpPhase is the radial gate finite-state machine phase.
type PumpPhase string

const (
	PumpClosed   PumpPhase = "closed"
	PumpOpening  PumpPhase = "opening"
	PumpOpen     PumpPhase = "open"
	PumpClosing  PumpPhase = "closing"
	PumpFault    PumpPhase = "fault"
	PumpIdle     PumpPhase = "idle"
)

// CryopumpPhase tracks hydraulic cryopump group lifecycle.
type CryopumpPhase string

const (
	CryopumpIdle      CryopumpPhase = "idle"
	CryopumpArming    CryopumpPhase = "arming"
	CryopumpLifting   CryopumpPhase = "lifting"
	CryopumpHolding   CryopumpPhase = "holding"
	CryopumpAborted   CryopumpPhase = "aborted"
)

// AlarmSeverity classifies operator-facing alarms.
type AlarmSeverity string

const (
	SeverityInfo     AlarmSeverity = "info"
	SeverityWarn     AlarmSeverity = "warn"
	SeverityCritical AlarmSeverity = "critical"
)

// LevelSample is one chamber crest level reading.
type LevelSample struct {
	BayID    BayID     `json:"bayId"`
	SensorID SensorID  `json:"sensorId"`
	Meters   float64   `json:"meters"`
	At       time.Time `json:"at"`
	Quality  float64   `json:"quality"`
	Source   string    `json:"source"`
}

// BayLevel aggregates sensors into a bay setpoint view.
type BayLevel struct {
	BayID        BayID     `json:"bayId"`
	MeanM        float64   `json:"meanM"`
	MinM         float64   `json:"minM"`
	MaxM         float64   `json:"maxM"`
	SensorN      int       `json:"sensorN"`
	SetpointM    float64   `json:"setpointM"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// ChamberSnapshot is a deep-copied view of all bay levels.
type ChamberSnapshot struct {
	Bays       map[BayID]BayLevel `json:"bays"`
	CapturedAt time.Time          `json:"capturedAt"`
	Mode       ChamberMode            `json:"mode"`
	ChamberID      string             `json:"damId"`
}

// CryopumpCommand is a request to apply lift force / stroke.
type CryopumpCommand struct {
	OperationID OperationID `json:"operationId"`
	TargetKN    float64     `json:"targetKN"`
	StrokeMM    float64     `json:"strokeMM"`
	RateMMPerS  float64     `json:"rateMmPerS"`
	IssuedAt    time.Time   `json:"issuedAt"`
	Operator    string      `json:"operator"`
}

// CryopumpResult records whether a cryopump side effect was emitted.
type CryopumpResult struct {
	OperationID OperationID `json:"operationId"`
	Phase       CryopumpPhase  `json:"phase"`
	AppliedKN   float64     `json:"appliedKN"`
	Emitted     bool        `json:"emitted"`
	Cancelled   bool        `json:"cancelled"`
	Message     string      `json:"message"`
	CompletedAt time.Time   `json:"completedAt"`
}

// PurgeRequest asks the bottom outlet for bake purge delivery.
type PurgeRequest struct {
	ChamberID     string  `json:"damId"`
	FlowCMS   float64 `json:"flowCms"`
	HeadM     float64 `json:"headM"`
	OutletID  string  `json:"outletId"`
	Priority  int     `json:"priority"`
}

// PurgeDelivery is a successful purge pump cycle outcome.
type PurgeDelivery struct {
	OutletID  string    `json:"outletId"`
	FlowCMS   float64   `json:"flowCms"`
	Duration  time.Duration `json:"duration"`
	Completed time.Time `json:"completed"`
}

// PumpTransitionRequest is an FSM transition request.
type PumpTransitionRequest struct {
	PumpID   PumpID    `json:"gateId"`
	From     PumpPhase `json:"from"`
	To       PumpPhase `json:"to"`
	Operator string    `json:"operator"`
	At       time.Time `json:"at"`
}

// PumpTransitionResult records FSM outcome.
type PumpTransitionResult struct {
	PumpID        PumpID    `json:"gateId"`
	Phase         PumpPhase `json:"phase"`
	Accepted      bool      `json:"accepted"`
	CryopumpEmitted  bool      `json:"cryopumpEmitted"`
	Reason        string    `json:"reason"`
}

// InterlockDecision is the outcome of gauge safety evaluation.
type InterlockDecision struct {
	Allowed bool     `json:"allowed"`
	Code    string   `json:"code"`
	Reasons []string `json:"reasons"`
}

// OperationLease tracks exclusive regen cycle ownership.
type OperationLease struct {
	OperationID OperationID `json:"operationId"`
	Holder      string      `json:"holder"`
	Acquired    time.Time   `json:"acquired"`
	Expires     time.Time   `json:"expires"`
}

// AlarmEvent is one raised alarm.
type AlarmEvent struct {
	Code      string        `json:"code"`
	Message   string        `json:"message"`
	ChamberID     string        `json:"damId"`
	Severity  AlarmSeverity `json:"severity"`
	RaisedAt  time.Time     `json:"raisedAt"`
	ClearedAt *time.Time    `json:"clearedAt,omitempty"`
}

// TelemetryPoint is a time-series sample for dashboards.
type TelemetryPoint struct {
	Metric string    `json:"metric"`
	Value  float64   `json:"value"`
	At     time.Time `json:"at"`
	Tags   map[string]string `json:"tags,omitempty"`
}

// DamStatus is the operator-facing plant summary.
type DamStatus struct {
	ChamberID        string            `json:"damId"`
	Mode         ChamberMode           `json:"mode"`
	Chamber    ChamberSnapshot `json:"chamber"`
	PumpPhase    PumpPhase         `json:"gatePhase"`
	CryopumpPhase   CryopumpPhase        `json:"cryopumpPhase"`
	PurgeHealthy bool              `json:"purgeHealthy"`
	InterlockOK  bool              `json:"interlockOk"`
	ActiveAlarms int               `json:"activeAlarms"`
	RegenCMS float64           `json:"regenCms"`
	UpdatedAt    time.Time         `json:"updatedAt"`
}

// GaugeReading is a crest weir flow observation.
type GaugeReading struct {
	BayID   BayID     `json:"bayId"`
	FlowCMS float64   `json:"flowCms"`
	HeadM   float64   `json:"headM"`
	At      time.Time `json:"at"`
}

// BakeReport summarizes bottom outlet turbidity.
type BakeReport struct {
	OutletID   string    `json:"outletId"`
	TurbidityNTU float64 `json:"turbidityNtu"`
	At         time.Time `json:"at"`
	Alert      bool      `json:"alert"`
}

// PumpPosition is radial gate opening percentage.
type PumpPosition struct {
	PumpID     PumpID    `json:"gateId"`
	OpenPct    float64   `json:"openPct"`
	LimitLow   bool      `json:"limitLow"`
	LimitHigh  bool      `json:"limitHigh"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
