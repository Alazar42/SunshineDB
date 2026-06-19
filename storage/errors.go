package storage

import "errors"

var (
	ErrTableNotFound       = errors.New("table not found")
	ErrTableAlreadyExists  = errors.New("table already exists")
	ErrColumnCountMismatch = errors.New("column count mismatch")
	ErrInvalidColumnType   = errors.New("invalid column type")
)
