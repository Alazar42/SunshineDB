# SunshineDB CLI - Visual Showcase

## 🌟 Beautiful CLI Interface Examples

### 1. Application Startup

```
╔═══════════════════════════════════════════════════════════════════╗
║                  🌞  SUNSHINEDB v1.0  🌞                          ║
║            A Modern Go-based Relational Database                  ║
╚═══════════════════════════════════════════════════════════════════╝

Quick Start:
  • Type SQL commands to interact with the database
  • Type '.help' for available commands
  • Type '.tables' to list all tables
  • Type '.exit' to quit

>
```

### 2. Table Creation with Success Message

```
> CREATE TABLE employees (id INT, name TEXT, salary INT);
✓ Table 'employees' created with 3 column(s)
```

### 3. Data Insertion with Success

```
> INSERT INTO employees VALUES (1, 'Alice', 75000);
✓ Inserted 1 row into 'employees'

> INSERT INTO employees VALUES (2, 'Bob', 65000);
✓ Inserted 1 row into 'employees'

> INSERT INTO employees VALUES (3, 'Charlie', 80000);
✓ Inserted 1 row into 'employees'
```

### 4. Query Results in Beautiful Table Format

```
> SELECT * FROM employees;

┌────┬─────────┬────────┐
│ id │ name    │ salary │
├────┼─────────┼────────┤
│ 1  │ Alice   │ 75000  │
│ 2  │ Bob     │ 65000  │
│ 3  │ Charlie │ 80000  │
└────┴─────────┴────────┘

→ 3 rows
```

### 5. List All Tables

```
> .tables

Tables in database:
  1. employees
  2. departments
  3. projects
```

### 6. View Table Schema

```
> .info employees

═══ Table: employees ═══

┌────────┬──────┐
│ Column │ Type │
├────────┼──────┤
│ id     │ INT  │
│ name   │ TEXT │
│ salary │ INT  │
└────────┴──────┘

→ Total columns: 3
```

### 7. Help Display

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

### 8. Error Handling

```
> SELECT * FROM nonexistent;
✗ Execution error: table not found
```

### 9. Warning Messages

```
> INSERT INTO users VALUES ('not', 'enough', 'values');
⚠ Column count mismatch: expected 4, got 3
```

### 10. Exit Message

```
> .exit
ℹ Goodbye! See you next time 👋
```

## 📊 Color & Styling Examples

### Color Usage Chart

| Element | Display | Example |
|---------|---------|---------|
| **Headers** | Cyan + Bold | `│ Column │ Type │` |
| **Success** | Green with ✓ | `✓ Operation completed` |
| **Error** | Red with ✗ | `✗ Something failed` |
| **Warning** | Yellow with ⚠ | `⚠ Be careful` |
| **Info** | Blue with ℹ | `ℹ Note here` |
| **Row Count** | Yellow Dim | `→ 42 rows` |
| **Borders** | Cyan Dim | `├────┼─────┤` |
| **Prompt** | Yellow Bold | `> ` |

## 🎨 Table Styling Examples

### Small Table
```
┌──┬──────┐
│ id │ name   │
├──┼──────┤
│ 1  │ Alice  │
└──┴──────┘
```

### Medium Table
```
┌────┬──────────┬────────┐
│ id │ username │ active │
├────┼──────────┼────────┤
│ 1  │ alice    │ true   │
│ 2  │ bob      │ false  │
└────┴──────────┴────────┘
```

### Large Table
```
┌────┬──────────────┬──────────┬───────────────┬──────────┐
│ id │ name         │ email    │ phone         │ country  │
├────┼──────────────┼──────────┼───────────────┼──────────┤
│ 1  │ Alice Smith  │ a@ex.com │ 555-0001      │ USA      │
│ 2  │ Bob Johnson  │ b@ex.com │ 555-0002      │ Canada   │
│ 3  │ Carol Davis  │ c@ex.com │ 555-0003      │ UK       │
│ 4  │ David Miller │ d@ex.com │ 555-0004      │ USA      │
└────┴──────────────┴──────────┴───────────────┴──────────┘
```

## 🔄 Complete Session Example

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

> CREATE TABLE products (id INT, name TEXT, price INT);
✓ Table 'products' created with 3 column(s)

