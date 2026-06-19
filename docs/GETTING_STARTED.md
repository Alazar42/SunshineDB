# SunshineDB - Getting Started Guide

Welcome to SunshineDB! This guide will help you get up and running in 5 minutes.

---

## Installation

### 1. Prerequisites
- Go 1.16+ installed on your machine
- Terminal/Command prompt

### 2. Download & Extract

Extract the `sunshinedb` folder to your desired location.

### 3. Build

```bash
cd sunshinedb
go build -o sunshinedb
```

**Windows:**
```bash
go build -o sunshinedb.exe
```

✅ You now have an executable `sunshinedb` (or `sunshinedb.exe` on Windows)

---

## Run in 3 Ways

### Way 1: Interactive Shell (REPL)

```bash
./sunshinedb
```

You'll see:
```
╔═══════════════════════════════════════╗
║    Welcome to SunshineDB v1.0        ║
║    A Go-based Relational Database    ║
╚═══════════════════════════════════════╝

Type SQL commands (e.g., CREATE TABLE, INSERT, SELECT)
Type '.exit' to quit

sunshine> 
```

**Try these commands:**

```sql
sunshine> CREATE TABLE users (id INT, name TEXT, email TEXT);
sunshine> INSERT INTO users VALUES (1, 'Alice', 'alice@example.com');
sunshine> INSERT INTO users VALUES (2, 'Bob', 'bob@example.com');
sunshine> SELECT * FROM users;
sunshine> .exit
```

Exit with `.exit` or `Ctrl+C`

### Way 2: HTTP Server (For APIs)

```bash
./sunshinedb --server
```

You'll see:
```
╔════════════════════════════════════════╗
║    SunshineDB Server Started           ║
║    Listening on http://localhost:1416  ║
╚════════════════════════════════════════╝

Available endpoints:
  GET  /health        - Health check
  GET  /tables        - List all tables
  POST /query         - Execute SQL query
```

**Open in browser:** `http://localhost:1416`

**Test the API in another terminal:**
```bash
# Check health
curl http://localhost:1416/health

# Create table
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "CREATE TABLE users (id INT, name TEXT)"}'

# Insert data
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "INSERT INTO users VALUES (1, '\''Alice'\'')"}'

# Query
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM users"}'
```

### Way 3: Load Pre-Built Files (.sun)

#### Create a SQL file: `mydata.sun`
```sql
-- My first SunshineDB file
CREATE TABLE products (id INT, name TEXT, price INT);
INSERT INTO products VALUES (1, 'Laptop', 999);
INSERT INTO products VALUES (2, 'Mouse', 25);
INSERT INTO products VALUES (3, 'Keyboard', 75);
SELECT * FROM products;
```

#### Load it into REPL:
```bash
./sunshinedb --load mydata.sun
```

#### Or load it with Server:
```bash
./sunshinedb --load mydata.sun --server
# Database pre-populated, server ready to use
```

---

## Try the Examples

Pre-built example files are included:

```bash
# Load all examples
./sunshinedb --load-dir examples --server
```

This loads:
- `example1.sun` - Users table (5 sample records)
- `example2.sun` - E-commerce products
- `example3.sun` - School system (students & courses)

Now use the API:
```bash
curl http://localhost:1416/tables
# Response: ["users", "products", "students", "courses"]

curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM users"}'
```

---

## Create Your First Database

### Step 1: Write SQL Script

**Create `company.sun`:**
```sql
-- Company database setup
CREATE TABLE employees (emp_id INT, name TEXT, department TEXT);
CREATE TABLE departments (dept_id INT, dept_name TEXT, budget INT);

-- Add employees
INSERT INTO employees VALUES (1, 'Alice', 'Engineering');
INSERT INTO employees VALUES (2, 'Bob', 'Sales');
INSERT INTO employees VALUES (3, 'Carol', 'Engineering');

-- Add departments
INSERT INTO departments VALUES (1, 'Engineering', 500000);
INSERT INTO departments VALUES (2, 'Sales', 300000);

-- View data
SELECT * FROM employees;
SELECT * FROM departments;
```

### Step 2: Run It

```bash
# Option A: Load and use REPL
./sunshinedb --load company.sun

# Option B: Load and start server
./sunshinedb --load company.sun --server
```

### Step 3: Query the Data

**Via REPL:**
```sql
sunshine> SELECT * FROM employees;
sunshine> SELECT * FROM departments;
```

**Via Server:**
```bash
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM employees"}'
```

---

## Common Tasks

### Create a Table
```sql
CREATE TABLE users (user_id INT, name TEXT, email TEXT, age INT);
```

### Add Data
```sql
INSERT INTO users VALUES (1, 'Alice', 'alice@example.com', 28);
INSERT INTO users VALUES (2, 'Bob', 'bob@example.com', 35);
```

