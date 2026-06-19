# SunshineDB - Complete Commands Guide

## Build Instructions

```bash
# Navigate to project
cd go-database-engine

# Build executable
go build -o sunshinedb

# Verify build
./sunshinedb --help  # Shows help (if available)
```

---

## Running SunshineDB

### Mode 1: REPL (Interactive Shell) - DEFAULT

```bash
./sunshinedb
```

Then use SQL commands:
```sql
sunshine> CREATE TABLE users (id INT, name TEXT, email TEXT, age INT);
sunshine> INSERT INTO users VALUES (1, 'Alice', 'alice@example.com', 28);
sunshine> INSERT INTO users VALUES (2, 'Bob', 'bob@example.com', 35);
sunshine> SELECT * FROM users;
sunshine> .exit
```

### Mode 2: HTTP Server on Port 1416

```bash
./sunshinedb --server
```

Opens at: `http://localhost:1416`

#### Server Endpoints

**Health Check:**
```bash
curl http://localhost:1416/health
```

**List Tables:**
```bash
curl http://localhost:1416/tables
```

**Execute Query (POST):**
```bash
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "CREATE TABLE users (id INT, name TEXT)"}'
```

### Mode 3: Load .sun Files

```bash
# Load single file and enter REPL
./sunshinedb --load examples/example1.sun

# Load single file and start server
./sunshinedb --load examples/example1.sun --server

# Load all .sun files from directory and enter REPL
./sunshinedb --load-dir examples

# Load all .sun files from directory and start server
./sunshinedb --load-dir examples --server

# Load multiple files sequentially
./sunshinedb --load data1.sun --load data2.sun --server
```

### Mode 4: Custom Port

```bash
./sunshinedb --server --port 9000
# Server runs on http://localhost:9000
```

---

## SQL Commands (REPL)

### CREATE TABLE
```sql
CREATE TABLE users (id INT, name TEXT, email TEXT, age INT);
CREATE TABLE products (product_id INT, name TEXT, price INT, stock INT);
CREATE TABLE courses (course_id INT, title TEXT, credits INT);
```

### INSERT
```sql
INSERT INTO users VALUES (1, 'Alice', 'alice@example.com', 28);
INSERT INTO users VALUES (2, 'Bob', 'bob@example.com', 35);
INSERT INTO products VALUES (101, 'Laptop', 999, 15);
```

### SELECT
```sql
SELECT * FROM users;
SELECT * FROM products;
SELECT * FROM courses;
```

### Query with WHERE (if supported)
```sql
SELECT * FROM users WHERE id = 1;
```

---

## Working with .sun Files

### What is a .sun File?

A `.sun` file is a SQL script containing multiple SunshineDB commands. Each statement must end with `;`

### Create a .sun File

Create `mydata.sun`:
```sql
-- This is a comment
CREATE TABLE users (id INT, name TEXT, email TEXT);
INSERT INTO users VALUES (1, 'Alice', 'alice@example.com');
INSERT INTO users VALUES (2, 'Bob', 'bob@example.com');
INSERT INTO users VALUES (3, 'Carol', 'carol@example.com');
SELECT * FROM users;
```

### Load the .sun File

```bash
./sunshinedb --load mydata.sun
```

Output:
```
Loading mydata.sun...
✓ Successfully executed 5 commands from mydata.sun

sunshine> (REPL ready)
```

### Include with Server

```bash
./sunshinedb --load mydata.sun --server
```

Now the database has pre-loaded data when server starts.

---

## Real-World Examples

### Example 1: E-Commerce Setup

**Create `store.sun`:**
```sql
-- E-commerce database setup
CREATE TABLE products (id INT, name TEXT, price INT, stock INT);
CREATE TABLE customers (id INT, name TEXT, email TEXT);
CREATE TABLE orders (order_id INT, customer_id INT, product_id INT, quantity INT);

-- Add sample data
INSERT INTO products VALUES (1, 'Laptop', 999, 10);
INSERT INTO products VALUES (2, 'Mouse', 25, 100);
INSERT INTO products VALUES (3, 'Keyboard', 75, 50);

INSERT INTO customers VALUES (1, 'John Doe', 'john@example.com');
INSERT INTO customers VALUES (2, 'Jane Smith', 'jane@example.com');

INSERT INTO orders VALUES (1001, 1, 1, 1);
INSERT INTO orders VALUES (1002, 2, 2, 2);
```

**Load and serve:**
```bash
./sunshinedb --load store.sun --server
```

**Query via cURL:**
```bash
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM products"}'
```

### Example 2: School Management

**Create `school.sun`:**
```sql
CREATE TABLE students (student_id INT, name TEXT, major TEXT, year INT);
CREATE TABLE courses (course_id INT, title TEXT, instructor TEXT, credits INT);

INSERT INTO students VALUES (1001, 'John Doe', 'CS', 3);
INSERT INTO students VALUES (1002, 'Jane Smith', 'CS', 2);
INSERT INTO students VALUES (1003, 'Mike Johnson', 'Math', 4);

INSERT INTO courses VALUES (201, 'Data Structures', 'Dr. Smith', 3);
INSERT INTO courses VALUES (202, 'Web Dev', 'Prof. Johnson', 4);
INSERT INTO courses VALUES (203, 'Databases', 'Dr. Lee', 3);
```

