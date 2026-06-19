package engine

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sunshinedb/execution"
	"sunshinedb/parser"
	"sunshinedb/utils"
)

type REPL struct {
	db       *Database
	executor *execution.Executor
	printer  *utils.Printer
}

func NewREPL(db *Database) *REPL {
	return &REPL{
		db:       db,
		executor: execution.NewExecutor(db),
		printer:  utils.NewPrinter(),
	}
}

func (r *REPL) Start() {
	utils.PrintBanner()

	fmt.Printf("\n%s", utils.ColorBold+utils.ColorGreen)
	fmt.Println("Quick Start:")
	fmt.Printf("%s", utils.ColorReset)
	fmt.Println("  • Type SQL commands to interact with the database")
	fmt.Println("  • Type '.help' for available commands")
	fmt.Println("  • Type '.tables' to list all tables")
	fmt.Println("  • Type '.exit' to quit")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		utils.PrintPrompt()
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			continue
		}

		if input == ".exit" {
			utils.PrintInfo("Goodbye! See you next time 👋")
			break
		}

		if input == ".help" {
			utils.PrintCommandHelp()
			continue
		}

		if input == ".tables" {
			tables := r.db.ListTables()
			utils.PrintTableList(tables)
			continue
		}

		if strings.HasPrefix(input, ".info") {
			parts := strings.Fields(input)
			if len(parts) > 1 {
				r.showTableInfo(parts[1])
			} else {
				utils.PrintWarning("Usage: .info <table_name>")
			}
			continue
		}

		// Remove trailing semicolon
		input = strings.TrimSuffix(input, ";")

		r.executeQuery(input)
	}
}

func (r *REPL) showTableInfo(tableName string) {
	table, exists := r.db.GetTable(tableName)
	if !exists {
		utils.PrintError(fmt.Sprintf("Table '%s' not found", tableName))
		return
	}

	fmt.Println()
	utils.PrintHeader(fmt.Sprintf("Table: %s", tableName))

	headers := []string{"Column", "Type"}
	printer := utils.NewTablePrinter(headers)

	for _, col := range table.GetSchema().Columns {
		// col.Type is already a string-like type; convert to string for printing
		typeStr := string(col.Type)
		printer.AddRow([]string{col.Name, typeStr})
	}

	fmt.Println()
	printer.Print()

	fmt.Printf("\n%s→%s Total columns: %d\n\n", utils.ColorCyan, utils.ColorReset, len(table.GetSchema().Columns))
}

func (r *REPL) executeQuery(input string) {
	defer func() {
		if err := recover(); err != nil {
			utils.PrintError(fmt.Sprintf("%v", err))
		}
	}()

	lexer := parser.NewLexer(input)
	p := parser.NewParser(lexer)

	stmt, err := p.Parse()
	if err != nil {
		utils.PrintError(fmt.Sprintf("Parse error: %v", err))
		return
	}

	if err := r.executor.Execute(stmt); err != nil {
		utils.PrintError(fmt.Sprintf("Execution error: %v", err))
		return
	}
}
