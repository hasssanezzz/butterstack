package parser

import (
	"fmt"
	"strings"
)

const (
	IntAtomType AtomType = iota
	FloatAtomType
	StringAtomType
	SymbolAtomType
	BooleanAtomType
)

type AtomType int16

type NodePosition int

// Node interface as requested
type Node interface {
	String() string
	Position() NodePosition
}

// SymbolAtom represents a symbol
type SymbolAtom struct {
	Value string
	Pos   NodePosition
}

func (a SymbolAtom) String() string {
	return a.Value
}

func (a SymbolAtom) Position() NodePosition {
	return a.Pos
}

// IntAtom
type IntAtom struct {
	Value int64
	Pos   NodePosition
}

func (a IntAtom) String() string {
	return fmt.Sprintf("%d", a.Value)
}

func (a IntAtom) Position() NodePosition {
	return a.Pos
}

// FloatAtom
type FloatAtom struct {
	Value float64
	Pos   NodePosition
}

func (a FloatAtom) String() string {
	return fmt.Sprintf("%f", a.Value)
}

func (a FloatAtom) Position() NodePosition {
	return a.Pos
}

// StringAtom
type StringAtom struct {
	Value string
	Pos   NodePosition
}

func (a StringAtom) String() string {
	return a.Value
}

func (a StringAtom) Position() NodePosition {
	return a.Pos
}

// BooleanAtom
type BooleanAtom struct {
	Value bool
	Pos   NodePosition
}

func (a BooleanAtom) String() string {
	if a.Value {
		return "#true"
	} else {
		return "#false"
	}
}

func (a BooleanAtom) Position() NodePosition {
	return a.Pos
}

// List represents a parenthesized list of Nodes
type List struct {
	Elements []Node
	Pos      NodePosition
}

func (l List) String() string {
	if len(l.Elements) == 0 {
		return "()"
	}
	var sb strings.Builder
	sb.WriteRune('(')
	for i, elem := range l.Elements {
		if i > 0 {
			sb.WriteRune(' ')
		}
		sb.WriteString(elem.String())
	}
	sb.WriteRune(')')
	return sb.String()
}

func (l List) Position() NodePosition {
	return l.Pos
}
