package execution

import (
	"fmt"
	"sunshinedb/parser"
	"sunshinedb/storage"
	"sunshinedb/utils"
)

func (e *Executor) ExecuteSelect(stmt *parser.SelectStmt) error {
	table, exists := e.db.GetTable(stmt.TableName)
	if !exists {
		return storage.ErrTableNotFound
	}

	schema := table.GetSchema()
	rows := table.SelectAll()

	// Determine which columns to display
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
				return fmt.Errorf("column '%s' not found", colName)
			}
			columnIndices = append(columnIndices, idx)
			columnNames = append(columnNames, colName)
		}
	}

	// Create and populate table
	table_printer := utils.NewTablePrinter(columnNames)

	// Add rows to table
	for _, row := range rows {
		var rowData []string
		for _, idx := range columnIndices {
			val := row.GetValue(idx)
			rowData = append(rowData, fmt.Sprintf("%v", val))
		}
		table_printer.AddRow(rowData)
	}

	fmt.Println()
	table_printer.Print()
	fmt.Println()
	utils.PrintRowCount(len(rows))

	return nil
}
