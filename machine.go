package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

const (
	OP_PUSH Operation = iota
	OP_POP            //
	OP_DUP            //
	OP_SWAP           //
	OP_OVER           //
	OP_ROT            //

	OP_ADD //
	OP_MINUS
	OP_MOD //
	OP_MUL
	OP_LT
	OP_GT //
	OP_LTE
	OP_GTE
	OP_NE
	OP_EQ //

	OP_STORE
	OP_LOAD
	OP_CALL
	OP_RET
	OP_SYSCALL

	OP_GOTO
	OP_JMP //
	OP_JZ  //

	OP_PRINT //
	OP_HALT  //
)

var ErrTypeMismatch = fmt.Errorf("type mismatch q and q")
var ErrStackUnderflow = fmt.Errorf("stack underflow")
var ErrInvalidOperation = fmt.Errorf("invalid operation")

type Operation int
type ObjectType uint8
type Program []Instruction

func (p Program) Display() {
	println("#      LN   INSTTRUCTION")
	for i, inst := range p {
		fmt.Printf("%03d -> %s\n", i, inst.String())
	}
}

type Instruction struct {
	Operation Operation
	Operand   Object
	LineNum   int
}

func (i *Instruction) String() string {
	return fmt.Sprintf("%03d: %s %s", i.LineNum, operationToString(i.Operation), i.Operand.String())
}

type CallFrame struct {
	returnAddr int
	locals     map[string]Object
}

type VM struct {
	stack     []Object
	program   Program
	memory    []Object
	varTable  map[string]Object
	callStack []CallFrame
	sp        int
	pc        int
	halted    bool
	debug     bool
}

