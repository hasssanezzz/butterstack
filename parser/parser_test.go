package parser

import (
	"reflect"
	"testing"
)

func TestParserTableDriven(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected Node
	}{
		{
			name:  "Simple symbol",
			input: "hello",
			expected: SymbolAtom{
				Value: "hello",
				Pos:   1,
			},
		},
		{
			name:  "Integer zero",
			input: "0",
			expected: IntAtom{
				Value: 0,
				Pos:   1,
			},
		},
		{
			name:  "Positive integer",
			input: "42",
			expected: IntAtom{
				Value: 42,
				Pos:   1,
			},
		},
		{
			name:  "Negative integer",
			input: "-5",
			expected: IntAtom{
				Value: -5,
				Pos:   1,
			},
		},
		{
			name:  "Float number",
			input: "3.14",
			expected: FloatAtom{
				Value: 3.14,
				Pos:   1,
			},
		},
		{
			name:  "Negative float",
			input: "-2.5",
			expected: FloatAtom{
				Value: -2.5,
				Pos:   1,
			},
		},
		{
			name:  "String literal",
			input: `"hello world"`,
			expected: StringAtom{
				Value: "hello world",
				Pos:   1,
			},
		},
		{
			name:  "Empty string",
			input: `""`,
			expected: StringAtom{
				Value: "",
				Pos:   1,
			},
		},
		{
			name:  "String with escaped quotes",
			input: `"say \"hello\""`,
			expected: StringAtom{
				Value: `say "hello"`,
				Pos:   1,
			},
		},
		{
			name:  "Empty list",
			input: "()",
			expected: List{
				Elements: nil,
				Pos:      0,
			},
		},
		{
			name:  "Simple list with symbol",
			input: "(print)",
			expected: List{
				Elements: []Node{
					SymbolAtom{Value: "print", Pos: 1},
				},
				Pos: 0,
			},
		},
		{
			name:  "List with multiple atoms",
			input: "(+ 1 2)",
			expected: List{
				Elements: []Node{
					SymbolAtom{Value: "+", Pos: 1},
					IntAtom{Value: 1, Pos: 1},
					IntAtom{Value: 2, Pos: 1},
				},
				Pos: 0,
			},
		},
		{
			name:  "List with mixed types",
			input: `(print "Hello" 42 3.14)`,
			expected: List{
				Elements: []Node{
					SymbolAtom{Value: "print", Pos: 1},
					StringAtom{Value: "Hello", Pos: 1},
					IntAtom{Value: 42, Pos: 1},
					FloatAtom{Value: 3.14, Pos: 1},
				},
				Pos: 0,
			},
		},
		{
			name:  "Nested lists",
			input: "(+ (* 2 3) 4)",
			expected: List{
				Elements: []Node{
					SymbolAtom{Value: "+", Pos: 1},
					List{
						Elements: []Node{
							SymbolAtom{Value: "*", Pos: 1},
							IntAtom{Value: 2, Pos: 1},
							IntAtom{Value: 3, Pos: 1},
						},
						Pos: 0,
					},
					IntAtom{Value: 4, Pos: 1},
				},
				Pos: 0,
			},
		},
		{
			name:  "Function definition",
			input: "(func add (a b) (+ a b))",
			expected: List{
				Elements: []Node{
					SymbolAtom{Value: "func", Pos: 1},
					SymbolAtom{Value: "add", Pos: 1},
					List{
						Elements: []Node{
							SymbolAtom{Value: "a", Pos: 1},
							SymbolAtom{Value: "b", Pos: 1},
						},
						Pos: 0,
					},
					List{
						Elements: []Node{
							SymbolAtom{Value: "+", Pos: 1},
							SymbolAtom{Value: "a", Pos: 1},
							SymbolAtom{Value: "b", Pos: 1},
						},
						Pos: 0,
					},
				},
				Pos: 0,
			},
		},
		{
			name:  "Conditional expression",
			input: "(if (> x 0) x (- x))",
			expected: List{
				Elements: []Node{
					SymbolAtom{Value: "if", Pos: 1},
					List{
						Elements: []Node{
							SymbolAtom{Value: ">", Pos: 1},
							SymbolAtom{Value: "x", Pos: 1},
							IntAtom{Value: 0, Pos: 1},
						},
						Pos: 0,
					},
					SymbolAtom{Value: "x", Pos: 1},
					List{
						Elements: []Node{
							SymbolAtom{Value: "-", Pos: 1},
							SymbolAtom{Value: "x", Pos: 1},
						},
						Pos: 0,
					},
				},
				Pos: 0,
			},
		},
		{
			name:  "Variable definition",
			input: "(define pi 3.14159)",
			expected: List{
				Elements: []Node{
					SymbolAtom{Value: "define", Pos: 1},
					SymbolAtom{Value: "pi", Pos: 1},
					FloatAtom{Value: 3.14159, Pos: 1},
				},
				Pos: 0,
			},
		},
		{
			name:  "Deeply nested lists",
			input: "(((())))",
			expected: List{
				Elements: []Node{
					List{
						Elements: []Node{
							List{
								Elements: []Node{
									List{
										Elements: nil,
										Pos:      0,
									},
								},
								Pos: 0,
							},
						},
						Pos: 0,
					},
				},
				Pos: 0,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ParseSExpression(tc.input)
			if err != nil {
				t.Fatalf("Failed to parse input: %v", err)
			}

			if !reflect.DeepEqual(result, tc.expected) {
				t.Fatalf("Parse result mismatch:\nExpected: %+v\nActual:   %+v", tc.expected, result)
			}
		})
	}
}

