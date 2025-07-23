package main

import (
	"fmt"
)

const (
	OP_PUSH Operation = iota
	OP_ADD
	OP_MINUS
	OP_MUL
	OP_DUP
	OP_SWAP
	OP_JMP
	OP_JZ
	OP_HALT
)

const (
	TYPE_RAW ObjectType = iota
	TYPE_INT
	TYPE_STRING
	TYPE_FLOAT
)

type Operation int
type ObjectType int

type Object struct {
	Type  ObjectType
	Bytes []byte
}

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
		case OP_PUSH:
			vm.sp++
			vm.stack[vm.sp] = instruction.Operand
		case OP_ADD:
			b := vm.stack[vm.sp]
			vm.sp--
			a := vm.stack[vm.sp]

			result, err := vm.add(&a, &b)
			if err != nil {
				return err
			}
			vm.stack[vm.sp] = *result
		}
	}

	return nil
}

func (vm *VM) add(a, b *Object) (*Object, error) {
	if a.Type != b.Type {
		return nil, fmt.Errorf("[%d] ADD: type mismatch", vm.pc)
	}

	otype := a.Type

	switch otype {
	case TYPE_INT:
	case TYPE_FLOAT:
	case TYPE_RAW:
	case TYPE_STRING:
		panic("Unimplemented")
	default:
		return nil, fmt.Errorf("ADD: unkown type")
	}

	return nil, nil
}
