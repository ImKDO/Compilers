// Lab 2: Recursive-descent parser.
// Converts a token stream into an AST, handling operator precedence via Pratt parsing.
package parser

import (
	"compilers/ast"
	"compilers/lexer"
	"fmt"
	"strconv"
)

// Precedence levels
const (
	_ int = iota
	PREC_LOWEST
	PREC_OR      // ||
	PREC_AND     // &&
	PREC_EQUAL   // == !=
	PREC_COMPARE // < <= > >=
	PREC_SUM     // + -
	PREC_PRODUCT // * / %
	PREC_UNARY   // ! -
	PREC_CALL    // fn()
	PREC_INDEX   // a[i]
)

var precedences = map[lexer.TokenType]int{
	lexer.TOKEN_OR:      PREC_OR,
	lexer.TOKEN_AND:     PREC_AND,
	lexer.TOKEN_EQ:      PREC_EQUAL,
	lexer.TOKEN_NEQ:     PREC_EQUAL,
	lexer.TOKEN_LT:      PREC_COMPARE,
	lexer.TOKEN_LTE:     PREC_COMPARE,
	lexer.TOKEN_GT:      PREC_COMPARE,
	lexer.TOKEN_GTE:     PREC_COMPARE,
	lexer.TOKEN_PLUS:    PREC_SUM,
	lexer.TOKEN_MINUS:   PREC_SUM,
	lexer.TOKEN_STAR:    PREC_PRODUCT,
	lexer.TOKEN_SLASH:   PREC_PRODUCT,
	lexer.TOKEN_PERCENT: PREC_PRODUCT,
	lexer.TOKEN_LPAREN:  PREC_CALL,
	lexer.TOKEN_LBRACKET: PREC_INDEX,
}

type Parser struct {
	tokens []lexer.Token
	pos    int
	errors []string
}

func New(tokens []lexer.Token) *Parser {
	return &Parser{tokens: tokens}
}

func (p *Parser) Errors() []string { return p.errors }

func (p *Parser) peek() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Type: lexer.TOKEN_EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) peekNext() lexer.Token {
	if p.pos+1 >= len(p.tokens) {
		return lexer.Token{Type: lexer.TOKEN_EOF}
	}
	return p.tokens[p.pos+1]
}

func (p *Parser) advance() lexer.Token {
	tok := p.tokens[p.pos]
	p.pos++
	return tok
}

func (p *Parser) expect(t lexer.TokenType) (lexer.Token, error) {
	if p.peek().Type != t {
		err := fmt.Errorf("line %d: expected %s, got %s (%q)", p.peek().Line, t, p.peek().Type, p.peek().Literal)
		p.errors = append(p.errors, err.Error())
		return lexer.Token{}, err
	}
	return p.advance(), nil
}

func (p *Parser) peekPrec() int {
	if pr, ok := precedences[p.peek().Type]; ok {
		return pr
	}
	return PREC_LOWEST
}

// Parse is the entry point.
func Parse(tokens []lexer.Token) (*ast.Program, []string) {
	p := New(tokens)
	prog := &ast.Program{}
	for p.peek().Type != lexer.TOKEN_EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			prog.Statements = append(prog.Statements, stmt)
		}
	}
	return prog, p.errors
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.peek().Type {
	case lexer.TOKEN_LET:
		return p.parseLetStatement()
	case lexer.TOKEN_RETURN:
		return p.parseReturnStatement()
	case lexer.TOKEN_PRINT:
		return p.parsePrintStatement()
	case lexer.TOKEN_IF:
		return p.parseIfStatement()
	case lexer.TOKEN_WHILE:
		return p.parseWhileStatement()
	case lexer.TOKEN_FN:
		return p.parseFunctionStatement()
	case lexer.TOKEN_IDENT:
		// Look-ahead to decide: assignment or expression
		if p.peekNext().Type == lexer.TOKEN_ASSIGN {
			return p.parseAssignStatement()
		}
		return p.parseExpressionStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseLetStatement() *ast.LetStatement {
	line := p.peek().Line
	p.advance() // consume 'let'
	nameTok, err := p.expect(lexer.TOKEN_IDENT)
	if err != nil {
		p.synchronize()
		return nil
	}
	if _, err := p.expect(lexer.TOKEN_ASSIGN); err != nil {
		p.synchronize()
		return nil
	}
	val := p.parseExpression(PREC_LOWEST)
	p.consumeSemicolon()
	return &ast.LetStatement{Line: line, Name: nameTok.Literal, Value: val}
}

func (p *Parser) parseAssignStatement() ast.Statement {
	line := p.peek().Line
	nameTok := p.advance() // consume ident
	p.advance()            // consume '='
	val := p.parseExpression(PREC_LOWEST)
	p.consumeSemicolon()
	return &ast.AssignStatement{Line: line, Name: nameTok.Literal, Value: val}
}

func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	line := p.peek().Line
	p.advance() // consume 'return'
	var val ast.Expression
	if p.peek().Type != lexer.TOKEN_SEMICOLON && p.peek().Type != lexer.TOKEN_RBRACE {
		val = p.parseExpression(PREC_LOWEST)
	}
	p.consumeSemicolon()
	return &ast.ReturnStatement{Line: line, Value: val}
}

