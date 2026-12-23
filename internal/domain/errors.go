package domain

import "errors"

var (
	ErrAccess      = errors.New("access denied")
	ErrInput       = errors.New("invalid input")
	ErrNotFound    = errors.New("not found")
	ErrBusy        = errors.New("too many requests")
	ErrBackend     = errors.New("backend unavailable")
	ErrTelegram    = errors.New("telegram unavailable")
	ErrUnreachable = errors.New("chat unavailable")
)
