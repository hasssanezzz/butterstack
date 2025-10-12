package butter

import (
	"fmt"
	"io"
	"os"
)

type Operation uint8
type ObjectType int
type Program []Instruction

func (p Program) Display() {
	fmt.Println("#      LN   INSTTRUCTION")
	for i, inst := range p {
		fmt.Printf("%03d -> %s (%s)\n", i, inst.String(), inst.Operand.Type)
	}
}

type Instruction struct {
	Operation Operation
	Operand   Object
	LineNum   int
	Node      string
}

func (i *Instruction) String() string {
	return fmt.Sprintf("%03d: %s %s", i.LineNum, i.Operation, i.Operand.String())
}

type CallFrame struct {
	returnAddr int
	locals     map[string]Object
}

type VM struct {
	writer    io.Writer
	stack     []Object
	program   Program
	varTable  map[string]Object
	callStack []CallFrame
	sp        int
	pc        int
	halted    bool
	debug     bool
}

func RunProgram(p Program) error {
	return RunProgramWithWriter(p, os.Stdout)
}

func RunProgramWithWriter(program Program, w io.Writer) error {
	return NewVM(program).Run(w)
}

func NewVM(program Program) *VM {
	stack := [1000]Object{}

	vm := &VM{
		program:   program,
		stack:     stack[:],
		varTable:  map[string]Object{},
		callStack: make([]CallFrame, 0),
		sp:        -1,
		pc:        0,
		halted:    false,
		debug:     false,
	}

	return vm
}

func (vm *VM) DisplayStack() {
	for i := 0; i <= vm.sp; i++ {
		obj := vm.stack[i]
		fmt.Printf("[%s]", obj.String())
	}
	fmt.Println()
}

