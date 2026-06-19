# Building and Running SunshineDB

## Prerequisites

You need Go 1.21 or higher installed on your system.

**Install Go**: https://golang.org/doc/install

## Build Instructions

### On Linux/macOS

```bash
# Navigate to the project directory
cd /path/to/sunshinedb

# Build the binary
go build -o sunshinedb

# Run it
./sunshinedb
```

### On Windows

```bash
# Navigate to the project directory
cd \path\to\sunshinedb

# Build the binary
go build -o sunshinedb.exe

# Run it
sunshinedb.exe
```

## Alternative: Run Without Building

You can also run the database directly without building a binary:

```bash
go run main.go
```

## Verify the Build

After building, test it with this sequence:

```
sunshine> CREATE TABLE users (id INT, name TEXT);
sunshine> INSERT INTO users VALUES (1, 'Micky');
sunshine> INSERT INTO users VALUES (2, 'Alice');
sunshine> SELECT * FROM users;
sunshine> .exit
```

Expected output:
```
Table 'users' created successfully.
1 row inserted into 'users'.
1 row inserted into 'users'.
id | name
1 | Micky
2 | Alice

(2 rows)
Goodbye!
```

## Project Files

### Core Components
- **main.go** - Entry point that starts the REPL
- **parser/** - SQL parsing (lexer, parser, AST)
- **storage/** - Table and row storage system
- **execution/** - Query execution engine
- **engine/** - Database core and REPL shell
- **utils/** - Utilities (logging, printing)

### Documentation
- **README.md** - Project overview
- **USAGE.md** - SQL command examples
- **BUILD.md** - This file

## Troubleshooting

### "go: command not found"
- Install Go from https://golang.org/doc/install
- Ensure Go bin directory is in your PATH

### Build fails with module errors
```bash
# Clear module cache
go clean -modcache

# Rebuild
go build -o sunshinedb
```

### REPL doesn't respond
- Make sure you end SQL statements with a semicolon
- Type `.exit` to quit (case-sensitive)

## Next Steps

To extend SunshineDB, modify:
1. **parser/** - Add new SQL keywords
2. **execution/** - Add new statement types (e.g., DELETE, UPDATE)
3. **storage/** - Add indexing or persistence
4. **engine/** - Add configuration options

Good luck! 🌞
