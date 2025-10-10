package butter

import (
	"errors"
	"fmt"
)

const (
	TypeNil ObjectType = iota
	TypeInt64
	TypeFloat64
	TypeString
	TypeBool
	TypeFunc
	TypeRaw
)

// String returns a human-readable name for the ObjectType.
func (t ObjectType) String() string {
	switch t {
	case TypeNil:
		return "NIL"
	case TypeInt64:
		return "INT64"
	case TypeFloat64:
		return "FLOAT64"
	case TypeString:
		return "STRING"
	case TypeBool:
		return "BOOL"
	case TypeFunc:
		return "FUNC"
	case TypeRaw:
		return "RAW"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", int(t))
	}
}

type Object struct {
	Type  ObjectType
	Value any
}

// isNumeric checks if the Object is a numeric type (int64 or float64).
func (o Object) isNumeric() bool {
	return o.OfType(TypeInt64) || o.OfType(TypeFloat64)
}

// promoteToFloat64 converts an Object to float64 if it's a numeric type.
// Returns the value and a boolean indicating success.
func (o Object) promoteToFloat64() (float64, bool) {
	switch o.Type {
	case TypeInt64:
		return float64(o.AsInt64()), true
	case TypeFloat64:
		return o.AsFloat64(), true
	}
	return 0, false
}

func (o Object) GreaterThan(other Object) (bool, error) {
	// Handle numeric comparisons with promotion
	if o.isNumeric() && other.isNumeric() {
		oVal, oIsFloat := o.promoteToFloat64()
		otherVal, otherIsFloat := other.promoteToFloat64()

		if !oIsFloat || !otherIsFloat {
			// Should not happen if isNumeric is true, but check for safety
			return false, errors.New("failed to promote numeric types for comparison")
		}
		return oVal > otherVal, nil
	}

	// Handle same-type comparisons (existing logic)
	if o.Type != other.Type {
		return false, &ErrTypeMismatch{T1: o.Type, T2: other.Type}
	}

	switch o.Type {
	case TypeString:
		return o.AsString() > other.AsString(), nil
	case TypeBool:
		return false, nil
	case TypeRaw:
		return false, errors.New("GT not implemented for TYPE_RAW")
	default:
		return false, fmt.Errorf("GT not supported for type %d", o.Type)
	}
}

func (o Object) GreaterThanOrEqual(other Object) (bool, error) {
	// Handle numeric comparisons with promotion
	if o.isNumeric() && other.isNumeric() {
		oVal, oIsFloat := o.promoteToFloat64()
		otherVal, otherIsFloat := other.promoteToFloat64()

		if !oIsFloat || !otherIsFloat {
			// Should not happen if isNumeric is true, but check for safety
			return false, errors.New("failed to promote numeric types for comparison")
		}
		return oVal >= otherVal, nil
	}

	// Handle same-type comparisons (existing logic)
	if o.Type != other.Type {
		return false, &ErrTypeMismatch{T1: o.Type, T2: other.Type}
	}

	switch o.Type {
	case TypeString:
		return o.AsString() >= other.AsString(), nil
	case TypeBool:
		return false, nil
	case TypeRaw:
		return false, errors.New("GTE not implemented for TYPE_RAW")
	default:
		return false, fmt.Errorf("GTE not supported for type %d", o.Type)
	}
}

func (o Object) LessThan(other Object) (bool, error) {
	// Handle numeric comparisons with promotion
	if o.isNumeric() && other.isNumeric() {
		oVal, oIsFloat := o.promoteToFloat64()
		otherVal, otherIsFloat := other.promoteToFloat64()

		if !oIsFloat || !otherIsFloat {
			// Should not happen if isNumeric is true, but check for safety
			return false, errors.New("failed to promote numeric types for comparison")
		}
		return oVal < otherVal, nil
	}

	// Handle same-type comparisons (existing logic)
	if o.Type != other.Type {
		return false, &ErrTypeMismatch{T1: o.Type, T2: other.Type}
	}

	switch o.Type {
	case TypeString:
		return o.AsString() < other.AsString(), nil
	case TypeBool:
		return false, nil
	case TypeRaw:
		return false, errors.New("LT not implemented for TYPE_RAW")
	default:
		return false, fmt.Errorf("LT not supported for type %d", o.Type)
	}
}

