package parser

import (
	"fmt"
	"strconv"
	"strings"
)

type Parser struct {
	lexer     *Lexer
	curToken  Token
	peekToken Token
}

func NewParser(lexer *Lexer) *Parser {
	p := &Parser{lexer: lexer}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

func (p *Parser) Parse() (Statement, error) {
	switch strings.ToUpper(p.curToken.Literal) {
	case "CREATE":
		return p.parseCreateTable()
	case "INSERT":
		return p.parseInsert()
	case "SELECT":
		return p.parseSelect()
	default:
		return nil, fmt.Errorf("unknown statement: %s", p.curToken.Literal)
	}
}

func (p *Parser) parseCreateTable() (*CreateTableStmt, error) {
	stmt := &CreateTableStmt{}

	// Expect TABLE
	if p.peekToken.Type != TABLE {
		return nil, fmt.Errorf("expected TABLE, got %v", p.peekToken.Type)
	}
	p.nextToken()

	// Get table name
	if p.peekToken.Type != IDENT {
		return nil, fmt.Errorf("expected table name, got %v", p.peekToken.Type)
	}
	p.nextToken()
	stmt.TableName = p.curToken.Literal

	// Expect (
	if p.peekToken.Type != LPAREN {
		return nil, fmt.Errorf("expected (, got %v", p.peekToken.Type)
	}
	p.nextToken()

	// Parse columns
	for {
		p.nextToken()
		colName := p.curToken.Literal
		p.nextToken()
		colType := strings.ToUpper(p.curToken.Literal)

		stmt.Columns = append(stmt.Columns, ColumnDef{Name: colName, Type: colType})

		p.nextToken()
		if p.curToken.Type == RPAREN {
			break
		}
		if p.curToken.Type != COMMA {
			return nil, fmt.Errorf("expected , or ), got %v", p.curToken.Type)
		}
	}

	return stmt, nil
}

func (p *Parser) parseInsert() (*InsertStmt, error) {
	stmt := &InsertStmt{}

	// Expect INTO
	if p.peekToken.Type != INTO {
		return nil, fmt.Errorf("expected INTO, got %v", p.peekToken.Type)
	}
	p.nextToken()

	// Get table name
	if p.peekToken.Type != IDENT {
		return nil, fmt.Errorf("expected table name, got %v", p.peekToken.Type)
	}
	p.nextToken()
	stmt.TableName = p.curToken.Literal

	// Expect VALUES
	if p.peekToken.Type != VALUES {
		return nil, fmt.Errorf("expected VALUES, got %v", p.peekToken.Type)
	}
	p.nextToken()

	// Expect (
	if p.peekToken.Type != LPAREN {
		return nil, fmt.Errorf("expected (, got %v", p.peekToken.Type)
	}
	p.nextToken()

	// Parse values
	for {
		p.nextToken()
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		stmt.Values = append(stmt.Values, val)

		p.nextToken()
		if p.curToken.Type == RPAREN {
			break
		}
		if p.curToken.Type != COMMA {
			return nil, fmt.Errorf("expected , or ), got %v", p.curToken.Type)
		}
	}

	return stmt, nil
}

func (p *Parser) parseValue() (Value, error) {
	switch p.curToken.Type {
	case INT_VAL:
		num, err := strconv.ParseInt(p.curToken.Literal, 10, 64)
		if err != nil {
			return nil, err
		}
		return &IntValue{Value: num}, nil
	case STR_VAL:
		return &StringValue{Value: p.curToken.Literal}, nil
	default:
		return nil, fmt.Errorf("unexpected value type: %v", p.curToken.Type)
	}
}

func (p *Parser) parseSelect() (*SelectStmt, error) {
	stmt := &SelectStmt{}

	// Parse columns
	p.nextToken()
	if p.curToken.Type == ASTERISK {
		stmt.Columns = []string{"*"}
		p.nextToken()
	} else {
		for {
			if p.curToken.Type != IDENT {
				return nil, fmt.Errorf("expected column name, got %v", p.curToken.Type)
			}
			stmt.Columns = append(stmt.Columns, p.curToken.Literal)
			p.nextToken()
			if p.curToken.Type != COMMA {
				break
			}
			p.nextToken()
		}
	}

	// Expect FROM
	if p.curToken.Type != FROM {
		return nil, fmt.Errorf("expected FROM, got %v", p.curToken.Type)
	}

	// Get table name
	if p.peekToken.Type != IDENT {
		return nil, fmt.Errorf("expected table name, got %v", p.peekToken.Type)
	}
	p.nextToken()
	stmt.TableName = p.curToken.Literal

	return stmt, nil
}