**Load:**
```bash
./sunshinedb --load school.sun
```

**Use in REPL:**
```sql
sunshine> SELECT * FROM students;
sunshine> SELECT * FROM courses;
```

### Example 3: Multiple Files with Directory Loading

**Directory structure:**
```
project/
├── data/
│   ├── users.sun
│   ├── products.sun
│   └── orders.sun
├── sunshinedb
```

**Load all:**
```bash
./sunshinedb --load-dir data --server
```

This loads all three files into the database before starting the server.

---

## Complete Workflow Example

### Step 1: Create SQL script

**File: `business_data.sun`**
```sql
-- Company database
CREATE TABLE employees (emp_id INT, name TEXT, department TEXT, salary INT);
CREATE TABLE projects (proj_id INT, name TEXT, budget INT, emp_id INT);

INSERT INTO employees VALUES (1, 'Alice', 'Engineering', 75000);
INSERT INTO employees VALUES (2, 'Bob', 'Sales', 65000);
INSERT INTO employees VALUES (3, 'Carol', 'Engineering', 80000);

INSERT INTO projects VALUES (101, 'Website Redesign', 50000, 1);
INSERT INTO projects VALUES (102, 'Mobile App', 100000, 3);
INSERT INTO projects VALUES (103, 'CRM System', 75000, 2);

SELECT * FROM employees;
SELECT * FROM projects;
```

### Step 2: Load and Run Server

```bash
./sunshinedb --load business_data.sun --server
```

Output:
```
Loading business_data.sun...
✓ Successfully executed 8 commands from business_data.sun

╔════════════════════════════════════════╗
║    SunshineDB Server Started           ║
║    Listening on http://localhost:1416  ║
╚════════════════════════════════════════╝

Available endpoints:
  GET  /health        - Health check
  GET  /tables        - List all tables
  POST /query         - Execute SQL query
```

### Step 3: Use the API

```bash
# Check health
curl http://localhost:1416/health

# List tables
curl http://localhost:1416/tables

# Query employees
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM employees"}'

# Create new table
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "CREATE TABLE departments (dept_id INT, name TEXT)"}'
```

---

## Command Reference

| Task | Command |
|------|---------|
| Build | `go build -o sunshinedb` |
| REPL Mode | `./sunshinedb` |
| Server Mode | `./sunshinedb --server` |
| Custom Port | `./sunshinedb --server --port 8000` |
| Load .sun File | `./sunshinedb --load data.sun` |
| Load Directory | `./sunshinedb --load-dir ./data` |
| Load + Server | `./sunshinedb --load data.sun --server` |
| Load Dir + Server | `./sunshinedb --load-dir ./data --server` |

---

## Useful cURL Commands for Server

```bash
# Pretty print JSON response
curl -s http://localhost:1416/health | python -m json.tool

# Save response to file
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM users"}' > response.json

# Batch multiple queries
for query in "CREATE TABLE test (id INT)" "INSERT INTO test VALUES (1)"; do
  curl -X POST http://localhost:1416/query \
    -H "Content-Type: application/json" \
    -d "{\"query\": \"$query\"}"
done
```

---

## Tips & Best Practices

✅ **Always end statements with `;`** in .sun files
✅ **Use comments** in .sun files: `-- Your comment`
✅ **Load data files before starting server** for better startup
✅ **Use REPL for testing**, server for production use
✅ **Create descriptive table names** for clarity
✅ **Group related operations** in .sun files
✅ **Use lowercase for keywords** in queries

---

## Troubleshooting

**Issue: "port already in use"**
```bash
./sunshinedb --server --port 9999
```

**Issue: "file not found"**
- Use absolute path: `./sunshinedb --load /full/path/to/data.sun`
- Ensure .sun file has correct extension

**Issue: "Parse error: expected FROM"**
- Ensure table names are correct
- Check statement formatting
- Verify statements end with `;`

**Issue: Server won't start**
- Check if port 1416 is already in use
- Verify no other instance is running
- Try `--port` flag with different port

---

## Examples Folder Contents

The `examples/` folder includes pre-built .sun files:

- `example1.sun` - Users table with sample data
- `example2.sun` - Products and e-commerce
- `example3.sun` - School system (students & courses)

Load all examples:
```bash
./sunshinedb --load-dir examples --server
```

---

## Next Steps

1. Build the project: `go build -o sunshinedb`
2. Try REPL: `./sunshinedb`
3. Try server: `./sunshinedb --server`
4. Load examples: `./sunshinedb --load-dir examples --server`
5. Create your own .sun files
6. Build your application on top of SunshineDB!
