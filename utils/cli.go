package utils

import (
	"fmt"
	"strings"
)

// ANSI Color codes
const (
	ColorReset   = "\033[0m"
	ColorBold    = "\033[1m"
	ColorDim     = "\033[2m"
	ColorItalic  = "\033[3m"
	ColorBlink   = "\033[5m"

	// Foreground colors
	ColorBlack   = "\033[30m"
	ColorRed     = "\033[31m"
	ColorGreen   = "\033[32m"
	ColorYellow  = "\033[33m"
	ColorBlue    = "\033[34m"
	ColorMagenta = "\033[35m"
	ColorCyan    = "\033[36m"
	ColorWhite   = "\033[37m"

	// Bright foreground colors
	ColorBrightBlack   = "\033[90m"
	ColorBrightRed     = "\033[91m"
	ColorBrightGreen   = "\033[92m"
	ColorBrightYellow  = "\033[93m"
	ColorBrightBlue    = "\033[94m"
	ColorBrightMagenta = "\033[95m"
	ColorBrightCyan    = "\033[96m"
	ColorBrightWhite   = "\033[97m"

	// Background colors
	BgBlack   = "\033[40m"
	BgRed     = "\033[41m"
	BgGreen   = "\033[42m"
	BgYellow  = "\033[43m"
	BgBlue    = "\033[44m"
	BgMagenta = "\033[45m"
	BgCyan    = "\033[46m"
	BgWhite   = "\033[47m"
)

type TablePrinter struct {
	Headers []string
	Rows    [][]string
}

func NewTablePrinter(headers []string) *TablePrinter {
	return &TablePrinter{
		Headers: headers,
		Rows:    [][]string{},
	}
}

func (t *TablePrinter) AddRow(row []string) {
	t.Rows = append(t.Rows, row)
}

func (t *TablePrinter) calculateColumnWidths() []int {
	widths := make([]int, len(t.Headers))

	// Calculate based on headers
	for i, header := range t.Headers {
		widths[i] = len(header)
	}

	// Calculate based on rows
	for _, row := range t.Rows {
		for i, cell := range row {
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	return widths
}

func (t *TablePrinter) Print() {
	if len(t.Headers) == 0 {
		return
	}

	widths := t.calculateColumnWidths()

	// Print top border
	t.printBorder(widths, "┌", "┬", "┐")

	// Print headers
	fmt.Print("│")
	for i, header := range t.Headers {
		fmt.Print(fmt.Sprintf(" %s%-*s%s ", ColorBold+ColorCyan, widths[i], header, ColorReset))
		fmt.Print("│")
	}
	fmt.Println()

	// Print header separator
	t.printBorder(widths, "├", "┼", "┤")

	// Print rows
	for _, row := range t.Rows {
		fmt.Print("│")
		for i, cell := range row {
			fmt.Print(fmt.Sprintf(" %-*s ", widths[i], cell))
			fmt.Print("│")
		}
		fmt.Println()
	}

	// Print bottom border
	t.printBorder(widths, "└", "┴", "┘")
}

func (t *TablePrinter) printBorder(widths []int, left, mid, right string) {
	fmt.Print(ColorDim + left)
	for i, width := range widths {
		fmt.Print(strings.Repeat("─", width+2))
		if i < len(widths)-1 {
			fmt.Print(mid)
		}
	}
	fmt.Println(right + ColorReset)
}

// Status message printers
func PrintSuccess(message string) {
	fmt.Printf("%s✓%s %s\n", ColorGreen, ColorReset, message)
}

func PrintError(message string) {
	fmt.Printf("%s✗%s %s\n", ColorRed, ColorReset, message)
}

func PrintWarning(message string) {
	fmt.Printf("%s⚠%s %s\n", ColorYellow, ColorReset, message)
}

func PrintInfo(message string) {
	fmt.Printf("%sℹ%s %s\n", ColorBlue, ColorReset, message)
}

func PrintBanner() {
	fmt.Printf("\n%s", ColorBold+ColorCyan)
	fmt.Println("╔═══════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                  🌞  SUNSHINEDB v1.0  🌞                          ║")
	fmt.Println("║            A Modern Go-based Relational Database                  ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════════════╝")
	fmt.Printf("%s\n", ColorReset)
}

func PrintPrompt() {
	fmt.Printf("%s>%s ", ColorBrightYellow, ColorReset)
}

func PrintSection(title string) {
	fmt.Printf("\n%s═══ %s ═══%s\n", ColorBold+ColorBlue, title, ColorReset)
}

func PrintCommandHelp() {
	fmt.Printf("\n%s", ColorBold+ColorGreen)
	fmt.Println("Available Commands:")
	fmt.Printf("%s", ColorReset)
	fmt.Println("  CREATE TABLE <name> (columns)  - Create a new table")
	fmt.Println("  INSERT INTO <table> VALUES     - Insert rows")
	fmt.Println("  SELECT * FROM <table>          - Query data")
	fmt.Println("  .help                          - Show this help")
	fmt.Println("  .tables                        - List all tables")
	fmt.Println("  .info <table>                  - Show table schema")
	fmt.Println("  .exit                          - Exit the database")
}

func PrintRowCount(count int) {
	if count == 0 {
		fmt.Printf("%s→%s %s%d rows%s\n", ColorYellow, ColorReset, ColorDim, count, ColorReset)
	} else if count == 1 {
		fmt.Printf("%s→%s %s%d row%s\n", ColorGreen, ColorReset, ColorDim, count, ColorReset)
	} else {
		fmt.Printf("%s→%s %s%d rows%s\n", ColorGreen, ColorReset, ColorDim, count, ColorReset)
	}
}

func PrintStats(stats map[string]interface{}) {
	fmt.Printf("\n%s", ColorBold+ColorMagenta)
	fmt.Println("Statistics:")
	fmt.Printf("%s", ColorReset)
	for key, value := range stats {
		fmt.Printf("  %s%-20s%s %v\n", ColorCyan, key, ColorReset, value)
	}
}

func PrintTableList(tables []string) {
	if len(tables) == 0 {
		PrintWarning("No tables found")
		return
	}

	fmt.Printf("\n%s", ColorBold+ColorGreen)
	fmt.Println("Tables in database:")
	fmt.Printf("%s", ColorReset)
	for i, table := range tables {
		fmt.Printf("  %d. %s%s%s\n", i+1, ColorBold+ColorCyan, table, ColorReset)
	}
}

func PrintColumnInfo(tableName string, columns []struct{ Name, Type string }) {
	fmt.Printf("\n%s", ColorBold+ColorGreen)
	fmt.Printf("Schema for table: %s\n", ColorBold+ColorCyan+tableName+ColorReset)
	fmt.Printf("%s\n", ColorReset)

	printer := NewTablePrinter([]string{"Column", "Type"})
	for _, col := range columns {
		printer.AddRow([]string{col.Name, col.Type})
	}
	printer.Print()
}

func PrintExecutionTime(duration string) {
	fmt.Printf("%s⏱%s Executed in %s%s%s\n", ColorMagenta, ColorReset, ColorDim, duration, ColorReset)
}

func PrintHeader(text string) {
	fmt.Printf("\n%s%s%s\n", ColorBold+ColorCyan, strings.ToUpper(text), ColorReset)
	fmt.Printf("%s%s%s\n", ColorDim, strings.Repeat("─", len(text)), ColorReset)
}

func PrintSeparator() {
	fmt.Printf("%s%s%s\n", ColorDim, strings.Repeat("─", 70), ColorReset)
}

func ClearScreen() {
	fmt.Print("\033[2J\033[H")
}
