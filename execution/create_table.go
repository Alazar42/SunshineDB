package execution

import (
	"fmt"
	"strings"
	"sunshinedb/parser"
	"sunshinedb/storage"
)

func (e *Executor) ExecuteCreateTable(stmt *parser.CreateTableStmt) (Result, error) {
	if _, exists := e.db.GetTable(stmt.TableName); exists {
		return Result{}, storage.ErrTableAlreadyExists
	}

	columns := make([]storage.Column, len(stmt.Columns))
	for i, col := range stmt.Columns {
		colType := storage.ColumnType(strings.ToUpper(col.Type))
		if colType != storage.INT_TYPE && colType != storage.TEXT_TYPE {
			return Result{}, storage.ErrInvalidColumnType
		}
		columns[i] = storage.Column{Name: col.Name, Type: colType}
	}

	schema := storage.NewSchema(columns)
	table := storage.NewTable(stmt.TableName, schema)
	e.db.CreateTable(stmt.TableName, table)

	return Result{
		Message: fmt.Sprintf("Table '%s' created with %d column(s)", stmt.TableName, len(columns)),
	}, nil
}