### View All Data
```sql
SELECT * FROM users;
```

### Find by ID
```sql
SELECT * FROM users WHERE user_id = 1;
```

### List All Tables
```bash
# Via server API
curl http://localhost:1416/tables
```

---

## All Command Options

```bash
# REPL (default)
./sunshinedb

# HTTP Server (port 1416)
./sunshinedb --server

# Custom port
./sunshinedb --server --port 9000

# Load .sun file
./sunshinedb --load data.sun

# Load .sun file + REPL
./sunshinedb --load data.sun

# Load .sun file + Server
./sunshinedb --load data.sun --server

# Load all .sun files from directory
./sunshinedb --load-dir ./data

# Load directory + Server
./sunshinedb --load-dir ./data --server

# Combine multiple options
./sunshinedb --load-dir ./data --load extra.sun --server --port 8080
```

---

## Quick Reference

| Task | Command |
|------|---------|
| Interactive SQL | `./sunshinedb` |
| Start API server | `./sunshinedb --server` |
| Load SQL file | `./sunshinedb --load file.sun` |
| Load all SQL files | `./sunshinedb --load-dir ./data` |
| Start server with data | `./sunshinedb --load file.sun --server` |
| Custom port | `./sunshinedb --server --port 3000` |

---

## .sun File Rules

1. **File extension:** `.sun`
2. **Statement ending:** Each statement must end with `;`
3. **Comments:** Use `--` for comments
4. **Format:**
   ```sql
   -- This is a comment
   CREATE TABLE name (col1 TYPE, col2 TYPE);
   INSERT INTO name VALUES (val1, val2);
   SELECT * FROM name;
   ```

---

## API Response Format

All server responses are JSON:

**Success:**
```json
{
  "success": true,
  "message": "Query executed successfully"
}
```

**Error:**
```json
{
  "success": false,
  "message": "Error description"
}
```

**With Data:**
```json
{
  "success": true,
  "message": "Found 2 table(s)",
  "data": ["users", "products"]
}
```

---

## Tips for Success

✅ **Always end SQL statements with `;`**
```sql
CREATE TABLE users (id INT);  ← semicolon required
```

✅ **Use lowercase for best compatibility**
```sql
-- Good
create table users (id int);
-- Also works
CREATE TABLE users (ID INT);
```

✅ **Use meaningful table names**
```sql
CREATE TABLE customers (id INT);  ← clear
CREATE TABLE t1 (id INT);         ← avoid
```

✅ **Comment your .sun files**
```sql
-- Initialize user table
CREATE TABLE users (id INT, name TEXT);

-- Add sample users
INSERT INTO users VALUES (1, 'Alice');
```

✅ **Test in REPL first**
```bash
./sunshinedb
sunshine> CREATE TABLE test (id INT);
sunshine> INSERT INTO test VALUES (1);
sunshine> SELECT * FROM test;
```

---

## Troubleshooting

### Issue: "Parse error: expected FROM"
**Solution:** Check SQL syntax
```sql
-- Wrong
SELECT * FROM  users;  ← typo
-- Correct
SELECT * FROM users;
```

### Issue: "file not found"
**Solution:** Use correct file path
```bash
# Wrong - file is in current directory
./sunshinedb --load /wrong/path/data.sun

# Correct
./sunshinedb --load data.sun

# Or use full path
./sunshinedb --load /Users/name/projects/data.sun
```

### Issue: "port already in use"
**Solution:** Use different port
```bash
./sunshinedb --server --port 9000
```

### Issue: No output after query
**In REPL:** Output displays inline
```bash
sunshine> SELECT * FROM users;
# Output shows here automatically
```

**Via API:** Check response
```bash
curl http://localhost:1416/health | python -m json.tool
```

---

## Next Steps

1. ✅ **Install:** Build with `go build -o sunshinedb`
2. ✅ **Try REPL:** Run `./sunshinedb`
3. ✅ **Try Server:** Run `./sunshinedb --server`
4. ✅ **Load Examples:** Run `./sunshinedb --load-dir examples --server`
5. ✅ **Create Your Own:** Make a .sun file for your data
6. ✅ **Build Your App:** Use the API for your applications

---

## Documentation

For more details, see:
- **COMMANDS.md** - All available commands
- **SERVER.md** - Server API documentation
- **REFERENCE.md** - Quick reference
- **NEW_FEATURES.md** - What's new in v1.1
- **CHANGELOG.md** - Version history

---

## Support

Having issues? Check:
1. File paths are correct
2. Statements end with `;`
3. Table names are spelled correctly
4. Port 1416 isn't already in use
5. Go is installed: `go version`

---

**You're all set! Start building with SunshineDB today! 🌞**
