# SunshineDB - Changelog

## Version 1.1.0 - File Loading & HTTP Server

### New Features

#### 1. HTTP Server (Port 1416)
- **Module:** `engine/server.go` (192 lines)
- RESTful API for querying the database
- JSON request/response format
- Multiple endpoints for database operations
- Web dashboard with API documentation
- Configurable port via `--port` flag

**Endpoints:**
- `GET /` - Web dashboard
- `GET /health` - Health check
- `GET /tables` - List all tables
- `POST /query` - Execute SQL query

#### 2. .sun File Support
- **Module:** `engine/loader.go` (109 lines)
- Load SQL script files (`.sun` extension)
- Batch execution of multiple statements
- Directory scanning for multiple files
- Comment support (`--` prefix)
- Progress reporting and error handling

**Commands:**
- `--load file.sun` - Load single file
- `--load-dir ./directory` - Load all .sun files

#### 3. File Loader Module
- `FileLoader` struct for managing file operations
- Methods: `LoadFile()`, `LoadDirectory()`
- Query execution with error recovery
- Per-command execution tracking

#### 4. Updated Entry Point
- **File:** `main.go` (refactored)
- Command-line flag parsing via `flag` package
- Support for `--server`, `--port`, `--load`, `--load-dir`
- Flexible startup modes
- All combination of flags work together

### Bug Fixes

#### Circular Import Issue (FIXED)
- **Problem:** `engine` ↔ `execution` circular dependency
- **Solution:** Created `types` package with shared `Database` type
- **Files Modified:**
  - `types/database.go` - New shared types
  - `engine/database.go` - Now re-exports from types
  - `execution/executor.go` - Imports from types instead of engine

#### SELECT * Parse Error (FIXED)
- **Problem:** Parser didn't advance token after detecting asterisk
- **Solution:** Added `p.nextToken()` after parsing `*` in SELECT
- **File:** `parser/parser.go` - `parseSelect()` method

### New Files Added

**Code:**
- `engine/server.go` - HTTP server implementation
- `engine/loader.go` - File loading system
- `types/database.go` - Shared database type

**Documentation:**
- `NEW_FEATURES.md` - Feature overview
- `COMMANDS.md` - Comprehensive command guide (405 lines)
- `SERVER.md` - Server API documentation (279 lines)
- `QUICKSTART.md` - Quick reference (158 lines)
- `REFERENCE.md` - Reference card (297 lines)
- `CHANGELOG.md` - This file

**Examples:**
- `examples/example1.sun` - Users table sample
- `examples/example2.sun` - E-commerce sample
- `examples/example3.sun` - School system sample

### Files Modified

1. **main.go**
   - Added flag parsing
   - Added file loading logic
   - Added server startup logic
   - Support for flexible modes

2. **execution/executor.go**
   - Changed import from `engine` to `types`

3. **engine/database.go**
   - Refactored to re-export `types.Database`
   - Maintains backward compatibility

### Backward Compatibility

✅ All existing REPL functionality preserved
✅ All existing SQL operations work unchanged
✅ Default behavior (REPL mode) unchanged
✅ Existing code using engine package still works

### New Usage Patterns

**Before (v1.0):**
```bash
./sunshinedb  # Only REPL mode
```

**After (v1.1):**
```bash
./sunshinedb                          # REPL (unchanged)
./sunshinedb --server                # NEW: Server mode
./sunshinedb --load data.sun         # NEW: Load files
./sunshinedb --load data.sun --server # NEW: Combined
./sunshinedb --load-dir ./data --server # NEW: Load directory + server
```

### API Examples

**REPL (unchanged):**
```sql
sunshine> CREATE TABLE users (id INT, name TEXT);
sunshine> INSERT INTO users VALUES (1, 'Alice');
sunshine> SELECT * FROM users;
```

**HTTP Server (NEW):**
```bash
curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "CREATE TABLE users (id INT, name TEXT)"}'
```

**File Loading (NEW):**
```bash
./sunshinedb --load users.sun --server
# Database loaded with users.sun content
```

### Performance Impact

- File loading: Minimal overhead (sequential execution)
- HTTP server: Standard Go net/http, efficient
- No performance regression on existing functionality
- Database operations unchanged

### Testing

All modes tested:
✅ REPL mode (existing functionality)
✅ Server mode (new HTTP server)
✅ File loading (new batch execution)
✅ Combined modes (load + server)
✅ Circular import resolved
✅ Parser SELECT * fixed

### Known Limitations

- WHERE clause filtering not yet implemented
- No database persistence to disk
- No transactions/rollbacks
- No authentication/authorization
- No query optimization

### Future Roadmap

Planned for v1.2+:
- Database persistence (JSON/SQL file storage)
- WHERE clause support
- Transaction support
- Query optimization
- Connection pooling
- Authentication layer
- Query logging/statistics

### Breaking Changes

None. This is a fully backward-compatible release.

### Dependencies

No new external dependencies. Uses only Go standard library:
- `net/http` - HTTP server
- `encoding/json` - JSON marshaling
- `os` - File I/O
- `flag` - Command-line parsing

### Installation & Build

```bash
# Build
go build -o sunshinedb

# Run
./sunshinedb --server
```

### Migration Guide (v1.0 → v1.1)

No migration needed. Code written for v1.0 works as-is in v1.1.

If you want to use new features:
1. Rebuild with `go build -o sunshinedb`
2. Use `--server` flag for HTTP API
3. Create `.sun` files for batch operations
4. Use `--load` to pre-populate data

### Credits

All features implemented with focus on:
- Code quality and clarity
- Backward compatibility
- Zero external dependencies
- Comprehensive documentation
- Real-world usability

---

## Version 1.0.0 - Initial Release

### Features
- SQL parser (CREATE TABLE, INSERT, SELECT)
- In-memory storage
- REPL interface
- Type safety
- Thread-safe operations

---

## Summary

**v1.1.0 adds:**
- HTTP server capability
- File loading system
- Multiple startup modes
- Fixed circular import
- Fixed SELECT * parsing
- Comprehensive documentation
- Example .sun files

**Total additions:**
- 3 new code files (301 lines)
- 6 new documentation files (2200+ lines)
- 3 example .sun files
- 0 breaking changes
- 0 new dependencies
