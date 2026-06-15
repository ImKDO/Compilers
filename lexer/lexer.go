// Lab 1: Lexical Analysis — Lexer (Scanner)
// Transforms source text into a stream of tokens using Maximal Munch.
package lexer

import (
	"fmt"
	"strings"
)

type Lexer struct {
	input  []rune
	pos    int
	line   int
}

func New(input string) *Lexer {
	return &Lexer{input: []rune(input), pos: 0, line: 1}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) peekAt(offset int) rune {
	i := l.pos + offset
	if i >= len(l.input) {
		return 0
	}
	return l.input[i]
}

func (l *Lexer) advance() rune {
	ch := l.input[l.pos]
	l.pos++
	if ch == '\n' {
		l.line++
	}
	return ch
}

func (l *Lexer) skipWhitespaceAndComments() {
	for l.pos < len(l.input) {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			l.advance()
		} else if ch == '/' && l.peekAt(1) == '/' {
			// Line comment
			for l.pos < len(l.input) && l.peek() != '\n' {
				l.advance()
			}
		} else {
			break
		}
	}
}

func (l *Lexer) readNumber() Token {
	start := l.pos
	line := l.line
	isFloat := false

	for l.pos < len(l.input) && isDigit(l.peek()) {
		l.advance()
	}
	if l.pos < len(l.input) && l.peek() == '.' && isDigit(l.peekAt(1)) {
		isFloat = true
		l.advance() // consume '.'
		for l.pos < len(l.input) && isDigit(l.peek()) {
			l.advance()
		}
	}

	lit := string(l.input[start:l.pos])
	if isFloat {
		return Token{TOKEN_FLOAT, lit, line}
	}
	return Token{TOKEN_INT, lit, line}
}

func (l *Lexer) readString() (Token, error) {
	line := l.line
	l.advance() // consume opening quote
	var sb strings.Builder
	for l.pos < len(l.input) {
		ch := l.advance()
		if ch == '"' {
			return Token{TOKEN_STRING, sb.String(), line}, nil
		}
		if ch == '\\' {
			if l.pos >= len(l.input) {
				break
			}
			esc := l.advance()
			switch esc {
			case 'n':
				sb.WriteRune('\n')
			case 't':
				sb.WriteRune('\t')
			case '"':
				sb.WriteRune('"')
			case '\\':
				sb.WriteRune('\\')
			default:
				sb.WriteRune('\\')
				sb.WriteRune(esc)
			}
		} else {
			sb.WriteRune(ch)
		}
	}
	return Token{}, fmt.Errorf("line %d: unterminated string literal", line)
}

func (l *Lexer) readIdent() Token {
	start := l.pos
	line := l.line
	for l.pos < len(l.input) && isAlphaNum(l.peek()) {
		l.advance()
	}
	lit := string(l.input[start:l.pos])
	return Token{LookupIdent(lit), lit, line}
}

func (l *Lexer) nextToken() (Token, error) {
	l.skipWhitespaceAndComments()

	if l.pos >= len(l.input) {
		return Token{TOKEN_EOF, "", l.line}, nil
	}

	line := l.line
	ch := l.peek()

	if isDigit(ch) {
		return l.readNumber(), nil
	}
	if isAlpha(ch) {
		return l.readIdent(), nil
	}
	if ch == '"' {
		return l.readString()
	}

	l.advance()

	switch ch {
	case '+':
		return Token{TOKEN_PLUS, "+", line}, nil
	case '-':
		return Token{TOKEN_MINUS, "-", line}, nil
	case '*':
		return Token{TOKEN_STAR, "*", line}, nil
	case '/':
		return Token{TOKEN_SLASH, "/", line}, nil
	case '%':
		return Token{TOKEN_PERCENT, "%", line}, nil
	case '(':
		return Token{TOKEN_LPAREN, "(", line}, nil
	case ')':
		return Token{TOKEN_RPAREN, ")", line}, nil
	case '{':
		return Token{TOKEN_LBRACE, "{", line}, nil
	case '}':
		return Token{TOKEN_RBRACE, "}", line}, nil
	case '[':
		return Token{TOKEN_LBRACKET, "[", line}, nil
	case ']':
		return Token{TOKEN_RBRACKET, "]", line}, nil
	case ',':
		return Token{TOKEN_COMMA, ",", line}, nil
	case ';':
		return Token{TOKEN_SEMICOLON, ";", line}, nil
	case '=':
		if l.peek() == '=' {
			l.advance()
			return Token{TOKEN_EQ, "==", line}, nil
		}
		return Token{TOKEN_ASSIGN, "=", line}, nil
	case '!':
		if l.peek() == '=' {
			l.advance()
			return Token{TOKEN_NEQ, "!=", line}, nil
		}
		return Token{TOKEN_NOT, "!", line}, nil
	case '<':
		if l.peek() == '=' {
			l.advance()
			return Token{TOKEN_LTE, "<=", line}, nil
		}
		return Token{TOKEN_LT, "<", line}, nil
	case '>':
		if l.peek() == '=' {
			l.advance()
			return Token{TOKEN_GTE, ">=", line}, nil
		}
		return Token{TOKEN_GT, ">", line}, nil
	case '&':
		if l.peek() == '&' {
			l.advance()
			return Token{TOKEN_AND, "&&", line}, nil
		}
	case '|':
		if l.peek() == '|' {
			l.advance()
			return Token{TOKEN_OR, "||", line}, nil
		}
	}

	return Token{TOKEN_ILLEGAL, string(ch), line}, fmt.Errorf("line %d: illegal character %q", line, ch)
}

// Tokenize converts the entire source into a token slice.
func Tokenize(input string) ([]Token, error) {
	l := New(input)
	var tokens []Token
	for {
		tok, err := l.nextToken()
		if err != nil {
			return tokens, err
		}
		tokens = append(tokens, tok)
		if tok.Type == TOKEN_EOF {
			break
		}
	}
	return tokens, nil
}

func isDigit(ch rune) bool  { return ch >= '0' && ch <= '9' }
func isAlpha(ch rune) bool  { return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' }
func isAlphaNum(ch rune) bool { return isAlpha(ch) || isDigit(ch) }
