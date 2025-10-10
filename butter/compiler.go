package butter

import (
	"fmt"

	"dhassan.me/butterstack/parser"
)

// CompilerError represents an error during the compilation process.
type CompilerError struct {
	Pos  parser.NodePosition
	Node parser.Node
	Msg  string
}

func (e *CompilerError) Error() string {
	return fmt.Sprintf("compile error at position %d: %s", e.Pos, e.Msg)
}

// Compiler traverses the AST and generates bytecode.
type Compiler struct {
	program   Program
	constants []Object
	labels    map[string]int    // Label name -> instruction index
	functions map[string]string // Function name -> label name
	errors    []error
	nextLabel int
}

// NewCompiler creates a new Compiler instance.
func NewCompiler() *Compiler {
	return &Compiler{
		program:   make(Program, 0),
		constants: make([]Object, 0),
		labels:    make(map[string]int),
		functions: make(map[string]string),
		errors:    make([]error, 0),
		nextLabel: 0,
	}
}

// Compile initiates the compilation process on a given Node.
// Two-pass approach:
// Pass 1: Generate code and collect label mappings.
// Pass 2: Resolve label references in operands.
func (c *Compiler) Compile(node parser.Node) (Program, error) {
	// --- Pass 1: Code Generation & Label Collection ---
	c.reset()

	// Walk the AST to generate instructions
	c.walk(node)

	// Ensure program ends with HALT
	c.ensureHalt()

	if len(c.errors) > 0 {
		return nil, c.errors[0] // Return first error for simplicity
	}

	// --- Pass 2: Label Resolution (Patching) ---
	return c.resolveLabels()
}

// reset prepares the compiler for a new compilation run.
func (c *Compiler) reset() {
	c.program = make(Program, 0)
	c.labels = make(map[string]int)
	c.functions = make(map[string]string)
	c.errors = make([]error, 0)
	c.nextLabel = 0
}

// ensureHalt makes sure the program ends with a HALT instruction.
func (c *Compiler) ensureHalt() {
	if len(c.program) == 0 || c.program[len(c.program)-1].Operation != OP_HALT {
		// Append HALT at the end. Position 0 is a placeholder.
		c.emit(OP_HALT, Object{}, 0)
	}
}

// resolveLabels performs the second pass to patch label references.
func (c *Compiler) resolveLabels() (Program, error) {
	resolvedProgram := make(Program, len(c.program))
	copy(resolvedProgram, c.program)

	for i := range resolvedProgram {
		instr := &resolvedProgram[i]

		if instr.Operand.Type == TypeString {
			switch instr.Operation {
			case OP_JZ, OP_GOTO:
				labelName := instr.Operand.AsString()
				if address, ok := c.labels[labelName]; ok {
					instr.Operand = NewInt64Object(int64(address))
				} else {
					return nil, fmt.Errorf("undefined label '%s' referenced at instruction %d (line %d)", labelName, i, instr.LineNum)
				}
			case OP_CALL:
				funcName := instr.Operand.AsString()
				// Look for function name in functions map
				if labelName, ok := c.functions[funcName]; ok {
					if address, ok := c.labels[labelName]; ok {
						instr.Operand = NewInt64Object(int64(address))
					} else {
						return nil, fmt.Errorf("function label '%s' not found for function '%s'", labelName, funcName)
					}
				} else {
					return nil, fmt.Errorf("undefined function '%s' referenced at instruction %d (line %d)", funcName, i, instr.LineNum)
				}
			}
		}
	}
	return resolvedProgram, nil
}

// generateLabel creates a unique label name.
func (c *Compiler) generateLabel(prefix string) string {
	label := fmt.Sprintf("%s_%d", prefix, c.nextLabel)
	c.nextLabel++
	return label
}

// emitLabel records the current position as the target for a label.
func (c *Compiler) emitLabel(name string) {
	c.labels[name] = len(c.program)
}

