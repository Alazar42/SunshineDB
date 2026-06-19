# SunshineDB Server & File Loading Guide

## Overview

SunshineDB now supports:
1. **REPL Mode** - Interactive SQL shell (default)
2. **Server Mode** - HTTP API on port 1416
3. **File Loading** - Execute `.sun` SQL files

## Quick Start

### REPL Mode (Default)
```bash
./sunshinedb
```

### Server Mode
```bash
./sunshinedb --server
# or with custom port
./sunshinedb --server --port 9999
```

Server runs on `http://localhost:1416`

### Load .sun File
```bash
./sunshinedb --load examples/example1.sun
# Load and then start REPL
```

### Load All Files from Directory
```bash
./sunshinedb --load-dir examples
# Load all .sun files from examples folder
```

### Combine: Load File + Start Server
```bash
./sunshinedb --load examples/example1.sun --server
```

---

## .sun Files (SunshineDB SQL)

### What is a .sun file?
A `.sun` file is a SQL script file containing SunshineDB commands. Each statement should end with `;`

### Structure
```sql
-- Comments start with --
CREATE TABLE tablename (col1 TYPE, col2 TYPE);
INSERT INTO tablename VALUES (val1, val2);
SELECT * FROM tablename;
```

### Example .sun File
```sql
-- Create users table
CREATE TABLE users (id INT, name TEXT, email TEXT);

-- Insert data
INSERT INTO users VALUES (1, 'Alice', 'alice@example.com');
INSERT INTO users VALUES (2, 'Bob', 'bob@example.com');

-- Query
SELECT * FROM users;
```

---

## HTTP Server API

### Base URL
```
http://localhost:1416
```

### Endpoints

#### 1. Health Check
```bash
curl http://localhost:1416/health
```

**Response:**
```json
{
  "success": true,
  "message": "SunshineDB is healthy"
}
```

#### 2. List Tables
```bash
curl http://localhost:1416/tables
```

**Response:**
```json
{
  "success": true,
  "message": "Found 2 table(s)",
  "data": ["users", "products"]
}
```

#### 3. Execute Query
```bash
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM users"}'
```

**Request Body:**
```json
{
  "query": "CREATE TABLE users (id INT, name TEXT)"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Query executed successfully"
}
```

---

## Usage Examples

### Example 1: Basic Workflow

**Terminal 1 - Start Server:**
```bash
./sunshinedb --server
```

**Terminal 2 - Use cURL:**
```bash
# Create table
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "CREATE TABLE users (id INT, name TEXT)"}'

# Insert data
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "INSERT INTO users VALUES (1, '\''Alice'\'')"}'

# Query data
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM users"}'
```

### Example 2: Load Pre-built Data

Create `mydata.sun`:
```sql
CREATE TABLE employees (emp_id INT, name TEXT, department TEXT, salary INT);
INSERT INTO employees VALUES (1, 'John', 'IT', 50000);
INSERT INTO employees VALUES (2, 'Jane', 'HR', 45000);
INSERT INTO employees VALUES (3, 'Mike', 'IT', 52000);
SELECT * FROM employees;
```

Load and start server:
```bash
./sunshinedb --load mydata.sun --server
```

### Example 3: Batch Load Multiple Files

```bash
./sunshinedb --load-dir examples --server
```

This loads all `.sun` files from the `examples` directory, then starts the HTTP server with pre-populated data.

---

## Server API Response Format

All responses follow this JSON structure:

```json
{
  "success": boolean,      // true if successful
  "message": string,       // Descriptive message
  "data": object/array     // Response data (if applicable)
}
```

### Success Response (200 OK)
```json
{
  "success": true,
  "message": "Query executed successfully"
}
```

### Error Responses

**Bad Request (400)**
```json
{
  "success": false,
  "message": "Parse error: expected FROM, got *"
}
```

**Server Error (500)**
```json
{
  "success": false,
  "message": "Execution error: table not found"
}
```

---

## Command Line Flags

```
-server         Run in HTTP server mode (default: REPL)
-port int       Server port (default: 1416)
-load string    Load and execute a .sun file
-load-dir       Load all .sun files from directory
```

### Examples
```bash
./sunshinedb                                    # REPL mode
./sunshinedb --server                          # Server mode, port 1416
./sunshinedb --server --port 8080              # Server mode, custom port
./sunshinedb --load data.sun                   # Load file + REPL
./sunshinedb --load data.sun --server          # Load file + Server
./sunshinedb --load-dir ./data                 # Load directory + REPL
./sunshinedb --load-dir ./data --server        # Load directory + Server
```

---

## Web Dashboard

Visit `http://localhost:1416` in your browser for an interactive dashboard with documentation and examples.

---

## Tips & Tricks

- Use comments in `.sun` files with `--` prefix
- Each SQL statement must end with `;`
- Use `.load-dir` to initialize database with multiple data files
- Server stays running until manually stopped (Ctrl+C)
- All data is in-memory; restart to clear

---

## Troubleshooting

**"Port already in use"**
```bash
./sunshinedb --server --port 9999
```

**"File not found"**
- Ensure `.sun` file exists in current directory
- Use absolute path: `/path/to/file.sun`

**"Parse error"**
- Check SQL syntax
- Ensure statements end with `;`
- View examples in `examples/` folder
