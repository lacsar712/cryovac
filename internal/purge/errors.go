package purge

import "errors"

var (
	ErrHoldWindow    = errors.New("purge: regen hold window not satisfied")
	ErrInterlockDeny = errors.New("purge: interlock denied")
)