// emit adds an instruction to the program.
func (c *Compiler) emit(op Operation, operand Object, pos parser.NodePosition, nodes ...parser.Node) {
	instr := Instruction{
		Operation: op,
		Operand:   operand,
		LineNum:   int(pos),
	}
	if len(nodes) > 0 {
		instr.Node = nodes[0].String()
	}
	c.program = append(c.program, instr)
}

// addError records a compilation error.
func (c *Compiler) addError(err error) {
	c.errors = append(c.errors, err)
}

// walk is the core recursive function that traverses the AST.
func (c *Compiler) walk(node parser.Node) {
	switch n := node.(type) {
	case parser.SymbolAtom:
		c.compileSymbolAtom(n)
	case parser.IntAtom:
		c.compileIntAtom(n)
	case parser.FloatAtom:
		c.compileFloatAtom(n)
	case parser.StringAtom:
		c.compileStringAtom(n)
	case parser.BooleanAtom:
		c.compileBooleanAtom(n)
	case parser.List:
		c.compileList(n)
	}
}

// --- Individual node compilation functions ---

func (c *Compiler) compileSymbolAtom(node parser.SymbolAtom) {
	c.emit(OP_LOAD, NewStringObject(node.Value), node.Pos, node)
}

func (c *Compiler) compileIntAtom(node parser.IntAtom) {
	c.emit(OP_PUSH, NewInt64Object(node.Value), node.Pos, node)
}

func (c *Compiler) compileFloatAtom(node parser.FloatAtom) {
	c.emit(OP_PUSH, NewFloat64Object(node.Value), node.Pos, node)
}

func (c *Compiler) compileStringAtom(node parser.StringAtom) {
	c.emit(OP_PUSH, NewStringObject(node.Value), node.Pos, node)
}

func (c *Compiler) compileBooleanAtom(node parser.BooleanAtom) {
	c.emit(OP_PUSH, NewBooleanObject(node.Value), node.Pos, node)
}

func (c *Compiler) compileList(node parser.List) {
	if len(node.Elements) == 0 {
		c.emit(OP_PUSH, NewNilObject(), node.Pos)
		return
	}

	// Check for special forms
	if firstElem, ok := node.Elements[0].(parser.SymbolAtom); ok {
		opName := firstElem.Value
		// Dispatch to specific handler functions
		switch opName {
		case "define":
			c.compileDefine(node)
			return
		case "set":
			c.compileSet(node)
			return
		case "begin":
			c.compileBegin(node)
			return
		case "print":
			c.compilePrint(node)
			return
		case "if":
			c.compileIf(node)
			return
		case "while":
			c.compileWhile(node)
			return
		case "func":
			c.compileFunc(node)
			return
		case "+", "-", "*", "/", "%", ">", "<", ">=", "<=", "=", "!=", "and", "or":
			c.compileBinaryOp(node)
			return
		}
	}

	// Default: Function Call
	c.compileFunctionCall(node)
}

// --- Special Form Compilers ---

func (c *Compiler) compileDefine(node parser.List) {
	if len(node.Elements) != 3 {
		c.addError(&CompilerError{Pos: node.Pos, Node: node, Msg: "'define' requires 2 arguments (name, value)"})
		return
	}
	c.walk(node.Elements[2]) // Evaluate value

	varNameNode, ok := node.Elements[1].(parser.SymbolAtom)
	if !ok {
		c.addError(&CompilerError{Pos: node.Elements[1].Position(), Node: node.Elements[1], Msg: "'define' first argument must be a symbol"})
		return
	}

	c.emit(OP_STORE, NewStringObject(varNameNode.Value), node.Pos, node)
}

func (c *Compiler) compileSet(node parser.List) {
	if len(node.Elements) != 3 {
		c.addError(&CompilerError{Pos: node.Pos, Node: node, Msg: "'set' requires 2 arguments (name, value)"})
		return
	}
	c.walk(node.Elements[2])
	varNameNode, ok := node.Elements[1].(parser.SymbolAtom)
	if !ok {
		c.addError(&CompilerError{Pos: node.Elements[1].Position(), Node: node.Elements[1], Msg: "'set' first argument must be a symbol"})
		return
	}
	c.emit(OP_STORE, NewStringObject(varNameNode.Value), node.Pos, node)
}