func NewVM(program []Instruction) *VM {
	stack := [1000]Object{}

	vm := &VM{
		program:   program,
		stack:     stack[:],
		memory:    make([]Object, 1000),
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
	println()
}

func (vm *VM) Run() error {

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
			addr, _ := instruction.Operand.AsInt32()
			vm.pc = int(addr)

		case OP_POP:
			vm.pop()

		case OP_EQ:
			if err := hasErrors(vm.sizeCheck(2), vm.typeCheck(2)); err != nil {
				return nil
			}
			a, b := vm.pop(), vm.pop()
			val := uint8(0)
			if bytes.Equal(a.Bytes, b.Bytes) {
				val = 1
			}
			vm.push(Object{TYPE_BOOL, []byte{val}})

		case OP_GT:
			if err := hasErrors(vm.sizeCheck(2), vm.typeCheck(2)); err != nil {
				return err
			}
			a, b := vm.pop(), vm.pop()
			val := uint8(1)
			ok, err := a.GreaterThan(b)
			if err != nil {
				return err
			}
			if !ok {
				val = 0
			}
			vm.push(Object{TYPE_BOOL, []byte{val}})

		case OP_MOD:
			if err := hasErrors(vm.sizeCheck(2), vm.typeCheck(2)); err != nil {
				return err
			}
			a, b := vm.pop(), vm.pop()
			obj, err := b.Mod(a)
			if err != nil {
				return err
			}
			vm.push(obj)

		case OP_ADD:
			if err := vm.add(); err != nil {
				return err
			}

		case OP_DUP:
			if vm.sp < 0 {
				return fmt.Errorf("stack underflow on DUP")
			}
			vm.push(vm.Top())

		case OP_OVER:
			if vm.sp < 1 {
				return fmt.Errorf("stack underflow on OVER")
			}
			vm.sp++
			vm.stack[vm.sp] = vm.stack[vm.sp-2]

		case OP_ROT:
			if vm.sp < 2 {
				return fmt.Errorf("stack underflow on ROT")
			}
			vm.stack[vm.sp-2], vm.stack[vm.sp-1], vm.stack[vm.sp] = vm.stack[vm.sp-1], vm.stack[vm.sp], vm.stack[vm.sp-2]

		case OP_SWAP:
			if vm.sp < 1 {
				return fmt.Errorf("stack underflow on SWAP")
			}
			vm.stack[vm.sp], vm.stack[vm.sp-1] = vm.stack[vm.sp-1], vm.stack[vm.sp]

		case OP_JMP:
			if err := vm.sizeCheck(1); err != nil {
				return err
			}
			ok, err := vm.pop().AsBool()
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			toPc, err := instruction.Operand.AsInt32()
			if err != nil {
				return err
			}
			if err := vm.jump(int(toPc)); err != nil {
				return err
			}

		case OP_JZ:
			vm.jz(&instruction)

		case OP_STORE:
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
			addr, _ := instruction.Operand.AsInt32()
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
			fmt.Println("STDOUT:", vm.pop().String())

		default:
			println(operationToString(instruction.Operation))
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

// sizeCheck checks if stack has at least n objects
func (vm *VM) sizeCheck(n int) error {
	if vm.sp+1 >= n {
		return nil
	}
	return ErrStackUnderflow
}

// typeCheck checks if the last n objects on the stack are of the same type
func (vm *VM) typeCheck(n int) error {
	if err := vm.sizeCheck(n); err != nil {
		return err // stack underflow
	}

	top := vm.Top()
	for i := 1; i < n; i++ {
		if vm.stack[vm.sp-i].Type != top.Type {
			return ErrTypeMismatch
		}
	}
	return nil
}

func (vm *VM) equal(n int) error {
	if err := hasErrors(vm.sizeCheck(n), vm.typeCheck(n)); err != nil {
		return err
	}

	top := vm.pop()
	for range n {
		if !bytes.Equal(top.Bytes, vm.pop().Bytes) {
			vm.push(Object{Type: TYPE_BOOL, Bytes: []byte{0}})
			return nil
		}
	}

	vm.push(Object{TYPE_BOOL, []byte{1}})
	return nil
}

func (vm *VM) jz(instruction *Instruction) error {
	if vm.sp < 0 {
		return fmt.Errorf("stack underflow on JZ")
	}

	// parse the address
	address, err := instruction.Operand.AsInt32()
	if err != nil {
		return err
	}

	// validate the address
	if err := vm.isValidJumpAddress(int(address)); err != nil {
		return err
	}

	// parse the top value
	val, err := vm.pop().AsInt32()
	if err != nil {
		return err
	}

	// check if the top value is zero
	if val == 0 {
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
	if vm.sp < 1 {
		return fmt.Errorf("stack underflow on ADD")
	}

	a, b := vm.pop(), vm.pop()
	if a.Type != b.Type {
		return fmt.Errorf("[%d] ADD: type mismatch (%d vs %d)", vm.pc, a.Type, b.Type)
	}

	result := Object{
		Type: a.Type,
	}

	switch result.Type {

	case TYPE_INT32:
		ai, err := a.AsInt32()
		if err != nil {
			return fmt.Errorf("ADD: left operand: %v", err)
		}
		bi, err := b.AsInt32()
		if err != nil {
			return fmt.Errorf("ADD: right operand: %v", err)
		}

		sum := ai + bi
		buf := make([]byte, 4)
		binary.LittleEndian.PutUint32(buf, uint32(sum))

		result.Bytes = buf

	case TYPE_FLOAT64:
		af, err := a.AsFloat64()
		if err != nil {
			return fmt.Errorf("ADD: left operand: %v", err)
		}
		bf, err := b.AsFloat64()
		if err != nil {
			return fmt.Errorf("ADD: right operand: %v", err)
		}

		sum := af + bf
		buf := make([]byte, 8)
		binary.LittleEndian.PutUint64(buf, math.Float64bits(sum))

		result.Bytes = buf

	case TYPE_STRING:
		result.Bytes = []byte(a.AsString() + b.AsString())
	default:
		return fmt.Errorf("ADD: unsupported type %d", a.Type)
	}

	vm.push(result)
	return nil
}

func (vm *VM) debugPrint() {
	fmt.Println("------------------------")
	for i := 0; i <= vm.sp; i++ {
		fmt.Println(">", vm.stack[i].String())
	}
}
