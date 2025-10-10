package butter

import "testing"

func TestCompiler(t *testing.T) {
	input := `(if (= 1 1) (print "hello") (print "a7a"))`
	_, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFunctionCompilation(t *testing.T) {
	input := `(func add (a b) (+ a b))
		(print (add 5 3))`
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestMultipleFunctions(t *testing.T) {
	input := `(func double (x) (* x 2))
		(func square (x) (* x x))
		(func add (a b) (+ a b))
		(print (add (double 3) (square 4)))`
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestRecursiveFunction(t *testing.T) {
	input := `(func factorial (n)
			(if (= n 0)
				1
				(* n (factorial (- n 1)))))
		(print (factorial 5))`
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestNestedFunctionCalls(t *testing.T) {
	input := `(func add3 (a b c) (+ a (+ b c)))
		(func mul (x y) (* x y))
		(print (add3 (mul 2 3) (mul 4 5) 10))`
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		t.Fatal(err)
	}
}

// TestMahcineFunctions removed - we now implement functions in the compiler, not the VM
// The old OP_FUNC approach is no longer used

func TestSingleExpression(t *testing.T) {
	input := `(print "Hello World")`
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestMultipleSimpleExpressions(t *testing.T) {
	input := `(print "First")
		(print "Second")
		(print "Third")`
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestVariablesAndFunctionsWithoutBegin(t *testing.T) {
	input := `(define x 42)
		(func square (n) (* n n))
		(print (square x))`
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		t.Fatal(err)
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

func TestCommentsHandling(t *testing.T) {
	input := `; This is a comment
	(print "Hello") ; Another comment
	; Full line comment
	(print "World")`
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		t.Fatal(err)
	}
}

func TestMixedCommentsAndCode(t *testing.T) {
	input := `; Define a simple function
	(func greet (name)
		; Print greeting message with begin for multiple expressions
		(begin
			(print "Hello")
			(print name))) ; End of function

	; Call the function
	(greet "ButterStack")`
	program, err := CompileSExpression(input)
	if err != nil {
		t.Fatal(err)
	}

	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		t.Fatal(err)
	}
}
