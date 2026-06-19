package execution

import (
	"fmt"
	"sunshinedb/parser"
	"sunshinedb/storage"
	"sunshinedb/utils"
)

func (e *Executor) ExecuteInsert(stmt *parser.InsertStmt) error {
	table, exists := e.db.GetTable(stmt.TableName)
	if !exists {
		return storage.ErrTableNotFound
	}

	schema := table.GetSchema()
	if len(stmt.Values) != len(schema.Columns) {
		return storage.ErrColumnCountMismatch
	}

	// Convert parsed values to interface{}
	values := make([]interface{}, len(stmt.Values))
	for i, val := range stmt.Values {
		colType := schema.GetColumnType(i)
		switch colType {
		case storage.INT_TYPE:
			if intVal, ok := val.(*parser.IntValue); ok {
				values[i] = intVal.Value
			} else {
				return fmt.Errorf("type mismatch for column %d", i)
			}
		case storage.TEXT_TYPE:
			if strVal, ok := val.(*parser.StringValue); ok {
				values[i] = strVal.Value
			} else {
				return fmt.Errorf("type mismatch for column %d", i)
			}
		}
	}

	row := storage.NewRow(values)
	if err := table.InsertRow(row); err != nil {
		return err
	}

	utils.PrintSuccess(fmt.Sprintf("Inserted 1 row into '%s'", stmt.TableName))
	return nil
}
