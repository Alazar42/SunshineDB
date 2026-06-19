package execution

import (
	"fmt"
	"sunshinedb/parser"
	"sunshinedb/types"
)

// Result holds the outcome of a statement execution.
type Result struct {
	RowsAffected int
	Message      string
	Data         interface{} // used for SELECT
}

type Executor struct {
	db *types.Database
}

func NewExecutor(db *types.Database) *Executor {
	return &Executor{db: db}
}

// Execute runs the statement and returns a Result.
func (e *Executor) Execute(stmt parser.Statement) (Result, error) {
	switch s := stmt.(type) {
	case *parser.CreateTableStmt:
		return e.ExecuteCreateTable(s)
	case *parser.InsertStmt:
		return e.ExecuteInsert(s)
	case *parser.SelectStmt:
		return e.ExecuteSelect(s)
	default:
		return Result{}, fmt.Errorf("unknown statement type")
	}
}
