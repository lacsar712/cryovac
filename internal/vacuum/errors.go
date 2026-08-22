package vacuum

import "errors"

var (
	ErrPressureOutOfRange = errors.New("vacuum: pressure out of range")
	ErrValveBlocked       = errors.New("vacuum: valve conductance blocked")
)
