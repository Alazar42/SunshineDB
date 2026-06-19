package engine

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sunshinedb/execution"
	"sunshinedb/parser"
	"sunshinedb/utils"
)

type REPL struct {
	db       *Database
	executor *execution.Executor
	printer  *utils.Printer
	txLog    *TransactionLog
}

func NewREPL(db *Database, txLog *TransactionLog) *REPL {
	return &REPL{
		db:       db,
		executor: execution.NewExecutor(db),
		printer:  utils.NewPrinter(),
		txLog:    txLog,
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
	fmt.Println("  • Type '.rollback --list' to see transactions")
	fmt.Println("  • Type '.rollback <id>' to revert to that transaction")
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

		switch {
		case input == ".exit":
			utils.PrintInfo("Goodbye! See you next time 👋")
			return

		case input == ".help":
			utils.PrintCommandHelp()
			continue

		case input == ".tables":
			tables := r.db.ListTables()
			utils.PrintTableList(tables)
			continue

		case input == ".save":
			if err := r.db.Save("sunshine.db"); err != nil {
				utils.PrintError("Save failed: " + err.Error())
			} else {
				utils.PrintSuccess("Snapshot saved.")
			}
			continue

		case input == ".load":
			if err := r.db.Load("sunshine.db"); err != nil {
				utils.PrintError("Load failed: " + err.Error())
			} else {
				utils.PrintSuccess("Snapshot loaded.")
			}
			continue

		case strings.HasPrefix(input, ".rollback"):
			parts := strings.Fields(input)
			if len(parts) < 2 {
				utils.PrintWarning("Usage: .rollback --list or .rollback <id>")
				continue
			}
			if parts[1] == "--list" {
				txs, err := r.txLog.List()
				if err != nil {
					utils.PrintError("Failed to read log: " + err.Error())
				} else {
					fmt.Println()
					utils.PrintHeader("Transaction History")
					printer := utils.NewTablePrinter([]string{"ID", "Timestamp", "SQL"})
					for _, tx := range txs {
						printer.AddRow([]string{
							strconv.Itoa(tx.ID),
							tx.Timestamp.Format("15:04:05"),
							tx.SQL,
						})
					}
					printer.Print()
					fmt.Println()
				}
				continue
			}
			id, err := strconv.Atoi(parts[1])
			if err != nil {
				utils.PrintError("Invalid ID: " + parts[1])
				continue
			}
			if err := r.txLog.Rollback(id); err != nil {
				utils.PrintError("Rollback failed: " + err.Error())
			} else {
				utils.PrintSuccess(fmt.Sprintf("Rolled back to transaction %d", id))
			}
			continue

		case strings.HasPrefix(input, ".info"):
			parts := strings.Fields(input)
			if len(parts) > 1 {
				r.showTableInfo(parts[1])
			} else {
				utils.PrintWarning("Usage: .info <table_name>")
			}
			continue

		default:
			statements := strings.Split(input, ";")
			var totalRows int
			var lastError error

			for _, stmt := range statements {
				stmt = strings.TrimSpace(stmt)
				if stmt == "" {
					continue
				}

				res, err := r.executeSingleQuery(stmt)
				if err != nil {
					utils.PrintError(fmt.Sprintf("Execution error: %v", err))
					lastError = err
					break
				}

				totalRows += res.RowsAffected

				upper := strings.ToUpper(stmt)
				if strings.HasPrefix(upper, "INSERT") || strings.HasPrefix(upper, "CREATE") {
					if err := r.txLog.Log(stmt); err != nil {
						utils.PrintWarning("Failed to log transaction: " + err.Error())
					}
				}

				if strings.HasPrefix(upper, "SELECT") {
					if data, ok := res.Data.(struct{ Headers []string; Rows [][]string }); ok {
						fmt.Println()
						printer := utils.NewTablePrinter(data.Headers)
						for _, row := range data.Rows {
							printer.AddRow(row)
						}
						printer.Print()
						fmt.Println()
						utils.PrintRowCount(len(data.Rows))
					}
				}
			}

			if totalRows > 0 && lastError == nil {
				utils.PrintSuccess(fmt.Sprintf("Inserted %d row(s)", totalRows))
			}
		}
	}
}

func (r *REPL) executeSingleQuery(input string) (execution.Result, error) {
	defer func() {
		if err := recover(); err != nil {
			utils.PrintError(fmt.Sprintf("%v", err))
		}
	}()

	lexer := parser.NewLexer(input)
	p := parser.NewParser(lexer)

	stmt, err := p.Parse()
	if err != nil {
		return execution.Result{}, fmt.Errorf("parse error: %v", err)
	}

	return r.executor.Execute(stmt)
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
		typeStr := string(col.Type)
		printer.AddRow([]string{col.Name, typeStr})
	}

	fmt.Println()
	printer.Print()

	fmt.Printf("\n%s→%s Total columns: %d\n\n", utils.ColorCyan, utils.ColorReset, len(table.GetSchema().Columns))
}