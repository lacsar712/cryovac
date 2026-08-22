package cryopump

import "errors"

var (
	ErrPumpBusy     = errors.New("cryopump: pump busy")
	ErrRegenActive  = errors.New("cryopump: regeneration already active")
	ErrNotReady     = errors.New("cryopump: pump not ready")
	ErrInvalidPhase = errors.New("cryopump: invalid phase for operation")
)