func (o Object) LessThanOrEqual(other Object) (bool, error) {
	// Handle numeric comparisons with promotion
	if o.isNumeric() && other.isNumeric() {
		oVal, oIsFloat := o.promoteToFloat64()
		otherVal, otherIsFloat := other.promoteToFloat64()

		if !oIsFloat || !otherIsFloat {
			// Should not happen if isNumeric is true, but check for safety
			return false, errors.New("failed to promote numeric types for comparison")
		}
		return oVal <= otherVal, nil
	}

	// Handle same-type comparisons (existing logic)
	if o.Type != other.Type {
		return false, &ErrTypeMismatch{T1: o.Type, T2: other.Type}
	}

	switch o.Type {
	case TypeString:
		return o.AsString() <= other.AsString(), nil
	case TypeBool:
		return false, nil
	case TypeRaw:
		return false, errors.New("LTE not implemented for TYPE_RAW")
	default:
		return false, fmt.Errorf("LTE not supported for type %d", o.Type)
	}
}

// Equals checks if two objects are equal using value comparison
func (o Object) Equals(other Object) bool {
	if o.Type != other.Type {
		return false
	}

	switch o.Type {
	case TypeNil:
		return true
	case TypeInt64:
		return o.AsInt64() == other.AsInt64()
	case TypeFloat64:
		return o.AsFloat64() == other.AsFloat64()
	case TypeString:
		return o.AsString() == other.AsString()
	case TypeBool:
		return o.AsBool() == other.AsBool()
	case TypeFunc:
		// Functions are compared by identity (pointer comparison)
		return &o.Value == &other.Value
	case TypeRaw:
		// For raw types, we'll compare the underlying values
		return o.Value == other.Value
	default:
		return false
	}
}

// Add adds two Objects.
// Supports int64 + int64 -> int64,
// float64 + float64 -> float64,
// int64 + float64 (or vice versa) -> float64,
// string + string -> string.
func (o Object) Add(other Object) (Object, error) {
	// Handle numeric addition with promotion
	if o.isNumeric() && other.isNumeric() {
		if o.OfType(TypeInt64) && other.OfType(TypeInt64) {
			a, b := o.AsInt64(), other.AsInt64()
			return NewInt64Object(a + b), nil
		}

		oVal, oIsFloat := o.promoteToFloat64()
		otherVal, otherIsFloat := other.promoteToFloat64()
		if !oIsFloat || !otherIsFloat {
			return Object{}, errors.New("failed to promote numeric types for addition")
		}

		return NewFloat64Object(oVal + otherVal), nil
	}

	// Handle string concatenation
	if o.OfType(TypeString) && other.OfType(TypeString) {
		return NewStringObject(o.AsString() + other.AsString()), nil
	}

	// Unsupported types
	return Object{}, &ErrIllegalOperationOnType{0, OP_ADD, o.Type}
}

// Minus subtracts another Object from this Object.
// Supports numeric types with promotion.
func (o Object) Minus(other Object) (Object, error) {
	if !o.isNumeric() || !other.isNumeric() {
		return Object{}, &ErrIllegalOperationOnType{0, OP_MINUS, o.Type}
	}

	if o.OfType(TypeInt64) && other.OfType(TypeInt64) {
		a, b := o.AsInt64(), other.AsInt64()
		return NewInt64Object(a - b), nil
	}

	oVal, oIsFloat := o.promoteToFloat64()
	otherVal, otherIsFloat := other.promoteToFloat64()

	if !oIsFloat || !otherIsFloat {
		return Object{}, errors.New("failed to promote numeric types for subtraction")
	}
	resultVal := oVal - otherVal
	return NewFloat64Object(resultVal), nil
}

// Mul multiplies this Object by another Object.
// Supports numeric types with promotion.
func (o Object) Mul(other Object) (Object, error) {
	if !o.isNumeric() || !other.isNumeric() {
		return Object{}, &ErrIllegalOperationOnType{0, OP_MUL, o.Type}
	}

	if o.OfType(TypeInt64) && other.OfType(TypeInt64) {
		a, b := o.AsInt64(), other.AsInt64()
		return NewInt64Object(a * b), nil
	}

	oVal, oIsFloat := o.promoteToFloat64()
	otherVal, otherIsFloat := other.promoteToFloat64()

	if !oIsFloat || !otherIsFloat {
		return Object{}, errors.New("failed to promote numeric types for multiplication")
	}
	resultVal := oVal * otherVal

	return NewFloat64Object(resultVal), nil
}