func (vm *VM) Run(w io.Writer, debug ...bool) error {
	if len(debug) > 0 && debug[0] {
		vm.debug = true
	}

	for !vm.halted && vm.pc < len(vm.program) {
		instruction := vm.program[vm.pc]
		vm.pc++

		if vm.debug {
			vm.DisplayStack()
			println("------- Executing", instruction.String())
		}

		switch instruction.Operation {
		case OP_HALT:
			vm.halted = true

		case OP_PUSH:
			vm.push(instruction.Operand)

		case OP_GOTO:
			vm.jump(int(instruction.Operand.AsInt64()))

		case OP_POP:
			vm.pop()

		case OP_EQ:
			if err := vm.validate(2, -1); err != nil {
				return err
			}
			a, b := vm.pop(), vm.pop()
			vm.push(NewBooleanObject(a.Equals(b)))

		case OP_NE:
			if err := vm.validate(2, -1); err != nil {
				return err
			}
			a, b := vm.pop(), vm.pop()
			vm.push(NewBooleanObject(!a.Equals(b)))

		case OP_GT:
			if err := vm.validate(2, TypeFloat64, TypeInt64, TypeString); err != nil {
				return err
			}
			b, a := vm.pop(), vm.pop()
			ok, err := a.GreaterThan(b)
			if err != nil {
				return err
			}
			vm.push(NewBooleanObject(ok))

		case OP_GTE:
			if err := vm.validate(2, TypeFloat64, TypeInt64, TypeString); err != nil {
				return err
			}
			b, a := vm.pop(), vm.pop()
			ok, err := a.GreaterThanOrEqual(b)
			if err != nil {
				return err
			}
			vm.push(NewBooleanObject(ok))

		case OP_LT:
			if err := vm.validate(2, TypeFloat64, TypeInt64, TypeString); err != nil {
				return err
			}
			b, a := vm.pop(), vm.pop()
			ok, err := a.LessThan(b)
			if err != nil {
				return err
			}
			vm.push(NewBooleanObject(ok))

		case OP_LTE:
			if err := vm.validate(2, TypeFloat64, TypeInt64, TypeString); err != nil {
				return err
			}
			b, a := vm.pop(), vm.pop()
			ok, err := a.LessThanOrEqual(b)
			if err != nil {
				return err
			}
			vm.push(NewBooleanObject(ok))

		case OP_NOT:
			if err := vm.validate(1); err != nil {
				return err
			}
			a := vm.pop()
			if a.Type != TypeBool {
				return &ErrTypeMismatch{}
			}
			vm.push(NewBooleanObject(!a.AsBool()))

		case OP_AND:
			if err := vm.validate(2, TypeBool); err != nil { // FIXME: validate does work?
				return err
			}
			a, b := vm.pop(), vm.pop()
			vm.push(NewBooleanObject(a.AsBool() && b.AsBool()))

		case OP_OR:
			if err := vm.validate(2, TypeBool); err != nil {
				return err
			}
			a, b := vm.pop(), vm.pop()
			if a.Type != TypeBool {
				return &ErrIllegalOperationOnType{instruction.LineNum, OP_OR, a.Type}
			}
			vm.push(NewBooleanObject(a.AsBool() || b.AsBool()))

		case OP_MOD:
			if err := vm.validate(2, TypeInt64); err != nil {
				return err
			}
			a, b := vm.pop(), vm.pop()
			if b.AsInt64() == 0 {
				return &ErrDivisionByZero{instruction.LineNum}
			}
			obj, err := b.Mod(a)
			if err != nil {
				return err
			}
			vm.push(obj)

		case OP_ADD:
			if err := vm.add(); err != nil {
				return err
			}

		case OP_MINUS:
			if err := vm.minus(); err != nil {
				return err
			}

		case OP_MUL:
			if err := vm.mul(); err != nil {
				return err
			}

		case OP_DIV:
			if err := vm.div(); err != nil {
				return err
			}

		case OP_DUP:
			if err := vm.validate(1); err != nil {
				return err
			}
			vm.push(vm.Top())

		case OP_OVER:
			if err := vm.validate(1); err != nil {
				return err
			}
			vm.sp++
			vm.stack[vm.sp] = vm.stack[vm.sp-2]

		case OP_ROT:
			if err := vm.validate(2); err != nil {
				return err
			}
			vm.stack[vm.sp-2], vm.stack[vm.sp-1], vm.stack[vm.sp] = vm.stack[vm.sp-1], vm.stack[vm.sp], vm.stack[vm.sp-2]

		case OP_SWAP:
			if err := vm.validate(1); err != nil {
				return err
			}
			vm.stack[vm.sp], vm.stack[vm.sp-1] = vm.stack[vm.sp-1], vm.stack[vm.sp]

		case OP_JMP:
			if err := vm.validate(1, TypeBool); err != nil {
				return err
			}
			ok := vm.pop().AsBool()
			if ok {
				if err := vm.jump(int(instruction.Operand.AsInt64())); err != nil {
					return err
				}
			}

		case OP_JZ:
			vm.jz(&instruction)

		case OP_STORE:
			if err := vm.validate(1); err != nil {
				return err
			}

			val := vm.pop()
			name := instruction.Operand.AsString()

			if len(vm.callStack) == 0 {
				vm.varTable[name] = val
			} else {
				frame := &vm.callStack[len(vm.callStack)-1]
				frame.locals[name] = val
			}

		case OP_LOAD:
			name := instruction.Operand.AsString()
			if len(vm.callStack) == 0 {
				if val, ok := vm.varTable[name]; ok {
					vm.push(val)
				} else {
					return fmt.Errorf("line %d: undefined global variable %s", instruction.LineNum, name)
				}
			} else {
				frame := &vm.callStack[len(vm.callStack)-1]
				if val, ok := frame.locals[name]; ok {
					vm.push(val)
				} else {
					return fmt.Errorf("line %d: undefined local variable %s", instruction.LineNum, name)
				}
			}

		case OP_CALL:
			addr := instruction.Operand.AsInt64()
			frame := CallFrame{vm.pc, make(map[string]Object, 100)}
			vm.callStack = append(vm.callStack, frame)
			vm.pc = int(addr)

		case OP_RET:
			if len(vm.callStack) == 0 {
				return fmt.Errorf("line %d: RET with empty call stack", instruction.LineNum)
			}
			last := len(vm.callStack) - 1
			frame := vm.callStack[last]
			vm.callStack = vm.callStack[:last] // pop the call stack
			vm.pc = frame.returnAddr

		case OP_PRINT:
			if err := vm.validate(1); err != nil {
				return err
			}
			w.Write([]byte(vm.pop().String()))

		default:
			return fmt.Errorf("line %d: unknown opcode: %q", instruction.LineNum, instruction.Operation)
		}
	}

	return nil
}

func (vm *VM) Top() Object {
	if vm.sp < 0 {
		panic("stack underflow")
	}
	return vm.stack[vm.sp]
}

