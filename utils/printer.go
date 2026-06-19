package utils

import (
	"fmt"
	"sunshinedb/storage"
)

type Printer struct{}

func NewPrinter() *Printer {
	return &Printer{}
}

func (p *Printer) PrintRows(rows []*storage.Row, schema *storage.Schema) {
	if len(rows) == 0 {
		PrintWarning("No rows found")
		return
	}

	// Create table printer with headers
	headers := make([]string, len(schema.Columns))
	for i, col := range schema.Columns {
		headers[i] = col.Name
	}

	table := NewTablePrinter(headers)

	// Add rows to table
	for _, row := range rows {
		rowData := make([]string, len(row.Values))
		for i, val := range row.Values {
			rowData[i] = fmt.Sprintf("%v", val)
		}
		table.AddRow(rowData)
	}

	fmt.Println()
	table.Print()
	fmt.Println()

	PrintRowCount(len(rows))
}

func (p *Printer) PrintRowCount(count int) {
	PrintRowCount(count)
}

func (p *Printer) PrintTableCreated(name string, columnCount int) {
	PrintSuccess(fmt.Sprintf("Table '%s' created with %d column(s)", name, columnCount))
}

func (p *Printer) PrintInserted(count int64) {
	if count == 1 {
		PrintSuccess(fmt.Sprintf("Inserted %d row", count))
	} else {
		PrintSuccess(fmt.Sprintf("Inserted %d rows", count))
	}
}

func (p *Printer) PrintQueryError(err string) {
	PrintError(fmt.Sprintf("Query error: %s", err))
}

func (p *Printer) PrintTableSchema(name string, cols []storage.Column) {
	fmt.Println()
	PrintHeader(fmt.Sprintf("Schema: %s", name))

	headers := []string{"Column", "Type"}
	table := NewTablePrinter(headers)

	for _, col := range cols {
		typeStr := string(col.Type) 
		table.AddRow([]string{col.Name, typeStr})
	}

	fmt.Println()
	table.Print()
	fmt.Println()
}
