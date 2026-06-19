# SunshineDB Usage Guide

## Quick Start

### Build the Database

```bash
go build -o sunshinedb
```

### Run the Database

```bash
./sunshinedb
```

You'll see the welcome banner:
```
╔═══════════════════════════════════════╗
║    Welcome to SunshineDB v1.0        ║
║    A Go-based Relational Database    ║
╚═══════════════════════════════════════╝

Type SQL commands (e.g., CREATE TABLE, INSERT, SELECT)
Type '.exit' to quit

sunshine>
```

## Example SQL Commands

### 1. Create a Users Table

```sql
CREATE TABLE users (id INT, name TEXT);
```

Response:
```
Table 'users' created successfully.
```

### 2. Insert Data

```sql
INSERT INTO users VALUES (1, 'Micky');
```

Response:
```
1 row inserted into 'users'.
```

Add more data:
```sql
INSERT INTO users VALUES (2, 'Alice');
INSERT INTO users VALUES (3, 'Bob');
```

### 3. Query All Data

```sql
SELECT * FROM users;
```

Response:
```
id | name
1 | Micky
2 | Alice
3 | Bob

(3 rows)
```

### 4. Select Specific Columns

```sql
SELECT name FROM users;
```

Response:
```
name
Micky
Alice
Bob

(3 rows)
```

### 5. Exit the Database

```sql
.exit
```

Response:
```
Goodbye!
```

## Supported Data Types

- **INT**: Integer values (64-bit signed)
- **TEXT**: String values (UTF-8)

## Supported SQL Statements

### CREATE TABLE
```sql
CREATE TABLE table_name (column1 TYPE, column2 TYPE, ...);
```

### INSERT
```sql
INSERT INTO table_name VALUES (value1, value2, ...);
```

### SELECT
```sql
SELECT * FROM table_name;
SELECT col1, col2 FROM table_name;
```

## Tips

- All SQL commands must end with a semicolon
- Table and column names are case-sensitive
- String values must be enclosed in single quotes: `'value'`
- Integer values must be numeric: `123`

## Limitations

- No WHERE clauses yet (coming soon)
- No JOIN operations
- No indexes for optimization
- All data is in-memory (lost on exit)

## Contributing

Feel free to extend SunshineDB with new features:
- WHERE clause filtering
- JOIN operations
- Persistent storage
- Transactions
- Indexing
