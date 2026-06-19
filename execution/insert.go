package execution

import (
	"fmt"
	"sunshinedb/parser"
	"sunshinedb/storage"
)

func (e *Executor) ExecuteInsert(stmt *parser.InsertStmt) (Result, error) {
	table, exists := e.db.GetTable(stmt.TableName)
	if !exists {
		return Result{}, storage.ErrTableNotFound
	}

	schema := table.GetSchema()
	if len(stmt.Values) != len(schema.Columns) {
		return Result{}, storage.ErrColumnCountMismatch
	}

	values := make([]interface{}, len(stmt.Values))
	for i, val := range stmt.Values {
		colType := schema.GetColumnType(i)
		switch colType {
		case storage.INT_TYPE:
			if intVal, ok := val.(*parser.IntValue); ok {
				values[i] = intVal.Value
			} else {
				return Result{}, fmt.Errorf("type mismatch for column %d", i)
			}
		case storage.TEXT_TYPE:
			if strVal, ok := val.(*parser.StringValue); ok {
				values[i] = strVal.Value
			} else {
				return Result{}, fmt.Errorf("type mismatch for column %d", i)
			}
		}
	}

	row := storage.NewRow(values)
	if err := table.InsertRow(row); err != nil {
		return Result{}, err
	}

	return Result{
		RowsAffected: 1,
		Message:      fmt.Sprintf("Inserted 1 row into '%s'", stmt.TableName),
	}, nil
}