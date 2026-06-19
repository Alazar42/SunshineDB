package storage

import (
	"sync"
)

type Table struct {
	name       string
	schema     *Schema
	rows       []*Row
	serializer *Serializer
	mu         sync.RWMutex
}

func NewTable(name string, schema *Schema) *Table {
	return &Table{
		name:       name,
		schema:     schema,
		rows:       make([]*Row, 0),
		serializer: NewSerializer(),
	}
}

func (t *Table) InsertRow(row *Row) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if len(row.Values) != len(t.schema.Columns) {
		return ErrColumnCountMismatch
	}

	t.rows = append(t.rows, row)
	return nil
}

func (t *Table) SelectAll() []*Row {
	t.mu.RLock()
	defer t.mu.RUnlock()

	result := make([]*Row, len(t.rows))
	copy(result, t.rows)
	return result
}

func (t *Table) GetSchema() *Schema {
	return t.schema
}

func (t *Table) GetName() string {
	return t.name
}
