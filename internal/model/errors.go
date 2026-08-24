package model

import "errors"

var (
	ErrRouteBusy        = errors.New("route busy")
	ErrRouteNotFound    = errors.New("route not found")
	ErrSectionOccupied  = errors.New("section occupied")
	ErrSectionLocked    = errors.New("section locked")
	ErrUnknownSection   = errors.New("unknown section")
	ErrConflict         = errors.New("conflicting route")
	ErrOverlapBusy      = errors.New("overlap busy")
	ErrSwitchFailed     = errors.New("switch failed")
	ErrSwitchMoving     = errors.New("switch moving")
	ErrSettingTimeout   = errors.New("route setting timeout")
	ErrSignalFailed     = errors.New("signal failed")
	ErrUrgentTimeout    = errors.New("urgent stop timeout")
	ErrWritebackFailed  = errors.New("state writeback failed")
	ErrDuplicateCommand = errors.New("duplicate command")
	ErrInvalidPlan      = errors.New("invalid route plan")
)
