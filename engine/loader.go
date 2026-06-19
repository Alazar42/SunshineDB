package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sunshinedb/execution"
	"sunshinedb/parser"
)

type FileLoader struct {
	db       *Database
	executor *execution.Executor
}

func NewFileLoader(db *Database) *FileLoader {
	return &FileLoader{
		db:       db,
		executor: execution.NewExecutor(db),
	}
}

func (fl *FileLoader) LoadFile(filePath string) error {
	if !strings.HasSuffix(strings.ToLower(filePath), ".sun") {
		return fmt.Errorf("invalid file type: expected .sun file, got %s", filePath)
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %v", err)
	}

	commands := strings.Split(string(content), ";")
	fmt.Printf("Loading %s...\n", filepath.Base(filePath))
	executedCount := 0

	for _, cmd := range commands {
		cmd = strings.TrimSpace(cmd)
		if cmd == "" {
			continue
		}
		if err := fl.executeQuery(cmd); err != nil {
			fmt.Printf("Error executing command: %v\n", err)
			continue
		}
		executedCount++
	}

	fmt.Printf("✓ Successfully executed %d commands from %s\n\n", executedCount, filepath.Base(filePath))
	return nil
}

func (fl *FileLoader) LoadDirectory(dirPath string) error {
	files, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("failed to read directory: %v", err)
	}

	sunFiles := []string{}
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(strings.ToLower(file.Name()), ".sun") {
			sunFiles = append(sunFiles, filepath.Join(dirPath, file.Name()))
		}
	}

	if len(sunFiles) == 0 {
		return fmt.Errorf("no .sun files found in %s", dirPath)
	}

	for _, file := range sunFiles {
		if err := fl.LoadFile(file); err != nil {
			return err
		}
	}
	return nil
}

func (fl *FileLoader) executeQuery(input string) error {
	defer func() {
		if err := recover(); err != nil {
			fmt.Printf("Panic: %v\n", err)
		}
	}()

	lexer := parser.NewLexer(input)
	p := parser.NewParser(lexer)

	stmt, err := p.Parse()
	if err != nil {
		return fmt.Errorf("parse error: %v", err)
	}

	_, err = fl.executor.Execute(stmt) // ignore result, only check error
	if err != nil {
		return fmt.Errorf("execution error: %v", err)
	}
	return nil
}
