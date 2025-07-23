package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

const (
	TYPE_RAW ObjectType = iota
	TYPE_INT32
	TYPE_FLOAT46
	TYPE_STRING
)

type Object struct {
	Type  ObjectType
	Bytes []byte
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
	case TYPE_FLOAT46:
		number, _ := o.AsFloat64()
		return fmt.Sprintf("%f", number)
	case TYPE_STRING:
		return o.AsString()
	default:
		return "[can't stringify]"
	}
}