func (c *Compiler) compileBegin(node parser.List) {
	for _, expr := range node.Elements[1:] {
		c.walk(expr)
	}
}

func (c *Compiler) compilePrint(node parser.List) {
	if len(node.Elements) != 2 {
		c.addError(&CompilerError{Pos: node.Pos, Node: node, Msg: "'print' requires 1 argument"})
		return
	}
	c.walk(node.Elements[1])
	c.emit(OP_PRINT, Object{}, node.Pos, node)
}

func (c *Compiler) compileIf(node parser.List) {
	if len(node.Elements) < 3 || len(node.Elements) > 4 {
		c.addError(&CompilerError{Pos: node.Pos, Node: node, Msg: "'if' requires 2 or 3 arguments (condition, consequent, [alternative])"})
		return
	}

	consequentLabel := c.generateLabel("_if_consequent")
	alternativeLabel := c.generateLabel("_if_alternative")
	endLabel := c.generateLabel("_if_end")

	// 1. Evaluate condition
	c.walk(node.Elements[1])

	// 2. Emit JZ to jump to alternative (or end if no alternative)
	jumpTargetLabel := endLabel
	if len(node.Elements) == 4 {
		jumpTargetLabel = alternativeLabel
	}
	c.emit(OP_JZ, NewStringObject(jumpTargetLabel), node.Pos, node)

	// 3. Consequent (then branch)
	c.emitLabel(consequentLabel)
	c.walk(node.Elements[2])
	c.emit(OP_GOTO, NewStringObject(endLabel), node.Pos, node)

	// 4. Alternative (else branch) - optional
	if len(node.Elements) == 4 {
		c.emitLabel(alternativeLabel)
		c.walk(node.Elements[3])
	}

	// 5. End label
	c.emitLabel(endLabel)
}

func (c *Compiler) compileWhile(node parser.List) {
	if len(node.Elements) < 2 {
		c.addError(&CompilerError{Pos: node.Pos, Node: node, Msg: "'while' requires at least 1 condition and 1 body expression"})
		return
	}

	loopStartLabel := c.generateLabel("_while_start")
	loopBodyLabel := c.generateLabel("_while_body")
	loopEndLabel := c.generateLabel("_while_end")

	c.emitLabel(loopStartLabel)
	c.walk(node.Elements[1]) // condition

	c.emit(OP_JZ, NewStringObject(loopEndLabel), node.Pos)

	c.emitLabel(loopBodyLabel)

	for _, bodyExpr := range node.Elements[2:] {
		c.walk(bodyExpr)
	}

	c.emit(OP_GOTO, NewStringObject(loopStartLabel), node.Pos)

	c.emitLabel(loopEndLabel)
}

func (c *Compiler) compileBinaryOp(node parser.List) {
	if len(node.Elements) < 3 {
		c.addError(&CompilerError{Pos: node.Pos, Node: node, Msg: fmt.Sprintf("'%s' requires at least 2 arguments", node.Elements[0].(parser.SymbolAtom).Value)})
		return
	}
	// Handle binary ops (two operands) for now
	c.walk(node.Elements[1])
	c.walk(node.Elements[2])

	opName := node.Elements[0].(parser.SymbolAtom).Value
	var op Operation
	switch opName {
	case "and":
		op = OP_AND
	case "or":
		op = OP_OR
	case "+":
		op = OP_ADD
	case "-":
		op = OP_MINUS
	case "*":
		op = OP_MUL
	case "/":
		op = OP_DIV
	case "%":
		op = OP_MOD
	case ">":
		op = OP_GT
	case "<":
		op = OP_LT
	case ">=":
		op = OP_GTE
	case "<=":
		op = OP_LTE
	case "=":
		op = OP_EQ
	case "!=":
		op = OP_NE
	case "!":
		op = OP_NOT
	default:
		c.addError(&CompilerError{Pos: node.Pos, Node: node, Msg: fmt.Sprintf("unsupported operator '%s'", opName)})
		return
	}
	c.emit(op, Object{}, node.Pos)
}

