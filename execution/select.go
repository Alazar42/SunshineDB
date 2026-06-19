package execution

import (
	"fmt"
	"sunshinedb/parser"
	"sunshinedb/storage"
)

func (e *Executor) ExecuteSelect(stmt *parser.SelectStmt) (Result, error) {
	table, exists := e.db.GetTable(stmt.TableName)
	if !exists {
		return Result{}, storage.ErrTableNotFound
	}

	schema := table.GetSchema()
	rows := table.SelectAll()

	var columnIndices []int
	var columnNames []string

	if len(stmt.Columns) == 1 && stmt.Columns[0] == "*" {
		for i, col := range schema.Columns {
			columnIndices = append(columnIndices, i)
			columnNames = append(columnNames, col.Name)
		}
	} else {
		for _, colName := range stmt.Columns {
			idx := schema.GetColumnIndex(colName)
			if idx == -1 {
				return Result{}, fmt.Errorf("column '%s' not found", colName)
			}
			columnIndices = append(columnIndices, idx)
			columnNames = append(columnNames, colName)
		}
	}

	// Build data for the printer
	dataRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		rowData := make([]string, len(columnIndices))
		for i, idx := range columnIndices {
			rowData[i] = fmt.Sprintf("%v", row.GetValue(idx))
		}
		dataRows = append(dataRows, rowData)
	}

	return Result{
		RowsAffected: len(rows),
		Data: struct {
			Headers []string
			Rows    [][]string
		}{
			Headers: columnNames,
			Rows:    dataRows,
		},
	}, nil
}