// Div divides this Object by another Object.
// Supports numeric types with promotion.
// Returns ErrDivisionByZero for division by zero.
func (o Object) Div(other Object) (Object, error) {
	if !o.isNumeric() || !other.isNumeric() {
		return Object{}, &ErrIllegalOperationOnType{0, OP_DIV, o.Type}
	}

	// If both operands are int64 -> integer division
	if o.OfType(TypeInt64) && other.OfType(TypeInt64) {
		a := o.AsInt64()
		b := other.AsInt64()
		if b == 0 {
			return Object{}, &ErrDivisionByZero{-2}
		}
		return NewInt64Object(a / b), nil
	}

	// Otherwise promote to float64
	a, _ := o.promoteToFloat64()
	b, _ := other.promoteToFloat64()
	if b == 0 {
		return Object{}, &ErrDivisionByZero{-1}
	}
	return NewFloat64Object(a / b), nil
}

// Mod calculates the modulo of this Object by another Object.
// Supports int64 types only.
func (o Object) Mod(other Object) (Object, error) {
	// Modulo typically only makes sense for integers
	if !o.OfType(TypeInt64) || !other.OfType(TypeInt64) {
		// Optionally, you could promote to int64 and take the floor, but standard is int only
		return Object{}, &ErrIllegalOperationOnType{0, OP_MOD, o.Type}
	}

	a, b := o.AsInt64(), other.AsInt64()
	if b == 0 {
		return Object{}, &ErrDivisionByZero{69696}
	}

	// Use Go's % operator for modulo
	return NewInt64Object(a % b), nil
}

// AsBool converts the object's value to a bool
func (o Object) AsBool() bool {
	switch o.Type {
	case TypeBool:
		if o.Value == nil {
			return false
		}
		return o.Value.(bool)
	default:
		panic(fmt.Sprintf("AsBool: object is not of type bool, got %s", o.Type))
	}
}

// AsInt64 converts the object's value to an int64
func (o Object) AsInt64() int64 {
	switch o.Type {
	case TypeInt64:
		if o.Value == nil {
			return 0
		}
		return o.Value.(int64)
	default:
		panic(fmt.Sprintf("AsInt64: object is not of type int64, got %s", o.Type))
	}
}

// AsFloat64 converts the object's value to a float64
func (o Object) AsFloat64() float64 {
	switch o.Type {
	case TypeFloat64:
		if o.Value == nil {
			return 0.0
		}
		return o.Value.(float64)
	default:
		panic(fmt.Sprintf("AsFloat64: object is not of type float64, got %s", o.Type))
	}
}

// AsString converts the object's value to a string
func (o Object) AsString() string {
	switch o.Type {
	case TypeString:
		if o.Value == nil {
			return ""
		}
		return o.Value.(string)
	default:
		panic(fmt.Sprintf("AsString: object is not of type string, got %s", o.Type))
	}
}

// AsProgram converts the object's value to a Program
func (o Object) AsProgram() Program {
	switch o.Type {
	case TypeFunc:
		if o.Value == nil {
			panic("AsProgram: function object has nil value")
		}
		return o.Value.(Program)
	default:
		panic(fmt.Sprintf("AsProgram: object is not of type func, got %s", o.Type))
	}
}

// String prints the object according to its type
func (o Object) String() string {
	switch o.Type {
	case TypeInt64:
		return fmt.Sprintf("%d", o.AsInt64())
	case TypeFloat64:
		return fmt.Sprintf("%f", o.AsFloat64())
	case TypeString:
		return o.AsString()
	case TypeBool:
		if o.AsBool() {
			return "#t"
		} else {
			return "#f"
		}
	case TypeNil:
		return ""
	default:
		return "[can't stringify]"
	}
}

func (o Object) OfType(t ObjectType) bool {
	return o.Type == t
}

func NewNilObject() Object {
	return Object{Type: TypeNil, Value: nil}
}

func NewStringObject(s string) Object {
	return Object{Type: TypeString, Value: s}
}

func NewBooleanObject(v bool) Object {
	return Object{Type: TypeBool, Value: v}
}

func NewInt64Object(n int64) Object {
	return Object{Type: TypeInt64, Value: n}
}

func NewFloat64Object(n float64) Object {
	return Object{Type: TypeFloat64, Value: n}
}

func NewFunctionObject(p Program) Object {
	return Object{
		Type:  TypeFunc,
		Value: p,
	}
}

func NewRawObject(v any) Object {
	return Object{Type: TypeRaw, Value: v}
}
