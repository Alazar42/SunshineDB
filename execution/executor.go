package execution

import (
	"fmt"
	"sunshinedb/parser"
	"sunshinedb/types"
)

type Executor struct {
	db *types.Database
}

func NewExecutor(db *types.Database) *Executor {
	return &Executor{db: db}
}

func (e *Executor) Execute(stmt parser.Statement) error {
	switch s := stmt.(type) {
	case *parser.CreateTableStmt:
		return e.ExecuteCreateTable(s)
	case *parser.InsertStmt:
		return e.ExecuteInsert(s)
	case *parser.SelectStmt:
		return e.ExecuteSelect(s)
	default:
		return fmt.Errorf("unknown statement type")
	}
}
