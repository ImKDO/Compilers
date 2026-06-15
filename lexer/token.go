// Lab 1: Lexical Analysis
// Defines token types and the Token structure.
package lexer

import "fmt"

type TokenType string

const (
	// Literals
	TOKEN_INT    TokenType = "INT"
	TOKEN_FLOAT  TokenType = "FLOAT"
	TOKEN_STRING TokenType = "STRING"
	TOKEN_IDENT  TokenType = "IDENT"

	// Keywords
	TOKEN_LET    TokenType = "let"
	TOKEN_FN     TokenType = "fn"
	TOKEN_RETURN TokenType = "return"
	TOKEN_IF     TokenType = "if"
	TOKEN_ELSE   TokenType = "else"
	TOKEN_WHILE  TokenType = "while"
	TOKEN_PRINT  TokenType = "print"
	TOKEN_TRUE   TokenType = "true"
	TOKEN_FALSE  TokenType = "false"
	TOKEN_NIL    TokenType = "nil"

	// Arithmetic
	TOKEN_PLUS     TokenType = "+"
	TOKEN_MINUS    TokenType = "-"
	TOKEN_STAR     TokenType = "*"
	TOKEN_SLASH    TokenType = "/"
	TOKEN_PERCENT  TokenType = "%"

	// Comparison
	TOKEN_EQ     TokenType = "=="
	TOKEN_NEQ    TokenType = "!="
	TOKEN_LT     TokenType = "<"
	TOKEN_LTE    TokenType = "<="
	TOKEN_GT     TokenType = ">"
	TOKEN_GTE    TokenType = ">="

	// Logical
	TOKEN_AND TokenType = "&&"
	TOKEN_OR  TokenType = "||"
	TOKEN_NOT TokenType = "!"

	// Assignment
	TOKEN_ASSIGN TokenType = "="

	// Delimiters
	TOKEN_LPAREN    TokenType = "("
	TOKEN_RPAREN    TokenType = ")"
	TOKEN_LBRACE    TokenType = "{"
	TOKEN_RBRACE    TokenType = "}"
	TOKEN_LBRACKET  TokenType = "["
	TOKEN_RBRACKET  TokenType = "]"
	TOKEN_COMMA     TokenType = ","
	TOKEN_SEMICOLON TokenType = ";"

	// Special
	TOKEN_EOF     TokenType = "EOF"
	TOKEN_ILLEGAL TokenType = "ILLEGAL"
)

var keywords = map[string]TokenType{
	"let":    TOKEN_LET,
	"fn":     TOKEN_FN,
	"return": TOKEN_RETURN,
	"if":     TOKEN_IF,
	"else":   TOKEN_ELSE,
	"while":  TOKEN_WHILE,
	"print":  TOKEN_PRINT,
	"true":   TOKEN_TRUE,
	"false":  TOKEN_FALSE,
	"nil":    TOKEN_NIL,
}

type Token struct {
	Type    TokenType
	Literal string
	Line    int
}

func (t Token) String() string {
	return fmt.Sprintf("Token{%s, %q, line:%d}", t.Type, t.Literal, t.Line)
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return TOKEN_IDENT
}
