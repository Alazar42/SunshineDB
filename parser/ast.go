package parser

// Statement interface
type Statement interface {
	statementNode()
}

// CreateTableStmt
type CreateTableStmt struct {
	TableName string
	Columns   []ColumnDef
}

func (c *CreateTableStmt) statementNode() {}

type ColumnDef struct {
	Name string
	Type string
}

// InsertStmt
type InsertStmt struct {
	TableName string
	Values    []Value
}

func (i *InsertStmt) statementNode() {}

type Value interface {
	valueNode()
}

type IntValue struct {
	Value int64
}

func (i *IntValue) valueNode() {}

type StringValue struct {
	Value string
}

func (s *StringValue) valueNode() {}

// SelectStmt
type SelectStmt struct {
	Columns   []string
	TableName string
	Where     *WhereClause
}

func (s *SelectStmt) statementNode() {}

type WhereClause struct {
	Column   string
	Operator string
	Value    Value
}
