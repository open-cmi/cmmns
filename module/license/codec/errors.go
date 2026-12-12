package codec

import "errors"

var (
	ErrFormat  = errors.New("license format error")
	ErrSign    = errors.New("license signature is invalid or does not match this machine")
	ErrExpired = errors.New("license expired")
	ErrClock   = errors.New("system clock rollback detected")
)
