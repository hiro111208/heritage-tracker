package repository

import "errors"

var (
	// ErrNotFound is returned when a requested catalogue property does not exist.
	ErrNotFound = errors.New("not found")
)
