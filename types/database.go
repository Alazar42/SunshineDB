package types

import (
	"encoding/gob"
	"os"
	"sync"
	"sunshinedb/storage"
)

type Database struct {
	Tables map[string]*storage.Table
	Mu     sync.RWMutex
}

func NewDatabase() *Database {
	return &Database{
		Tables: make(map[string]*storage.Table),
	}
}

func (db *Database) CreateTable(name string, table *storage.Table) {
	db.Mu.Lock()
	defer db.Mu.Unlock()
	db.Tables[name] = table
}

func (db *Database) GetTable(name string) (*storage.Table, bool) {
	db.Mu.RLock()
	defer db.Mu.RUnlock()
	table, exists := db.Tables[name]
	return table, exists
}

func (db *Database) DropTable(name string) {
	db.Mu.Lock()
	defer db.Mu.Unlock()
	delete(db.Tables, name)
}

func (db *Database) ListTables() []string {
	db.Mu.RLock()
	defer db.Mu.RUnlock()
	tables := make([]string, 0, len(db.Tables))
	for name := range db.Tables {
		tables = append(tables, name)
	}
	return tables
}

// Save snapshot (optional)
func (db *Database) Save(filename string) error {
	db.Mu.RLock()
	defer db.Mu.RUnlock()
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := gob.NewEncoder(f)
	data := struct{ Tables map[string]*storage.Table }{Tables: db.Tables}
	if err := enc.Encode(data); err != nil {
		return err
	}
	return f.Sync()
}

// Load snapshot (optional)
func (db *Database) Load(filename string) error {
	f, err := os.Open(filename)
	if err != nil {
		return nil
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	var data struct{ Tables map[string]*storage.Table }
	if err := dec.Decode(&data); err != nil {
		return err
	}
	db.Mu.Lock()
	defer db.Mu.Unlock()
	db.Tables = data.Tables
	return nil
}