# SunshineDB - Master Index

## 📖 Documentation Index

### Start Here
- **GETTING_STARTED.md** (451 lines)
  - 5-minute quickstart guide
  - Installation and build instructions
  - Three ways to use SunshineDB
  - Troubleshooting guide
  - Best practices and tips

### Quick References
- **QUICKSTART.md** (158 lines)
  - Quick overview of all features
  - Quick command reference
  - Code examples
  - Common tasks

- **REFERENCE.md** (297 lines)
  - One-page reference card
  - All commands in table format
  - cURL examples
  - Tips and tricks

### Complete Guides
- **COMMANDS.md** (405 lines)
  - Comprehensive command documentation
  - Real-world examples
  - SQL command reference
  - Complete workflow examples
  - Troubleshooting guide

- **SERVER.md** (279 lines)
  - HTTP Server API documentation
  - All endpoints explained
  - Request/response formats
  - cURL examples
  - Feature flags and configuration

### Technical Documentation
- **BUILD.md**
  - Build instructions
  - Platform-specific guides
  - Deployment information

- **USAGE.md**
  - SQL syntax guide
  - Data types supported
  - Query examples
  - Operation details

### Release Information
- **NEW_FEATURES.md** (278 lines)
  - v1.1.0 additions
  - HTTP Server details
  - .sun file support
  - Bug fixes
  - Usage examples

- **CHANGELOG.md** (248 lines)
  - Version history
  - All changes documented
  - Breaking changes (none!)
  - Migration guide
  - Roadmap

### Overview
- **README.md**
  - General project overview
  - Feature list
  - Getting started link

---

## 🎯 How to Use This Documentation

### If you want to...

**Get started quickly (5 min)**
→ Read: `GETTING_STARTED.md`

**See all available commands**
→ Read: `COMMANDS.md` or `REFERENCE.md`

**Learn about HTTP Server**
→ Read: `SERVER.md`

**Understand .sun files**
→ Read: `GETTING_STARTED.md` section 3 or `COMMANDS.md`

**Find cURL examples**
→ Read: `SERVER.md` or `REFERENCE.md`

**Deploy to production**
→ Read: `BUILD.md`

**See what's new**
→ Read: `NEW_FEATURES.md` or `CHANGELOG.md`

---

## 📂 Project Files

### Main Entry Point
```
main.go                 - CLI entry point with flag parsing
go.mod                  - Go module definition
.gitignore             - Git ignore rules
```

### Core Packages