func (p *Parser) parsePrintStatement() *ast.PrintStatement {
	line := p.peek().Line
	p.advance() // consume 'print'
	p.expect(lexer.TOKEN_LPAREN)
	val := p.parseExpression(PREC_LOWEST)
	p.expect(lexer.TOKEN_RPAREN)
	p.consumeSemicolon()
	return &ast.PrintStatement{Line: line, Value: val}
}

func (p *Parser) parseIfStatement() *ast.IfStatement {
	line := p.peek().Line
	p.advance() // consume 'if'
	p.expect(lexer.TOKEN_LPAREN)
	cond := p.parseExpression(PREC_LOWEST)
	p.expect(lexer.TOKEN_RPAREN)
	consequence := p.parseBlock()
	var alternative *ast.BlockStatement
	if p.peek().Type == lexer.TOKEN_ELSE {
		p.advance()
		alternative = p.parseBlock()
	}
	return &ast.IfStatement{Line: line, Condition: cond, Consequence: consequence, Alternative: alternative}
}

func (p *Parser) parseWhileStatement() *ast.WhileStatement {
	line := p.peek().Line
	p.advance() // consume 'while'
	p.expect(lexer.TOKEN_LPAREN)
	cond := p.parseExpression(PREC_LOWEST)
	p.expect(lexer.TOKEN_RPAREN)
	body := p.parseBlock()
	return &ast.WhileStatement{Line: line, Condition: cond, Body: body}
}

func (p *Parser) parseFunctionStatement() *ast.FunctionStatement {
	line := p.peek().Line
	p.advance() // consume 'fn'
	nameTok, err := p.expect(lexer.TOKEN_IDENT)
	if err != nil {
		p.synchronize()
		return nil
	}
	p.expect(lexer.TOKEN_LPAREN)
	params := p.parseParams()
	p.expect(lexer.TOKEN_RPAREN)
	body := p.parseBlock()
	return &ast.FunctionStatement{Line: line, Name: nameTok.Literal, Params: params, Body: body}
}

func (p *Parser) parseParams() []string {
	var params []string
	for p.peek().Type != lexer.TOKEN_RPAREN && p.peek().Type != lexer.TOKEN_EOF {
		tok, err := p.expect(lexer.TOKEN_IDENT)
		if err != nil {
			break
		}
		params = append(params, tok.Literal)
		if p.peek().Type == lexer.TOKEN_COMMA {
			p.advance()
		}
	}
	return params
}

func (p *Parser) parseBlock() *ast.BlockStatement {
	line := p.peek().Line
	p.expect(lexer.TOKEN_LBRACE)
	var stmts []ast.Statement
	for p.peek().Type != lexer.TOKEN_RBRACE && p.peek().Type != lexer.TOKEN_EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			stmts = append(stmts, stmt)
		}
	}
	p.expect(lexer.TOKEN_RBRACE)
	return &ast.BlockStatement{Line: line, Statements: stmts}
}

func (p *Parser) parseExpressionStatement() ast.Statement {
	line := p.peek().Line
	expr := p.parseExpression(PREC_LOWEST)
	// Check for index assignment: expr[idx] = val  (Lab 7)
	if idx, ok := expr.(*ast.IndexExpression); ok && p.peek().Type == lexer.TOKEN_ASSIGN {
		p.advance() // consume '='
		val := p.parseExpression(PREC_LOWEST)
		p.consumeSemicolon()
		return &ast.IndexAssignStatement{Line: line, Object: idx.Object, Index: idx.Index, Value: val}
	}
	p.consumeSemicolon()
	return &ast.ExpressionStatement{Line: line, Expression: expr}
}

// parseExpression uses Pratt parsing for correct precedence.
func (p *Parser) parseExpression(prec int) ast.Expression {
	left := p.parsePrefix()
	for left != nil && prec < p.peekPrec() {
		left = p.parseInfix(left)
	}
	return left
}

