# SunshineDB CLI - Beautiful Terminal UI

SunshineDB now features a modern, colorful CLI interface with beautiful table formatting and status messages.

## Features

### 1. Beautiful Banner
When you start the REPL, you'll see a colorful banner:

```
╔═══════════════════════════════════════════════════════════════════╗
║                  🌞  SUNSHINEDB v1.0  🌞                          ║
║            A Modern Go-based Relational Database                  ║
╚═══════════════════════════════════════════════════════════════════╝
```

### 2. Colored Table Output
All query results display in a beautiful formatted table:

```
┌─────────┬───────┐
│ id      │ name  │
├─────────┼───────┤
│ 1       │ Alice │
│ 2       │ Bob   │
└─────────┴───────┘

→ 2 rows
```

### 3. Status Messages
Operations show colored status indicators:

- ✓ Success messages (green)
- ✗ Error messages (red)  
- ⚠ Warnings (yellow)
- ℹ Info messages (blue)

### 4. Enhanced Prompts
Interactive prompt with color highlighting:

```
> 
```

### 5. Helpful Commands

#### `.help` - Show all commands
```
> .help

Available Commands:
  CREATE TABLE <name> (columns)  - Create a new table
  INSERT INTO <table> VALUES     - Insert rows
  SELECT * FROM <table>          - Query data
  .help                          - Show this help
  .tables                        - List all tables
  .info <table>                  - Show table schema
  .exit                          - Exit the database
```

#### `.tables` - List all tables
```
> .tables

Tables in database:
  1. users
  2. products
```

#### `.info <table>` - Show table schema
```
> .info users

═══ Table: users ═══

┌────────┬──────┐
│ Column │ Type │
├────────┼──────┤
│ id     │ INT  │
│ name   │ TEXT │
└────────┴──────┘

→ Total columns: 2
```

## Color Scheme

The CLI uses a professional color scheme:

- **Cyan**: Headers, table borders, column names
- **Green**: Success messages, positive operations
- **Red**: Error messages, failures
- **Yellow**: Warnings, row counts
- **Blue**: Info messages, sections
- **Magenta**: Statistics and special info
- **Bold**: Emphasis on important text
- **Dim**: Borders, separators, secondary info

## Example Session

```bash
$ ./sunshinedb

╔═══════════════════════════════════════════════════════════════════╗
║                  🌞  SUNSHINEDB v1.0  🌞                          ║
║            A Modern Go-based Relational Database                  ║
╚═══════════════════════════════════════════════════════════════════╝

Quick Start:
  • Type SQL commands to interact with the database
  • Type '.help' for available commands
  • Type '.tables' to list all tables
  • Type '.exit' to quit

> CREATE TABLE users (id INT, name TEXT);
✓ Table 'users' created with 2 column(s)

> INSERT INTO users VALUES (1, 'Alice');
✓ Inserted 1 row into 'users'

> INSERT INTO users VALUES (2, 'Bob');
✓ Inserted 1 row into 'users'

> SELECT * FROM users;

┌────┬───────┐
│ id │ name  │
├────┼───────┤
│ 1  │ Alice │
│ 2  │ Bob   │
└────┴───────┘

→ 2 rows

> .tables

Tables in database:
  1. users

> .exit
ℹ Goodbye! See you next time 👋
```

## UI Components

### TablePrinter
Displays data in a formatted box-drawing table:

```go
table := utils.NewTablePrinter([]string{"Column1", "Column2"})
table.AddRow([]string{"Value1", "Value2"})
table.Print()
```

### Status Functions

```go
utils.PrintSuccess("Operation completed")    // ✓ Green
utils.PrintError("Operation failed")         // ✗ Red
utils.PrintWarning("Check this")             // ⚠ Yellow
utils.PrintInfo("FYI...")                    // ℹ Blue
utils.PrintHeader("Section Title")           // Bold blue
utils.PrintRowCount(42)                      // → 42 rows
utils.PrintTableList(tables)                 // List tables
utils.PrintCommandHelp()                     // Show commands
```

## ANSI Color Codes Used

The CLI uses standard ANSI escape sequences:

- `\033[0m` - Reset all
- `\033[1m` - Bold
- `\033[2m` - Dim
- `\033[31m` - Red foreground
- `\033[32m` - Green foreground
- `\033[33m` - Yellow foreground
- `\033[34m` - Blue foreground
- `\033[35m` - Magenta foreground
- `\033[36m` - Cyan foreground

## Compatibility

The CLI works best on:

- **Windows 10+**: With Windows Terminal or PowerShell 7+
- **macOS**: Native Terminal or iTerm2
- **Linux**: Any modern terminal (bash, zsh, etc.)

### Note for Windows CMD
Standard Windows CMD may not support ANSI colors. Use:
- Windows Terminal (recommended)
- PowerShell 7+
- Git Bash
- WSL (Windows Subsystem for Linux)

## Customization

To disable colors (in scripts or piped output):

The CLI automatically detects if output is piped and will adapt accordingly.

## Table Formatting Rules

- **Minimum column width**: Based on header and content
- **Borders**: Unicode box-drawing characters
- **Alignment**: Left-aligned for all content
- **Padding**: 1 space on each side of content

Example with varying widths:

```
┌─────────┬──────┬────────────┐
│ ShortID │ Name │ Description│
├─────────┼──────┼────────────┤
│ 1       │ Test │ A short... │
│ 123     │ Prod │ A very lo..│
└─────────┴──────┴────────────┘
```

## Performance

- No external dependencies - uses Go standard library
- Efficient string building and formatting
- Minimal memory overhead
- Fast rendering even with large result sets

## Future Enhancements

Planned UI improvements:
- [ ] Configurable color schemes
- [ ] Dark/Light theme modes
- [ ] Progress bars for large operations
- [ ] Search/filter in results
- [ ] Copy to clipboard
- [ ] Export as CSV/JSON
