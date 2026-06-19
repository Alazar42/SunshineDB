package engine

import (
	"encoding/gob"
	"fmt"
	"os"
	"sync"
	"time"
	"sunshinedb/parser"
	"sunshinedb/execution"
)

type Transaction struct {
	ID        int
	Timestamp time.Time
	SQL       string
}

type TransactionLog struct {
	filePath string
	mu       sync.Mutex
	nextID   int
	db       *Database
	executor *execution.Executor
}

func NewTransactionLog(db *Database, executor *execution.Executor, filePath string) *TransactionLog {
	return &TransactionLog{
		filePath: filePath,
		db:       db,
		executor: executor,
	}
}

func (tl *TransactionLog) Init() error {
	f, err := os.OpenFile(tl.filePath, os.O_RDONLY, 0644)
	if err != nil {
		if os.IsNotExist(err) {
			tl.nextID = 1
			return nil
		}
		return err
	}
	defer f.Close()

	dec := gob.NewDecoder(f)
	var tx Transaction
	maxID := 0
	for {
		err := dec.Decode(&tx)
		if err != nil {
			break
		}
		if err := tl.executeSQL(tx.SQL); err != nil {
			return fmt.Errorf("replay error at tx %d: %v", tx.ID, err)
		}
		if tx.ID > maxID {
			maxID = tx.ID
		}
	}
	tl.nextID = maxID + 1
	return nil
}

func (tl *TransactionLog) Log(sql string) error {
	tl.mu.Lock()
	defer tl.mu.Unlock()

	tx := Transaction{
		ID:        tl.nextID,
		Timestamp: time.Now(),
		SQL:       sql,
	}

	f, err := os.OpenFile(tl.filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := gob.NewEncoder(f)
	if err := enc.Encode(tx); err != nil {
		return err
	}

	// Ensure data is written to disk immediately
	if err := f.Sync(); err != nil {
		return err
	}

	tl.nextID++
	return nil
}

func (tl *TransactionLog) List() ([]Transaction, error) {
	f, err := os.Open(tl.filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dec := gob.NewDecoder(f)
	var txs []Transaction
	var tx Transaction
	for {
		err := dec.Decode(&tx)
		if err != nil {
			break
		}
		txs = append(txs, tx)
	}
	return txs, nil
}

func (tl *TransactionLog) Rollback(targetID int) error {
	tl.mu.Lock()
	defer tl.mu.Unlock()

	tables := tl.db.ListTables()
	for _, name := range tables {
		tl.db.DropTable(name)
	}

	f, err := os.Open(tl.filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	dec := gob.NewDecoder(f)
	var tx Transaction
	for {
		err := dec.Decode(&tx)
		if err != nil {
			break
		}
		if tx.ID > targetID {
			break
		}
		if err := tl.executeSQL(tx.SQL); err != nil {
			return fmt.Errorf("rollback error at tx %d: %v", tx.ID, err)
		}
	}
	return nil
}

func (tl *TransactionLog) executeSQL(sql string) error {
	lexer := parser.NewLexer(sql)
	p := parser.NewParser(lexer)
	stmt, err := p.Parse()
	if err != nil {
		return err
	}
	_, err = tl.executor.Execute(stmt)
	return err
}