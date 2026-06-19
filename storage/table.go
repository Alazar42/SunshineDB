package storage

import (
	"sync"
)

type Table struct {
	Name   string  `gob:"name"` // exported
	Schema *Schema `gob:"schema"`
	Rows   []*Row  `gob:"rows"`
	// serializer and mu are not serialized – skip with `gob:"-"`
	serializer *Serializer  `gob:"-"`
	mu         sync.RWMutex `gob:"-"`
}

func NewTable(name string, schema *Schema) *Table {
	return &Table{
		Name:       name,
		Schema:     schema,
		Rows:       make([]*Row, 0),
		serializer: NewSerializer(),
	}
}

// All methods remain unchanged – just use t.Name, t.Schema, t.Rows internally.
func (t *Table) InsertRow(row *Row) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(row.Values) != len(t.Schema.Columns) {
		return ErrColumnCountMismatch
	}
	t.Rows = append(t.Rows, row)
	return nil
}

func (t *Table) SelectAll() []*Row {
	t.mu.RLock()
	defer t.mu.RUnlock()
	result := make([]*Row, len(t.Rows))
	copy(result, t.Rows)
	return result
}

func (t *Table) GetSchema() *Schema { return t.Schema }
func (t *Table) GetName() string    { return t.Name }