func (c *Compiler) compileFunctionCall(node parser.List) {
	// 1. Walk all arguments
	for _, argNode := range node.Elements[1:] {
		c.walk(argNode)
	}

	// 2. Determine the function to call.
	if funcSymbol, ok := node.Elements[0].(parser.SymbolAtom); ok {
		// Use OP_CALL with function name - will be resolved to address in second pass
		c.emit(OP_CALL, NewStringObject(funcSymbol.Value), node.Pos)
	} else {
		c.addError(&CompilerError{Pos: node.Elements[0].Position(), Node: node.Elements[0], Msg: "function expressions not yet supported"})
	}
}

// Convenience function
func (c *Compiler) compileFunc(node parser.List) {
	// (func name (param1 param2 ...) body)
	if len(node.Elements) != 4 {
		c.addError(&CompilerError{Pos: node.Pos, Node: node, Msg: "'func' requires exactly 3 arguments (name, parameters, body)"})
		return
	}

	// Extract function name
	funcNameNode, ok := node.Elements[1].(parser.SymbolAtom)
	if !ok {
		c.addError(&CompilerError{Pos: node.Elements[1].Position(), Node: node.Elements[1], Msg: "function name must be a symbol"})
		return
	}
	funcName := funcNameNode.Value

	// Extract parameters
	paramListNode, ok := node.Elements[2].(parser.List)
	if !ok {
		c.addError(&CompilerError{Pos: node.Elements[2].Position(), Node: node.Elements[2], Msg: "function parameters must be a list"})
		return
	}

	// Validate parameters are all symbols
	var paramNames []string
	for _, paramNode := range paramListNode.Elements {
		if paramSymbol, ok := paramNode.(parser.SymbolAtom); ok {
			paramNames = append(paramNames, paramSymbol.Value)
		} else {
			c.addError(&CompilerError{Pos: paramNode.Position(), Node: paramNode, Msg: "function parameter must be a symbol"})
			return
		}
	}

	// Generate labels
	funcStartLabel := c.generateLabel("func_" + funcName + "_start")
	funcEndLabel := c.generateLabel("func_" + funcName + "_end")

	// Record function name to label mapping
	c.functions[funcName] = funcStartLabel

	// Jump over function definition during normal execution
	c.emit(OP_GOTO, NewStringObject(funcEndLabel), node.Pos, node)

	// Mark function start
	c.emitLabel(funcStartLabel)

	// Store parameters in local variables (in reverse order since they're on stack)
	for i := len(paramNames) - 1; i >= 0; i-- {
		c.emit(OP_STORE, NewStringObject(paramNames[i]), node.Pos)
	}

	// Compile function body
	c.walk(node.Elements[3])

	// Return from function
	c.emit(OP_RET, NewNilObject(), node.Pos)

	// Mark function end
	c.emitLabel(funcEndLabel)

	// Function address will be resolved in resolveLabels phase
	// The function name to address mapping is handled by the label resolution
}

func CompileSExpression(input string) (Program, error) {
	// Try parsing multiple expressions first
	expressions, err := parser.ParseMultipleExpressions(input)
	if err != nil {
		return nil, err
	}

	compiler := NewCompiler()

	// If we have multiple expressions, wrap them in a begin-like structure
	if len(expressions) > 1 {
		// Create a synthetic List node that acts like (begin ...)
		beginNode := parser.List{
			Elements: append([]parser.Node{parser.SymbolAtom{Value: "begin"}}, expressions...),
		}
		return compiler.Compile(beginNode)
	} else if len(expressions) == 1 {
		// Single expression, compile directly
		return compiler.Compile(expressions[0])
	} else {
		// No expressions, just return empty program with HALT
		compiler.ensureHalt()
		return compiler.program, nil
	}
}
