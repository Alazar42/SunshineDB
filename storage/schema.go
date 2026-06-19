package storage

type ColumnType string

const (
	INT_TYPE  ColumnType = "INT"
	TEXT_TYPE ColumnType = "TEXT"
)

type Column struct {
	Name string
	Type ColumnType
}

type Schema struct {
	Columns []Column
}

func NewSchema(columns []Column) *Schema {
	return &Schema{Columns: columns}
}

func (s *Schema) GetColumnIndex(name string) int {
	for i, col := range s.Columns {
		if col.Name == name {
			return i
		}
	}
	return -1
}

func (s *Schema) GetColumnType(index int) ColumnType {
	if index >= 0 && index < len(s.Columns) {
		return s.Columns[index].Type
	}
	return ""
}
