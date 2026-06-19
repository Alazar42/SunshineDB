# SunshineDB Quick Start

## Build & Run

```bash
go build -o sunshinedb
```

## Three Ways to Use SunshineDB

### 1️⃣ REPL (Interactive Shell)
```bash
./sunshinedb

# Then type SQL commands:
sunshine> CREATE TABLE users (id INT, name TEXT);
sunshine> INSERT INTO users VALUES (1, 'Alice');
sunshine> SELECT * FROM users;
sunshine> .exit
```

### 2️⃣ HTTP Server (Port 1416)
```bash
./sunshinedb --server

# In another terminal, use curl:
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "CREATE TABLE users (id INT, name TEXT)"}'
```

### 3️⃣ Load .sun Files (SQL Scripts)
```bash
# Load single file
./sunshinedb --load examples/example1.sun

# Load directory + start server
./sunshinedb --load-dir examples --server

# Load file + REPL
./sunshinedb --load examples/example1.sun
```

---

## Create a .sun File

Create `mydata.sun`:
```sql
-- Create table
CREATE TABLE products (id INT, name TEXT, price INT);

-- Insert data
INSERT INTO products VALUES (1, 'Laptop', 999);
INSERT INTO products VALUES (2, 'Mouse', 25);

-- Query
SELECT * FROM products;
```

Load it:
```bash
./sunshinedb --load mydata.sun --server
```

---

## Server Endpoints

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/` | GET | API Documentation |
| `/health` | GET | Health check |
| `/tables` | GET | List all tables |
| `/query` | POST | Execute SQL query |

---

## Examples Included

```
examples/
  ├── example1.sun     # Users table with 5 sample records
  ├── example2.sun     # E-commerce products
  └── example3.sun     # School system (students & courses)
```

Load all:
```bash
./sunshinedb --load-dir examples --server
```

---

## Common Commands

### REPL
```sql
CREATE TABLE users (id INT, name TEXT, email TEXT);
INSERT INTO users VALUES (1, 'Alice', 'alice@example.com');
INSERT INTO users VALUES (2, 'Bob', 'bob@example.com');
SELECT * FROM users;
```

### Server (curl)
```bash
# Health check
curl http://localhost:1416/health

# List tables
curl http://localhost:1416/tables

# Create table
curl -X POST http://localhost:1416/query \
  -d '{"query": "CREATE TABLE users (id INT, name TEXT)"}'

# Insert
curl -X POST http://localhost:1416/query \
  -d '{"query": "INSERT INTO users VALUES (1, '\''Alice'\'')"}'

# Select
curl -X POST http://localhost:1416/query \
  -d '{"query": "SELECT * FROM users"}'
```

---

## Flags

```
./sunshinedb [options]

Options:
  --server           Start HTTP server mode
  --port int         Server port (default: 1416)
  --load string      Load .sun file
  --load-dir string  Load all .sun files from directory
```

---

## Tips

✅ Each SQL statement must end with `;`
✅ Use comments in .sun files: `-- Your comment`
✅ Load-dir recursively loads all .sun files
✅ Server + file loading stores data in memory
✅ Type `.exit` in REPL to quit
✅ REPL shows all output inline

---

## Need Help?

- See `SERVER.md` for detailed API documentation
- See `USAGE.md` for SQL syntax examples
- Check `examples/` folder for sample .sun files
