package butter

import (
	"bytes"
	"testing"
)

func compareProgramOutput(program Program, expectedOutput string) (string, bool, error) {
	buf := bytes.NewBuffer(nil)
	if err := RunProgramWithWriter(program, buf); err != nil {
		return "", false, err
	}
	return buf.String(), buf.String() == expectedOutput, nil
}

func TestCompilerTableDriven(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Simple conditional true",
			input:    `(if (= 1 1) (print "hello") (print "lol"))`,
			expected: "hello",
		},
		{
			name: "Function definition and call",
			input: `(func add (a b) (+ a b))
		(print (add 5 3))`,
			expected: "8",
		},
		{
			name: "Multiple functions",
			input: `(func double (x) (* x 2))
		(func square (x) (* x x))
		(func add (a b) (+ a b))
		(print (add (double 3) (square 4)))`,
			expected: "22",
		},
		{
			name: "Recursive function",
			input: `(func factorial (n)
			(if (= n 0)
				1
				(* n (factorial (- n 1)))))
		(print (factorial 5))`,
			expected: "120",
		},
		{
			name: "Nested function calls",
			input: `(func add3 (a b c) (+ a (+ b c)))
		(func mul (x y) (* x y))
		(print (add3 (mul 2 3) (mul 4 5) 10))`,
			expected: "36",
		},
		{
			name:     "Single expression",
			input:    `(print "Hello World")`,
			expected: "Hello World",
		},
		{
			name: "Multiple simple expressions",
			input: `(print "First")
		(print "Second")
		(print "Third")`,
			expected: "FirstSecondThird",
		},
		{
			name: "Variables and functions",
			input: `(define x 42)
		(func square (n) (* n n))
		(print (square x))`,
			expected: "1764",
		},
		{
			name: "Comments handling",
			input: `; This is a comment
	(print "Hello") ; Another comment
	; Full line comment
	(print "World")`,
			expected: "HelloWorld",
		},
		{
			name: "Mixed comments and code",
			input: `; Define a simple function
	(func greet (name)
		; Print greeting message with begin for multiple expressions
		(begin
			(print "Hello")
			(print name))) ; End of function

	; Call the function
	(greet "ButterStack")`,
			expected: "HelloButterStack",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileSExpression(tc.input)
			if err != nil {
				t.Fatalf("Failed to compile program: %v", err)
			}

			output, match, err := compareProgramOutput(program, tc.expected)
			if err != nil {
				t.Fatalf("Failed to run program: %v", err)
			}
			if !match {
				t.Fatalf("Program output mismatch:\nExpected: %q\nActual:   %q", tc.expected, output)
			}
		})
	}
}

func TestEmptyInput(t *testing.T) {
	input := ``
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	// Should just have HALT
	if len(program) != 1 || program[0].Operation != OP_HALT {
		t.Fatal("Expected single HALT instruction for empty input")
	}
}
