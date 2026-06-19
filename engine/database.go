package engine

import (
	"sunshinedb/types"
)

// Re-export for backward compatibility
type Database = types.Database

func NewDatabase() *Database {
	return types.NewDatabase()
}