> INSERT INTO products VALUES (1, 'Laptop', 1299);
✓ Inserted 1 row into 'products'

> INSERT INTO products VALUES (2, 'Mouse', 29);
✓ Inserted 1 row into 'products'

> INSERT INTO products VALUES (3, 'Monitor', 399);
✓ Inserted 1 row into 'products'

> INSERT INTO products VALUES (4, 'Keyboard', 149);
✓ Inserted 1 row into 'products'

> SELECT * FROM products;

┌────┬─────────┬───────┐
│ id │ name    │ price │
├────┼─────────┼───────┤
│ 1  │ Laptop  │ 1299  │
│ 2  │ Mouse   │ 29    │
│ 3  │ Monitor │ 399   │
│ 4  │ Keyboard│ 149   │
└────┴─────────┴───────┘

→ 4 rows

> .tables

Tables in database:
  1. products

> .info products

═══ Table: products ═══

┌────────┬──────┐
│ Column │ Type │
├────────┼──────┤
│ id     │ INT  │
│ name   │ TEXT │
│ price  │ INT  │
└────────┴──────┘

→ Total columns: 3

> .help

Available Commands:
  CREATE TABLE <name> (columns)  - Create a new table
  INSERT INTO <table> VALUES     - Insert rows
  SELECT * FROM <table>          - Query data
  .help                          - Show this help
  .tables                        - List all tables
  .info <table>                  - Show table schema
  .exit                          - Exit the database

> .exit
ℹ Goodbye! See you next time 👋

$
```

## 🎯 UI Components Breakdown

### TablePrinter Component
- Automatic column width calculation
- Unicode box-drawing borders
- Color-coded headers
- Centered content alignment
- Professional spacing

### Status Message System
- ✓ Success indicators (Green)
- ✗ Error indicators (Red)
- ⚠ Warning indicators (Yellow)
- ℹ Info indicators (Blue)
- → Row count indicators
- ═ Section headers

### Interactive Commands
- Help system (.help)
- Table listing (.tables)
- Schema display (.info)
- Clean exit (.exit)

## 🌈 ANSI Color Sequences Used

```
Reset:           \033[0m
Bold:            \033[1m
Dim:             \033[2m

Cyan Bold:       \033[1;36m
Green:           \033[32m
Red:             \033[31m
Yellow:          \033[33m
Blue:            \033[34m
Magenta:         \033[35m

Dim Cyan:        \033[2;36m
Dim Yellow:      \033[2;33m
```

## 💡 Key Features Highlighted

### 1. Automatic Column Sizing
```
┌────┬──────────────┐  ← Small ID column
│ id │ Description  │  ← Large description column
├────┼──────────────┤
│ 1  │ A very lo... │
└────┴──────────────┘
```

### 2. Consistent Borders
```
┌─ Top left
│ Left side
├─ Middle separator
└─ Bottom left
─ Horizontal line
┬ Top intersection
┼ Center intersection
┤ Right middle
┐ Top right
┤ Right separator
┘ Bottom right
```

### 3. Clear Row Counts
```
→ 0 rows        (warning, no results)
→ 1 row         (single result)
→ 42 rows       (multiple results)
```

### 4. Section Headers
```
═══ Section Title ═══
(Blue bold with separator)
```

## 📱 Responsive Design

The UI adapts to content:

**Narrow Content:**
```
┌──┬─┐
│ a│b│
└──┴─┘
```

**Wide Content:**
```
┌──────────────────┬────────────────────────┐
│ Very Long Header │ Another Long Header    │
└──────────────────┴────────────────────────┘
```

## ✨ Visual Hierarchy

1. **Banner** - Eye-catching startup
2. **Command Prompt** - Clear input point
3. **Status Messages** - Immediate feedback
4. **Result Tables** - Professional display
5. **Row Counts** - Confirmation of operation
6. **Help Text** - Guidance when needed

## 🎪 Try It Yourself

To see all these features in action:

```bash
go build -o sunshinedb
./sunshinedb
```

Then try:
- `CREATE TABLE demo (id INT, text TEXT);`
- `INSERT INTO demo VALUES (1, 'Hello');`
- `INSERT INTO demo VALUES (2, 'World');`
- `SELECT * FROM demo;`
- `.tables`
- `.info demo`
- `.help`

Enjoy the beautiful new CLI! 🌟
