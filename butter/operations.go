package butter

import "fmt"

const (
	OP_NOP Operation = iota
	OP_PUSH
	OP_POP
	OP_DUP
	OP_SWAP
	OP_OVER
	OP_ROT

	OP_ADD
	OP_MINUS
	OP_MOD
	OP_DIV
	OP_MUL
	OP_LT
	OP_GT
	OP_LTE
	OP_GTE
	OP_NE
	OP_EQ

	OP_AND
	OP_OR
	OP_NOT

	OP_STORE
	OP_LOAD
	OP_FUNC
	OP_CALLF
	OP_CALL
	OP_RET
	OP_SYSCALL // unimplemented

	OP_GOTO
	OP_JMP
	OP_JZ

	OP_PRINT
	OP_HALT
)

func (o Operation) String() string {
	switch o {
	case OP_NOP:
		return "PUSH"
	case OP_PUSH:
		return "PUSH"
	case OP_POP:
		return "POP"
	case OP_DUP:
		return "DUP"
	case OP_SWAP:
		return "SWAP"
	case OP_OVER:
		return "OVER"
	case OP_ROT:
		return "ROT"

	case OP_ADD:
		return "ADD"
	case OP_MINUS:
		return "MINUS"
	case OP_MOD:
		return "MOD"
	case OP_DIV:
		return "DIV"
	case OP_MUL:
		return "MUL"
	case OP_LT:
		return "LT"
	case OP_GT:
		return "GT"
	case OP_LTE:
		return "LTE"
	case OP_GTE:
		return "GTE"
	case OP_NE:
		return "NE"
	case OP_EQ:
		return "EQ"

	case OP_AND:
		return "AND"
	case OP_OR:
		return "OR"
	case OP_NOT:
		return "NOT"

	case OP_STORE:
		return "STORE"
	case OP_LOAD:
		return "LOAD"
	case OP_FUNC:
		return "FUNC"
	case OP_CALLF:
		return "CALLF"

	case OP_CALL:
		return "CALL"
	case OP_RET:
		return "RET"
	case OP_SYSCALL:
		return "SYSCALL"

	case OP_GOTO:
		return "GOTO"
	case OP_JMP:
		return "JMP"
	case OP_JZ:
		return "JZ"

	case OP_PRINT:
		return "PRINT"
	case OP_HALT:
		return "HALT"

	default:
		return fmt.Sprintf("UNKNOWN(%d)", int(o))
	}
}
