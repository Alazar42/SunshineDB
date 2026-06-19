package parser

type TokenType string

const (
	// Special
	EOF     TokenType = "EOF"
	ILLEGAL TokenType = "ILLEGAL"

	// Keywords
	SELECT TokenType = "SELECT"
	INSERT TokenType = "INSERT"
	CREATE TokenType = "CREATE"
	TABLE  TokenType = "TABLE"
	INTO   TokenType = "INTO"
	VALUES TokenType = "VALUES"
	FROM   TokenType = "FROM"
	WHERE  TokenType = "WHERE"
	INT    TokenType = "INT"
	TEXT   TokenType = "TEXT"

	// Identifiers and literals
	IDENT   TokenType = "IDENT"
	INT_VAL TokenType = "INT_VAL"
	STR_VAL TokenType = "STR_VAL"

	// Symbols
	ASTERISK    TokenType = "*"
	COMMA       TokenType = ","
	LPAREN      TokenType = "("
	RPAREN      TokenType = ")"
	SEMICOLON   TokenType = ";"
	EQUALS      TokenType = "="
)

type Token struct {
	Type    TokenType
	Literal string
}