func (vm *VM) validate(n int, types ...ObjectType) error {
	// ensure there are at least n elements on the stack
	if vm.sp+1 < n {
		return fmt.Errorf("line %d: stack underflow: need %d values, have %d", vm.program[vm.pc].LineNum, n, vm.sp+1)
	}

	// no type constraints
	if len(types) == 0 {
		return nil
	}

	// helper to check a single element type
	checkType := func(idx int, expected ObjectType) error {
		actual := vm.stack[vm.sp-idx].Type
		if actual != expected {
			return fmt.Errorf("line %d: type mismatch: expected %v, got %v", vm.program[vm.pc].LineNum, expected, actual)
		}
		return nil
	}

	// single type case (or -1 meaning "all same type as top")
	if len(types) == 1 {
		t := types[0]
		if t == -1 {
			// all top n elements must have same type as the top element
			topType := vm.Top().Type
			for i := range n {
				if vm.stack[vm.sp-i].Type != topType {
					return fmt.Errorf("line %d: type mismatch: expected all %v", vm.program[vm.pc].LineNum, topType)
				}
			}
			return nil
		}
		// t != -1 -> all top n elements must be type t
		for i := range n {
			if err := checkType(i, t); err != nil {
				return err
			}
		}
		return nil
	}

	// multiple allowed types: each of the top n elements must be one of the allowed types
	allowed := map[ObjectType]struct{}{}
	for _, t := range types {
		allowed[t] = struct{}{}
	}
	for i := range n {
		actual := vm.stack[vm.sp-i].Type
		if _, ok := allowed[actual]; !ok {
			return fmt.Errorf("line %d: type mismatch: value at stack[%d] has type %v which is not allowed", vm.program[vm.pc].LineNum, vm.sp-i, actual)
		}
	}
	return nil
}

func (vm *VM) isValidJumpAddress(n int) error {
	if n < 0 || n >= len(vm.program) {
		return fmt.Errorf("invalid jump address: %d", n)
	}
	return nil
}

func (vm *VM) jump(n int) error {
	if err := vm.isValidJumpAddress(n); err != nil {
		return err
	}
	vm.pc = n
	return nil
}

func (vm *VM) jz(instruction *Instruction) error {
	if vm.sp < 0 {
		return fmt.Errorf("stack underflow on JZ")
	}

	// validate the address
	address := instruction.Operand.AsInt64()
	if err := vm.isValidJumpAddress(int(address)); err != nil {
		return err
	}

	// check if the top value is zero
	o := vm.pop()
	jump := true

	if o.Type == TypeBool {
		jump = !o.AsBool()
	} else if o.isNumeric() {
		if o.Type == TypeInt64 {
			jump = o.AsInt64() == 0
		} else {
			jump = o.AsFloat64() == 0
		}
	} else {
		return &ErrIllegalOperationOnType{instruction.LineNum, OP_JMP, o.Type}
	}

	if jump {
		vm.jump(int(address))
	}

	return nil
}

func (vm *VM) push(obj Object) {
	vm.sp++
	vm.stack[vm.sp] = obj
}

func (vm *VM) pop() Object {
	if vm.sp < 0 {
		panic(fmt.Sprintf("line %d: stack underflow", vm.program[vm.pc].LineNum))
	}

	obj := vm.stack[vm.sp]
	vm.stack[vm.sp] = Object{} // reset
	vm.sp--
	return obj
}

func (vm *VM) add() error {
	if err := vm.validate(2, TypeString, TypeInt64, TypeFloat64); err != nil {
		return err
	}
	a, b := vm.pop(), vm.pop()
	c, err := a.Add(b)
	if err != nil {
		return err
	}
	vm.push(c)
	return nil
}

func (vm *VM) mul() error {
	if err := vm.validate(2, TypeInt64, TypeFloat64); err != nil {
		return err
	}
	a, b := vm.pop(), vm.pop()
	c, err := a.Mul(b)
	if err != nil {
		return err
	}
	vm.push(c)
	return nil
}

func (vm *VM) div() error {
	if err := vm.validate(2, TypeInt64, TypeFloat64); err != nil {
		return err
	}
	a, b := vm.pop(), vm.pop()
	c, err := b.Div(a)
	if err != nil {
		return err
	}
	vm.push(c)
	return nil
}

func (vm *VM) minus() error {
	if err := vm.validate(2, TypeInt64, TypeFloat64); err != nil {
		return err
	}
	a, b := vm.pop(), vm.pop()
	c, err := b.Minus(a)
	if err != nil {
		return err
	}
	vm.push(c)
	return nil
}

func (vm *VM) debugPrint() {
	fmt.Println("------------------------")
	for i := 0; i <= vm.sp; i++ {
		fmt.Println(">", vm.stack[i].String())
	}
}