func (p *Parser) parsePrefix() ast.Expression {
	tok := p.peek()
	switch tok.Type {
	case lexer.TOKEN_INT:
		p.advance()
		val, _ := strconv.ParseInt(tok.Literal, 10, 64)
		return &ast.IntLiteral{Line: tok.Line, Value: val}
	case lexer.TOKEN_FLOAT:
		p.advance()
		val, _ := strconv.ParseFloat(tok.Literal, 64)
		return &ast.FloatLiteral{Line: tok.Line, Value: val}
	case lexer.TOKEN_STRING:
		p.advance()
		return &ast.StringLiteral{Line: tok.Line, Value: tok.Literal}
	case lexer.TOKEN_TRUE:
		p.advance()
		return &ast.BoolLiteral{Line: tok.Line, Value: true}
	case lexer.TOKEN_FALSE:
		p.advance()
		return &ast.BoolLiteral{Line: tok.Line, Value: false}
	case lexer.TOKEN_NIL:
		p.advance()
		return &ast.NilLiteral{Line: tok.Line}
	case lexer.TOKEN_IDENT:
		p.advance()
		return &ast.Identifier{Line: tok.Line, Name: tok.Literal}
	case lexer.TOKEN_LPAREN:
		p.advance()
		expr := p.parseExpression(PREC_LOWEST)
		p.expect(lexer.TOKEN_RPAREN)
		return expr
	case lexer.TOKEN_MINUS:
		p.advance()
		operand := p.parseExpression(PREC_UNARY)
		return &ast.UnaryExpression{Line: tok.Line, Operator: "-", Operand: operand}
	case lexer.TOKEN_NOT:
		p.advance()
		operand := p.parseExpression(PREC_UNARY)
		return &ast.UnaryExpression{Line: tok.Line, Operator: "!", Operand: operand}
	case lexer.TOKEN_LBRACKET:
		return p.parseArrayExpression()
	default:
		p.errors = append(p.errors, fmt.Sprintf("line %d: unexpected token %s (%q) in expression", tok.Line, tok.Type, tok.Literal))
		p.advance()
		return nil
	}
}

func (p *Parser) parseInfix(left ast.Expression) ast.Expression {
	tok := p.peek()
	switch tok.Type {
	case lexer.TOKEN_LPAREN:
		return p.parseCallExpression(left)
	case lexer.TOKEN_LBRACKET:
		return p.parseIndexExpression(left)
	default:
		p.advance()
		right := p.parseExpression(precedences[tok.Type])
		return &ast.BinaryExpression{Line: tok.Line, Operator: tok.Literal, Left: left, Right: right}
	}
}

func (p *Parser) parseCallExpression(callee ast.Expression) *ast.CallExpression {
	line := p.peek().Line
	p.advance() // consume '('
	var args []ast.Expression
	for p.peek().Type != lexer.TOKEN_RPAREN && p.peek().Type != lexer.TOKEN_EOF {
		args = append(args, p.parseExpression(PREC_LOWEST))
		if p.peek().Type == lexer.TOKEN_COMMA {
			p.advance()
		}
	}
	p.expect(lexer.TOKEN_RPAREN)
	return &ast.CallExpression{Line: line, Callee: callee, Args: args}
}

func (p *Parser) parseIndexExpression(object ast.Expression) *ast.IndexExpression {
	line := p.peek().Line
	p.advance() // consume '['
	index := p.parseExpression(PREC_LOWEST)
	p.expect(lexer.TOKEN_RBRACKET)
	return &ast.IndexExpression{Line: line, Object: object, Index: index}
}

func (p *Parser) parseArrayExpression() *ast.ArrayExpression {
	line := p.peek().Line
	p.advance() // consume '['
	var elems []ast.Expression
	for p.peek().Type != lexer.TOKEN_RBRACKET && p.peek().Type != lexer.TOKEN_EOF {
		elems = append(elems, p.parseExpression(PREC_LOWEST))
		if p.peek().Type == lexer.TOKEN_COMMA {
			p.advance()
		}
	}
	p.expect(lexer.TOKEN_RBRACKET)
	return &ast.ArrayExpression{Line: line, Elements: elems}
}

func (p *Parser) consumeSemicolon() {
	if p.peek().Type == lexer.TOKEN_SEMICOLON {
		p.advance()
	}
}

// synchronize skips tokens until a statement boundary to recover from errors.
func (p *Parser) synchronize() {
	for p.peek().Type != lexer.TOKEN_EOF {
		if p.peek().Type == lexer.TOKEN_SEMICOLON {
			p.advance()
			return
		}
		switch p.peek().Type {
		case lexer.TOKEN_FN, lexer.TOKEN_LET, lexer.TOKEN_IF, lexer.TOKEN_WHILE, lexer.TOKEN_RETURN:
			return
		}
		p.advance()
	}
}