**parser/** - SQL Parsing
- `lexer.go` - Tokenization
- `parser.go` - SQL parsing to AST
- `token.go` - Token definitions
- `ast.go` - Abstract syntax tree

**storage/** - Data Storage
- `table.go` - Table abstraction
- `row.go` - Row data structure
- `schema.go` - Schema definitions
- `serializer.go` - Data serialization
- `errors.go` - Storage errors

**execution/** - Query Execution
- `executor.go` - Query router
- `create_table.go` - CREATE TABLE handler
- `insert.go` - INSERT handler
- `select.go` - SELECT handler

**engine/** - Database Core
- `database.go` - Database engine
- `repl.go` - Interactive shell
- `server.go` - HTTP server (NEW)
- `loader.go` - File loading (NEW)
- `config.go` - Configuration

**types/** - Shared Types (NEW)
- `database.go` - Database type definition

**utils/** - Utilities
- `logger.go` - Logging utilities
- `printer.go` - Output formatting

### Examples
```
examples/
  ├── example1.sun   - Users table (5 sample users)
  ├── example2.sun   - E-commerce products
  └── example3.sun   - School system
```

---

## 🚀 Quick Start Commands

### Build
```bash
go build -o sunshinedb
```

### Run Modes
```bash
./sunshinedb                              # REPL
./sunshinedb --server                    # HTTP Server
./sunshinedb --load data.sun             # Load file
./sunshinedb --load data.sun --server    # Load + Server
./sunshinedb --load-dir examples --server # Directory + Server
```

### Test API
```bash
curl http://localhost:1416/health
curl http://localhost:1416/tables
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT * FROM users"}'
```

---

## 📊 Documentation Statistics

| Document | Lines | Purpose |
|----------|-------|---------|
| GETTING_STARTED.md | 451 | Complete guide |
| COMMANDS.md | 405 | All commands + examples |
| NEW_FEATURES.md | 278 | v1.1 additions |
| CHANGELOG.md | 248 | Version history |
| SERVER.md | 279 | Server API details |
| REFERENCE.md | 297 | Quick reference |
| QUICKSTART.md | 158 | Quick overview |
| **Total** | **2116** | **8 documents** |

---

## ✨ Feature Overview

### REPL Mode
- Interactive SQL shell
- Real-time execution
- Type `.exit` to quit

### HTTP Server (Port 1416)
- RESTful API
- JSON request/response
- Web dashboard at root URL
- 4 endpoints: `/health`, `/tables`, `/query`, `/`

### .sun File Support
- Load SQL script files
- Batch execution of statements
- Directory scanning
- Comment support

### SQL Support
- CREATE TABLE (INT, TEXT types)
- INSERT with multiple values
- SELECT * queries
- WHERE clause (partial)

### Thread-Safe Operations
- Mutex-protected tables
- Concurrent access support
- Safe for production use

---

## 🔧 Flags Reference

```
--server         Enable HTTP server mode
--port int       Server port (default: 1416)
--load string    Load .sun file before startup
--load-dir       Load all .sun files from directory
```

---

## 📝 Example .sun File

```sql
-- Create table
CREATE TABLE users (id INT, name TEXT, email TEXT);

-- Insert data
INSERT INTO users VALUES (1, 'Alice', 'alice@example.com');
INSERT INTO users VALUES (2, 'Bob', 'bob@example.com');

-- Query
SELECT * FROM users;
```

Save as `users.sun`, then:
```bash
./sunshinedb --load users.sun --server
```

---

## 🌐 API Response Format

All server responses are JSON:

```json
{
  "success": true/false,
  "message": "Description",
  "data": {...}  // Optional
}
```

---

## ✅ Supported Data Types

- **INT** - Integer numbers
- **TEXT** - Text strings
- **More types planned** for future versions

---

## 🐛 Known Limitations

- No WHERE clause filtering (partial support)
- No database persistence to disk
- No transactions/rollbacks
- No authentication
- In-memory only

---

## 🎯 Next Steps

1. **Build:** `go build -o sunshinedb`
2. **Test:** `./sunshinedb` (REPL)
3. **Server:** `./sunshinedb --server`
4. **Examples:** `./sunshinedb --load-dir examples --server`
5. **Learn:** Read the appropriate documentation above
6. **Build:** Create your own .sun files and applications

---

## 📚 Documentation Paths

**New User?**
```
GETTING_STARTED.md → QUICKSTART.md → REFERENCE.md
```

**Want to Learn Server API?**
```
SERVER.md → REFERENCE.md
```

**Need All Commands?**
```
COMMANDS.md
```

**Want Technical Details?**
```
NEW_FEATURES.md → CHANGELOG.md
```

**Building/Deploying?**
```
BUILD.md
```

---

## 💡 Pro Tips

1. **Batch Load Data:** Use `--load-dir` with multiple .sun files
2. **Pre-populate Server:** Load data before starting server with `--load`
3. **Test with cURL:** Use server mode to test API before building client
4. **Use Comments:** Add `--` comments in .sun files for clarity
5. **Check Examples:** Look at `examples/` for reference implementations

---

## 🎓 Learning Path

1. **Day 1 - Getting Started**
   - Read: GETTING_STARTED.md
   - Build and run REPL
   - Create simple table and insert data

2. **Day 2 - Server Mode**
   - Read: SERVER.md
   - Start server: `./sunshinedb --server`
   - Test API with cURL

3. **Day 3 - Advanced Usage**
   - Read: COMMANDS.md
   - Create .sun files
   - Load examples: `./sunshinedb --load-dir examples --server`
   - Build your application

4. **Day 4 - Production**
   - Read: BUILD.md
   - Deploy with pre-loaded data
   - Integrate into your project

---

## 📞 Quick Help

Having issues? Check:
1. **GETTING_STARTED.md** - Troubleshooting section
2. **COMMANDS.md** - Command reference
3. **REFERENCE.md** - Quick fixes
4. **SERVER.md** - API issues

---

## 🎉 You're Ready!

Everything is documented and ready to use. Start with **GETTING_STARTED.md** for a complete walkthrough!

**Download the project and build with:**
```bash
go build -o sunshinedb
./sunshinedb --server
```

Visit `http://localhost:1416` and start building! 🌞
