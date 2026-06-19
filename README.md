# SunshineDB

A lightweight, Go-based relational database engine that handles SQL queries efficiently. Built from scratch with a complete parser, executor, and storage system.

## Features

- **SQL Support**: CREATE TABLE, INSERT, and SELECT operations
- **Type Safety**: INT and TEXT column types with validation
- **In-Memory Storage**: Fast query execution with in-memory tables
- **REPL Interface**: Interactive SQL shell for query execution
- **Thread-Safe**: Concurrent access with mutex locks

## Building

```bash
go build -o sunshinedb
```

## Running

```bash
./sunshinedb
```

## Usage Examples

### Create a Table

```sql
CREATE TABLE users (id INT, name TEXT);
```

### Insert Data

```sql
INSERT INTO users VALUES (1, 'Micky');
INSERT INTO users VALUES (2, 'Alice');
```

### Query Data

```sql
SELECT * FROM users;
```

Expected output:
```
id | name
1 | Micky
2 | Alice

(2 rows)
```

### Select Specific Columns

```sql
SELECT name FROM users;
```

## Project Structure

```
sunshinedb/
├── main.go              # Entry point
├── parser/              # SQL parsing (lexer, parser, AST)
├── storage/             # Table and row storage
├── execution/           # Statement execution
├── engine/              # Database core and REPL
└── utils/               # Logging and utilities
```

## Architecture

### Parser
- **Lexer**: Tokenizes SQL input
- **Parser**: Converts tokens to Abstract Syntax Tree (AST)
- **AST**: Structured representation of SQL statements

### Storage
- **Schema**: Column definitions and types
- **Row**: Data storage with type support
- **Table**: Collection of rows with schema
- **Serializer**: Binary row encoding/decoding

### Execution
- **Executor**: Routes statements to handlers
- **CreateTable Handler**: Creates tables with schema
- **Insert Handler**: Inserts rows with type validation
- **Select Handler**: Queries and displays results

### Engine
- **Database**: Table registry and management
- **REPL**: Interactive SQL shell
- **Config**: Database configuration

## License

MIT
