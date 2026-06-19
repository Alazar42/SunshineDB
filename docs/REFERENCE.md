# SunshineDB - Reference Card

## Build
```bash
go build -o sunshinedb
```

---

## Three Ways to Run

### 1. REPL (Default)
```bash
./sunshinedb
```
Type SQL commands interactively. Exit with `.exit`

### 2. HTTP Server (Port 1416)
```bash
./sunshinedb --server
```
Visit `http://localhost:1416` in browser

### 3. Load .sun Files
```bash
./sunshinedb --load file.sun         # Load file + REPL
./sunshinedb --load file.sun --server # Load file + Server
./sunshinedb --load-dir ./data --server # Load all .sun files + Server
```

---

## SQL Commands

### Create Table
```sql
CREATE TABLE table_name (col1 TYPE, col2 TYPE, ...);
```

### Insert Data
```sql
INSERT INTO table_name VALUES (val1, val2, ...);
```

### Query Data
```sql
SELECT * FROM table_name;
```

---

## .sun File Format

```sql
-- Comment line
CREATE TABLE users (id INT, name TEXT);
INSERT INTO users VALUES (1, 'Alice');
INSERT INTO users VALUES (2, 'Bob');
SELECT * FROM users;
```

**Rules:**
- Each statement ends with `;`
- Comments start with `--`
- Each line is a separate command

---

## Server Endpoints

| Method | URL | Purpose |
|--------|-----|---------|
| GET | `http://localhost:1416/` | Web Dashboard |
| GET | `http://localhost:1416/health` | Health Check |
| GET | `http://localhost:1416/tables` | List Tables |
| POST | `http://localhost:1416/query` | Execute Query |

---

## cURL Examples

### Health Check
```bash
curl http://localhost:1416/health
```

### List Tables
```bash
curl http://localhost:1416/tables
```

### Create Table
```bash
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "CREATE TABLE users (id INT, name TEXT)"}'
```

### Insert Data
```bash
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "INSERT INTO users VALUES (1, '\''Alice'\'')"}'
```

### Select All
```bash
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM users"}'
```

---

## Flags

```
-server         HTTP server mode
-port int       Server port (default: 1416)
-load string    Load .sun file
-load-dir       Load all .sun files from directory
```

---

## Command Combinations

| Task | Command |
|------|---------|
| Interactive shell | `./sunshinedb` |
| Start server | `./sunshinedb --server` |
| Custom port | `./sunshinedb --server --port 8000` |
| Load file | `./sunshinedb --load data.sun` |
| Load + server | `./sunshinedb --load data.sun --server` |
| Load directory | `./sunshinedb --load-dir ./data` |
| Load dir + server | `./sunshinedb --load-dir ./data --server` |

---

## File Structure

```
sunshinedb/
├── main.go                    # Entry point
├── go.mod                     # Module config
├── parser/                    # SQL parsing
├── storage/                   # Data storage
├── execution/                 # Query execution
├── engine/                    # Database core
│   ├── database.go
│   ├── repl.go
│   ├── server.go             # NEW: HTTP server
│   ├── loader.go             # NEW: File loading
│   └── config.go
├── utils/                     # Utilities
├── types/                     # NEW: Shared types
├── examples/                  # NEW: Sample .sun files
└── *.md                       # Documentation
```

---

## Examples

### example1.sun
Users table with 5 sample records

### example2.sun
E-commerce products and inventory

### example3.sun
School system with students and courses

Load all:
```bash
./sunshinedb --load-dir examples --server
```

---

## Quick Start

```bash
# Build
go build -o sunshinedb

# REPL
./sunshinedb

# Server
./sunshinedb --server

# Load examples
./sunshinedb --load-dir examples --server

# Visit dashboard
open http://localhost:1416
```

---

## Response Format

All server responses are JSON:

```json
{
  "success": true/false,
  "message": "Description",
  "data": {...}
}
```

---

## Tips

✓ Statements must end with `;`
✓ Use `--` for comments in .sun files
✓ Port 1416 is the default server port
✓ Pre-load data files for faster startup
✓ Use REPL for development
✓ Use Server mode for production
✓ Browser dashboard at root URL

---

## Common Tasks

**Start fresh database:**
```bash
./sunshinedb
```

**Load production data:**
```bash
./sunshinedb --load production.sun --server --port 3000
```

**Test API:**
```bash
./sunshinedb --server &
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM users"}'
```

**Initialize with all examples:**
```bash
./sunshinedb --load-dir examples --server
```

---

## Troubleshooting

**Port in use:**
```bash
./sunshinedb --server --port 9999
```

**File not found:**
Use absolute path:
```bash
./sunshinedb --load /full/path/to/file.sun
```

**Parse error:**
- Check semicolons at end of statements
- Verify table names are correct
- Check SQL syntax

---

## Next Steps

1. Build: `go build -o sunshinedb`
2. Try REPL: `./sunshinedb`
3. Try Server: `./sunshinedb --server`
4. Load examples: `./sunshinedb --load-dir examples`
5. Visit dashboard: `http://localhost:1416`
6. Create your own .sun files
7. Build your app on SunshineDB!

---

## Documentation Map

- **QUICKSTART.md** - Quick overview
- **COMMANDS.md** - All commands and examples
- **SERVER.md** - Server API details
- **USAGE.md** - SQL operations
- **BUILD.md** - Build and deployment
- **NEW_FEATURES.md** - New additions
- **REFERENCE.md** - This file
- **README.md** - General info