func TestParserMultipleExpressionsTableDriven(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []Node
	}{
		{
			name:     "Empty input",
			input:    "",
			expected: []Node{},
		},
		{
			name:  "Single expression",
			input: "(print \"hello\")",
			expected: []Node{
				List{
					Elements: []Node{
						SymbolAtom{Value: "print", Pos: 1},
						StringAtom{Value: "hello", Pos: 1},
					},
					Pos: 0,
				},
			},
		},
		{
			name:  "Multiple expressions",
			input: "(define x 42) (print x)",
			expected: []Node{
				List{
					Elements: []Node{
						SymbolAtom{Value: "define", Pos: 1},
						SymbolAtom{Value: "x", Pos: 1},
						IntAtom{Value: 42, Pos: 1},
					},
					Pos: 0,
				},
				List{
					Elements: []Node{
						SymbolAtom{Value: "print", Pos: 1},
						SymbolAtom{Value: "x", Pos: 1},
					},
					Pos: 0,
				},
			},
		},
		{
			name:  "Function definition and call",
			input: "(func add (a b) (+ a b)) (print (add 1 2))",
			expected: []Node{
				List{
					Elements: []Node{
						SymbolAtom{Value: "func", Pos: 1},
						SymbolAtom{Value: "add", Pos: 1},
						List{
							Elements: []Node{
								SymbolAtom{Value: "a", Pos: 1},
								SymbolAtom{Value: "b", Pos: 1},
							},
							Pos: 0,
						},
						List{
							Elements: []Node{
								SymbolAtom{Value: "+", Pos: 1},
								SymbolAtom{Value: "a", Pos: 1},
								SymbolAtom{Value: "b", Pos: 1},
							},
							Pos: 0,
						},
					},
					Pos: 0,
				},
				List{
					Elements: []Node{
						SymbolAtom{Value: "print", Pos: 1},
						List{
							Elements: []Node{
								SymbolAtom{Value: "add", Pos: 1},
								IntAtom{Value: 1, Pos: 1},
								IntAtom{Value: 2, Pos: 1},
							},
							Pos: 0,
						},
					},
					Pos: 0,
				},
			},
		},
		{
			name:  "Multiple expressions with comments",
			input: "; First definition\n(define x 10)\n; Second expression\n(print x)",
			expected: []Node{
				List{
					Elements: []Node{
						SymbolAtom{Value: "define", Pos: 2},
						SymbolAtom{Value: "x", Pos: 2},
						IntAtom{Value: 10, Pos: 2},
					},
					Pos: 0,
				},
				List{
					Elements: []Node{
						SymbolAtom{Value: "print", Pos: 4},
						SymbolAtom{Value: "x", Pos: 4},
					},
					Pos: 0,
				},
			},
		},
		{
			name:  "Mixed atoms and lists",
			input: "42 (+ 1 2) \"hello\"",
			expected: []Node{
				IntAtom{Value: 42, Pos: 1},
				List{
					Elements: []Node{
						SymbolAtom{Value: "+", Pos: 1},
						IntAtom{Value: 1, Pos: 1},
						IntAtom{Value: 2, Pos: 1},
					},
					Pos: 0,
				},
				StringAtom{Value: "hello", Pos: 1},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ParseMultipleExpressions(tc.input)
			if err != nil {
				t.Fatalf("Failed to parse input: %v", err)
			}

			// Handle empty slice comparison
			if len(tc.expected) == 0 && len(result) == 0 {
				return
			}

			if !reflect.DeepEqual(result, tc.expected) {
				t.Fatalf("Parse result mismatch:\nExpected: %+v\nActual:   %+v", tc.expected, result)
			}
		})
	}
}

