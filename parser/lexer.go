package parser

import (
	"strconv"
	"strings"
	"unicode"
)

// Token types
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenLParen
	TokenRParen
	TokenSymbol
	TokenNumber
	TokenString
)

type Token struct {
	Type  TokenType
	Value string
	Pos   int
}

// Lexer for S-expressions
type Lexer struct {
	input string
	pos   int
	start int
	line  int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: input, pos: 0, start: 0, line: 1}
}

func (l *Lexer) next() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	r := rune(l.input[l.pos])
	if r == '\n' {
		l.line++
	}
	l.pos++
	return r
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return rune(l.input[l.pos])
}

func (l *Lexer) readSymbol() string {
	l.start = l.pos - 1
	for {
		r := l.peek()
		if r == 0 || unicode.IsSpace(r) || r == '(' || r == ')' {
			break
		}
		l.next()
	}
	return l.input[l.start:l.pos]
}

func (l *Lexer) skipWhitespace() {
	for {
		r := l.peek()
		if r == 0 || !unicode.IsSpace(r) {
			break
		}
		l.next()
	}
}

func (l *Lexer) skipComment() {
	if l.peek() != ';' {
		return
	}

	for {
		r := l.peek()
		if r == 0 || r == '\n' || r == '\r' {
			break
		}
		l.next()
	}
}

func (l *Lexer) NextToken() Token {
	for {
		l.skipWhitespace()

		// Check for comment
		if l.peek() == ';' {
			l.skipComment()
			continue // Skip whitespace and check for more tokens
		}

		if l.pos >= len(l.input) {
			return Token{Type: TokenEOF, Pos: l.line}
		}

		break
	}

	r := l.next()
	l.start = l.pos - 1

	switch r {
	case '(':
		return Token{Type: TokenLParen, Value: "(", Pos: l.line}
	case ')':
		return Token{Type: TokenRParen, Value: ")", Pos: l.line}
	case '"':
		// Parse string literal
		var sb strings.Builder
		for {
			ch := l.next()
			if ch == 0 {
				return Token{Type: TokenSymbol, Value: "unterminated string", Pos: l.line} // or panic/error
			}
			if ch == '"' {
				// End of string
				break
			}
			if ch == '\\' {
				// Handle escape: peek next char
				next := l.peek()
				if next == '"' || next == '\\' {
					sb.WriteRune(l.next()) // consume the escaped char
				} else {
					// For now, just treat backslash as literal if not escaping special char
					sb.WriteRune(ch)
				}
			} else {
				sb.WriteRune(ch)
			}
		}
		return Token{Type: TokenString, Value: sb.String(), Pos: l.line}
	default:
		// It's a symbol or number
		symbol := l.readSymbol()

		// Try to parse as number first
		if isNumber(symbol) {
			return Token{Type: TokenNumber, Value: symbol, Pos: l.line}
		}
		return Token{Type: TokenSymbol, Value: symbol, Pos: l.line}
	}
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	// Check if it's an integer
	if _, err := strconv.Atoi(s); err == nil {
		return true
	}
	// Check if it's a float
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return true
	}
	return false
}
