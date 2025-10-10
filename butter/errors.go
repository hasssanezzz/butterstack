package butter

import "fmt"

var ErrStackUnderflow = fmt.Errorf("stack underflow")

type ErrTypeMismatch struct {
	Pos    int
	T1, T2 ObjectType
}

func (e *ErrTypeMismatch) Error() string {
	return fmt.Sprintf("[ERROR] line %d: type mismtach %s %s", e.Pos, e.T1, e.T2)
}

type ErrIllegalOperationOnType struct {
	Pos int
	Op  Operation
	T   ObjectType
}

func (e *ErrIllegalOperationOnType) Error() string {
	return fmt.Sprintf("[ERROR] line %d: illegal operation %s on type %s", e.Pos, e.Op, e.T)
}

type ErrDivisionByZero struct{ Pos int }

func (e *ErrDivisionByZero) Error() string {
	return fmt.Sprintf("[ERROR] line %d: division by zero", e.Pos)
}