func TestParserErrorCases(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{
			name:  "Unmatched opening parenthesis",
			input: "(+ 1 2",
		},
		{
			name:  "Unmatched closing parenthesis",
			input: "+ 1 2)",
		},
		{
			name:  "Multiple unmatched opening parentheses",
			input: "((+ 1 2",
		},
		{
			name:  "Nested unmatched parentheses",
			input: "(+ (- 3 1) 2",
		},
		{
			name:  "Extra tokens after complete expression",
			input: "(+ 1 2) extra",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseSExpression(tc.input)
			if err == nil {
				t.Fatalf("Expected error for input: %q", tc.input)
			}
		})
	}
}

func TestParserNodeStringRepresentation(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Symbol",
			input:    "hello",
			expected: "hello",
		},
		{
			name:     "Integer",
			input:    "42",
			expected: "42",
		},
		{
			name:     "Float",
			input:    "3.14",
			expected: "3.140000",
		},
		{
			name:     "String",
			input:    `"hello world"`,
			expected: "hello world",
		},
		{
			name:     "Empty list",
			input:    "()",
			expected: "()",
		},
		{
			name:     "Simple list",
			input:    "(+ 1 2)",
			expected: "(+ 1 2)",
		},
		{
			name:     "Nested list",
			input:    "(+ (* 2 3) 4)",
			expected: "(+ (* 2 3) 4)",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ParseSExpression(tc.input)
			if err != nil {
				t.Fatalf("Failed to parse input: %v", err)
			}

			actual := result.String()
			if actual != tc.expected {
				t.Fatalf("String representation mismatch:\nExpected: %q\nActual:   %q", tc.expected, actual)
			}
		})
	}
}

func TestParserNodePosition(t *testing.T) {
	testCases := []struct {
		name        string
		input       string
		expectedPos NodePosition
	}{
		{
			name:        "Single line symbol",
			input:       "hello",
			expectedPos: 1,
		},
		{
			name:        "Multiline with symbol on second line",
			input:       "\nhello",
			expectedPos: 2,
		},
		{
			name:        "Symbol after comment",
			input:       "; comment\nhello",
			expectedPos: 2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ParseSExpression(tc.input)
			if err != nil {
				t.Fatalf("Failed to parse input: %v", err)
			}

			actualPos := result.Position()
			if actualPos != tc.expectedPos {
				t.Fatalf("Position mismatch:\nExpected: %d\nActual:   %d", tc.expectedPos, actualPos)
			}
		})
	}
}
