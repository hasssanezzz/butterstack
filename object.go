package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

const (
	TYPE_NIL ObjectType = iota
	TYPE_INT32
	TYPE_FLOAT64
	TYPE_STRING
	TYPE_BOOL
	TYPE_RAW
)

type Object struct {
	Type  ObjectType
	Bytes []byte
}

func (o Object) GreaterThan(other Object) (bool, error) {
	if o.Type != other.Type {
		return false, ErrTypeMismatch
	}

	switch o.Type {
	case TYPE_BOOL:
		return false, nil
	case TYPE_INT32:
		var (
			a   int32
			b   int32
			err error
		)
		if a, err = o.AsInt32(); err != nil {
			return false, err
		}
		if b, err = other.AsInt32(); err != nil {
			return false, err
		}
		return a > b, nil
	case TYPE_FLOAT64:
		var (
			a   float64
			b   float64
			err error
		)
		if a, err = o.AsFloat64(); err != nil {
			return false, err
		}
		if b, err = other.AsFloat64(); err != nil {
			return false, err
		}
		return a > b, nil
	case TYPE_STRING:
		return o.AsString() > other.String(), nil
	case TYPE_RAW:
		panic("unimplemeneted")
	}

	return true, nil
}

func (o Object) Mod(other Object) (Object, error) {
	if o.Type != TYPE_INT32 || other.Type != TYPE_INT32 {
		return Object{}, ErrInvalidOperation
	}

	var (
		a   int32
		b   int32
		err error
	)
	if a, err = o.AsInt32(); err != nil {
		return Object{}, err
	}
	if b, err = other.AsInt32(); err != nil {
		return Object{}, err
	}

	return Object{TYPE_INT32, binary.LittleEndian.AppendUint32(nil, uint32(a%b))}, nil // FIXME
}

// AsInt32 converts the object's bytes to an int32
func (o Object) AsBool() (bool, error) {
	if len(o.Bytes) != 1 {
		return false, errors.New("AsBool: expected 1 byte")
	}
	return o.Bytes[0] > 0, nil
}

// AsInt32 converts the object's bytes to an int32
func (o Object) AsInt32() (int32, error) {
	if len(o.Bytes) != 4 {
		return 0, errors.New("AsInt32: expected 4 bytes")
	}
	return int32(binary.LittleEndian.Uint32(o.Bytes)), nil
}

// AsUint32 converts the object's bytes to a uint32
func (o Object) AsUint32() (uint32, error) {
	if len(o.Bytes) != 4 {
		return 0, errors.New("AsUint32: expected 4 bytes")
	}
	return binary.LittleEndian.Uint32(o.Bytes), nil
}

// AsFloat64 converts the object's bytes to a float64
func (o Object) AsFloat64() (float64, error) {
	if len(o.Bytes) != 8 {
		return 0, errors.New("AsFloat64: expected 8 bytes")
	}
	bits := binary.LittleEndian.Uint64(o.Bytes)
	return math.Float64frombits(bits), nil
}

// AsString converts the object's bytes to a string
func (o Object) AsString() string {
	return string(o.Bytes)
}

// AsString prints the object according to its type
func (o Object) String() string {
	switch o.Type {
	case TYPE_INT32:
		number, _ := o.AsInt32()
		return fmt.Sprintf("%d", number)
	case TYPE_FLOAT64:
		number, _ := o.AsFloat64()
		return fmt.Sprintf("%f", number)
	case TYPE_STRING:
		return o.AsString()
	case TYPE_BOOL:
		val, _ := o.AsBool()
		if val {
			return "#t"
		} else {
			return "#f"
		}
	case TYPE_NIL:
		return ""
	default:
		return "[can't stringify]"
	}
}
