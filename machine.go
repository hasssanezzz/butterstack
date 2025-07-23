package main

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	OP_PUSH Operation = iota
	OP_ADD
	OP_MINUS
	OP_MUL

	OP_DUP
	OP_SWAP
	OP_OVER
	OP_ROT

	OP_JMP
	OP_JZ
	OP_PRINT
	OP_HALT
)

type Operation int
type ObjectType int

type Instruction struct {
	Operation Operation
	Operand   Object
}

type VM struct {
	stack   []Object
	program []Instruction
	sp      int
	pc      int
	halted  bool
}

func NewVM(program []Instruction) *VM {
	vm := &VM{
		program: program,
		stack:   make([]Object, 1000),
		sp:      -1,
		pc:      0,
		halted:  false,
	}

	return vm
}

func (vm *VM) Run() error {
	for !vm.halted && vm.pc < len(vm.program) {
		instruction := vm.program[vm.pc]
		vm.pc++

		switch instruction.Operation {
		case OP_HALT:
			vm.halted = true
		case OP_PUSH:
			vm.push(instruction.Operand)
		case OP_ADD:
			if err := vm.add(); err != nil {
				return err
			}
		case OP_DUP:
			if vm.sp < 0 {
				return fmt.Errorf("stack underflow on DUP")
			}
			vm.sp++
			vm.stack[vm.sp] = vm.stack[vm.sp-1]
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
			toPc, err := instruction.Operand.AsInt32()
			if err != nil {
				return err
			}
			if err := vm.jump(int(toPc)); err != nil {
				return err
			}
		case OP_JZ:
			vm.jz(&instruction)
		case OP_PRINT:
			fmt.Println(vm.pop().String())
		default:
			return fmt.Errorf("unknown opcode: %q", instruction.Operation)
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

func (vm *VM) jz(instruction *Instruction) error {
	if vm.sp < 0 {
		return fmt.Errorf("stack underflow on JZ")
	}

	// parse the address
	address, err := instruction.Operand.AsInt32()
	if err != nil {
		instruction.Operand.AsInt32()
	}

	// validate the address
	if err := vm.isValidJumpAddress(int(address)); err != nil {
		return err
	}

	// parse the top value
	val, err := vm.pop().AsInt32()
	if err != nil {
		return nil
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
		panic("stack underflow")
	}

	obj := vm.stack[vm.sp]
	vm.stack[vm.sp] = Object{} // reset
	vm.sp--
	return obj
}

func (vm *VM) add() error {
	if vm.sp < 1 {
		return fmt.Errorf("stack underflow on JZ")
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
	case TYPE_FLOAT46:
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
