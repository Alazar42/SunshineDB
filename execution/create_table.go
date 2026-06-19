package execution

import (
	"fmt"
	"strings"
	"sunshinedb/parser"
	"sunshinedb/storage"
	"sunshinedb/utils"
)

func (e *Executor) ExecuteCreateTable(stmt *parser.CreateTableStmt) error {
	// Check if table already exists
	if _, exists := e.db.GetTable(stmt.TableName); exists {
		return storage.ErrTableAlreadyExists
	}

	// Convert columns to schema
	columns := make([]storage.Column, len(stmt.Columns))
	for i, col := range stmt.Columns {
		colType := storage.ColumnType(strings.ToUpper(col.Type))
		if colType != storage.INT_TYPE && colType != storage.TEXT_TYPE {
			return storage.ErrInvalidColumnType
		}
		columns[i] = storage.Column{Name: col.Name, Type: colType}
	}

	schema := storage.NewSchema(columns)
	table := storage.NewTable(stmt.TableName, schema)

	// Register table
	e.db.CreateTable(stmt.TableName, table)

	utils.PrintSuccess(fmt.Sprintf("Table '%s' created with %d column(s)", stmt.TableName, len(columns)))
	return nil
}
