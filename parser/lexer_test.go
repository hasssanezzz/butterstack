package parser

import (
	"reflect"
	"testing"
)

func TestLexerTableDriven(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "Empty input",
			input: "",
			expected: []Token{
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Simple parentheses",
			input: "()",
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Simple symbol",
			input: "hello",
			expected: []Token{
				{Type: TokenSymbol, Value: "hello", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Integer number",
			input: "42",
			expected: []Token{
				{Type: TokenNumber, Value: "42", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Float number",
			input: "3.14",
			expected: []Token{
				{Type: TokenNumber, Value: "3.14", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Negative number",
			input: "-5",
			expected: []Token{
				{Type: TokenNumber, Value: "-5", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "String literal",
			input: `"hello world"`,
			expected: []Token{
				{Type: TokenString, Value: "hello world", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "String with escaped quotes",
			input: `"say \"hello\""`,
			expected: []Token{
				{Type: TokenString, Value: `say "hello"`, Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "String with escaped backslash",
			input: `"path\\to\\file"`,
			expected: []Token{
				{Type: TokenString, Value: `path\to\file`, Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Simple list",
			input: "(+ 1 2)",
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "+", Pos: 1},
				{Type: TokenNumber, Value: "1", Pos: 1},
				{Type: TokenNumber, Value: "2", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Nested lists",
			input: "(if (> x 0) x (- x))",
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "if", Pos: 1},
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: ">", Pos: 1},
				{Type: TokenSymbol, Value: "x", Pos: 1},
				{Type: TokenNumber, Value: "0", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenSymbol, Value: "x", Pos: 1},
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "-", Pos: 1},
				{Type: TokenSymbol, Value: "x", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Function definition",
			input: `(func add (a b) (+ a b))`,
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "func", Pos: 1},
				{Type: TokenSymbol, Value: "add", Pos: 1},
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "a", Pos: 1},
				{Type: TokenSymbol, Value: "b", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "+", Pos: 1},
				{Type: TokenSymbol, Value: "a", Pos: 1},
				{Type: TokenSymbol, Value: "b", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Whitespace handling",
			input: "  (  +   1    2  )  ",
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "+", Pos: 1},
				{Type: TokenNumber, Value: "1", Pos: 1},
				{Type: TokenNumber, Value: "2", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Single line comment",
			input: "; This is a comment\n(+ 1 2)",
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 2},
				{Type: TokenSymbol, Value: "+", Pos: 2},
				{Type: TokenNumber, Value: "1", Pos: 2},
				{Type: TokenNumber, Value: "2", Pos: 2},
				{Type: TokenRParen, Value: ")", Pos: 2},
				{Type: TokenEOF, Value: "", Pos: 2},
			},
		},
		{
			name:  "Inline comment",
			input: "(+ 1 2) ; This is an inline comment",
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "+", Pos: 1},
				{Type: TokenNumber, Value: "1", Pos: 1},
				{Type: TokenNumber, Value: "2", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Multiple comments",
			input: "; First comment\n; Second comment\n(print \"hello\")",
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 3},
				{Type: TokenSymbol, Value: "print", Pos: 3},
				{Type: TokenString, Value: "hello", Pos: 3},
				{Type: TokenRParen, Value: ")", Pos: 3},
				{Type: TokenEOF, Value: "", Pos: 3},
			},
		},
		{
			name:  "Mixed tokens",
			input: `(define pi 3.14159) (print "Pi is " pi)`,
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "define", Pos: 1},
				{Type: TokenSymbol, Value: "pi", Pos: 1},
				{Type: TokenNumber, Value: "3.14159", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "print", Pos: 1},
				{Type: TokenString, Value: "Pi is ", Pos: 1},
				{Type: TokenSymbol, Value: "pi", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Special symbols",
			input: "(= != < <= > >= + - * / %)",
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "=", Pos: 1},
				{Type: TokenSymbol, Value: "!=", Pos: 1},
				{Type: TokenSymbol, Value: "<", Pos: 1},
				{Type: TokenSymbol, Value: "<=", Pos: 1},
				{Type: TokenSymbol, Value: ">", Pos: 1},
				{Type: TokenSymbol, Value: ">=", Pos: 1},
				{Type: TokenSymbol, Value: "+", Pos: 1},
				{Type: TokenSymbol, Value: "-", Pos: 1},
				{Type: TokenSymbol, Value: "*", Pos: 1},
				{Type: TokenSymbol, Value: "/", Pos: 1},
				{Type: TokenSymbol, Value: "%", Pos: 1},
				{Type: TokenRParen, Value: ")", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Zero integer",
			input: "0",
			expected: []Token{
				{Type: TokenNumber, Value: "0", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Zero float",
			input: "0.0",
			expected: []Token{
				{Type: TokenNumber, Value: "0.0", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Empty string",
			input: `""`,
			expected: []Token{
				{Type: TokenString, Value: "", Pos: 1},
				{Type: TokenEOF, Value: "", Pos: 1},
			},
		},
		{
			name:  "Multiline input",
			input: "(\n  +\n  1\n  2\n)",
			expected: []Token{
				{Type: TokenLParen, Value: "(", Pos: 1},
				{Type: TokenSymbol, Value: "+", Pos: 2},
				{Type: TokenNumber, Value: "1", Pos: 3},
				{Type: TokenNumber, Value: "2", Pos: 4},
				{Type: TokenRParen, Value: ")", Pos: 5},
				{Type: TokenEOF, Value: "", Pos: 5},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			lexer := NewLexer(tc.input)
			var tokens []Token

			for {
				token := lexer.NextToken()
				tokens = append(tokens, token)
				if token.Type == TokenEOF {
					break
				}
			}

			if !reflect.DeepEqual(tokens, tc.expected) {
				t.Fatalf("Token mismatch:\nExpected: %+v\nActual:   %+v", tc.expected, tokens)
			}
		})
	}
}

func TestLexerErrorCases(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{
			name:  "Unterminated string",
			input: `"hello world`,
		},
		{
			name:  "Unterminated string with escape",
			input: `"hello \"world`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			lexer := NewLexer(tc.input)
			var hasError bool

			for {
				token := lexer.NextToken()
				// Check if we get an error token (in this case, the lexer returns a symbol with error message)
				if token.Type == TokenSymbol && token.Value == "unterminated string" {
					hasError = true
					break
				}
				if token.Type == TokenEOF {
					break
				}
			}

			if !hasError {
				t.Fatalf("Expected error for input: %q", tc.input)
			}
		})
	}
}
