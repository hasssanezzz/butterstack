// parser.go
package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// operationMap maps string representations to Operation enum values.
var operationMap = map[string]Operation{
	"PUSH":  OP_PUSH,
	"POP":   OP_POP,
	"DUP":   OP_DUP,
	"SWAP":  OP_SWAP,
	"OVER":  OP_OVER,
	"ROT":   OP_ROT,
	"ADD":   OP_ADD,
	"MINUS": OP_MINUS,
	"MOD":   OP_MOD,
	"MUL":   OP_MUL,
	"LT":    OP_LT,
	"GT":    OP_GT,
	"LTE":   OP_LTE,
	"GTE":   OP_GTE,
	"NE":    OP_NE,
	"EQ":    OP_EQ,
	"JMP":   OP_JMP,
	"JZ":    OP_JZ,
	"LOAD":  OP_LOAD,
	"STORE": OP_STORE,
	"PRINT": OP_PRINT,
	"CALL":  OP_CALL,
	"GOTO":  OP_GOTO,
	"RET":   OP_RET,
	"HALT":  OP_HALT,
}

type NumberedLine struct {
	text   string
	number int
}

func parseProgram(lines []string) (Program, error) {
	program := make(Program, 0, 1000)
	labels := map[string]int{}
	lineNum := 0

	processedLines := make([]NumberedLine, 0, 1000)

	for i, line := range lines {
		// remove comments
		commentStart := strings.Index(line, ";")
		if commentStart != -1 {
			line = line[:commentStart]
		}

		// remove whitespace
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// check if line is a label
		if line[len(line)-1] == ':' {
			labels[line[:len(line)-1]] = lineNum
			continue
		}

		lineNum++
		processedLines = append(processedLines, NumberedLine{line, i + 1})
	}

	fmt.Println("Labels:", labels)

	for _, line := range processedLines {
		operation, object, err := tokenizeLine(line, labels)
		if err != nil {
			return nil, err
		}
		program = append(program, Instruction{operation, object, line.number})
	}

	return program, nil
}

func tokenizeLine(line NumberedLine, labels map[string]int) (Operation, Object, error) {
	parts := strings.SplitN(line.text, " ", 2)

	if len(parts) == 1 {
		return stringToOperation(parts[0]), Object{}, nil
	} else if len(parts) == 2 {
		if _, ok := operationMap[parts[0]]; !ok {
			return -1, Object{}, fmt.Errorf("line %d: unkown operation %q", line.number, parts[0])
		}

		command := stringToOperation(parts[0])
		operand := parts[1]

		if unicode.IsDigit(rune(operand[0])) {
			res, err := parseNumber(operand)
			if err != nil {
				return -1, Object{}, fmt.Errorf("failed to parse number at line %d: %w", line.number, err)
			}

			if n, ok := res.(int); ok {
				return command, Object{TYPE_INT32, []byte{
					byte(n),
					byte(n >> 8),
					byte(n >> 16),
					byte(n >> 24),
				}}, nil
			}

			if n, ok := res.(float64); ok {
				return command, Object{TYPE_FLOAT64, binary.LittleEndian.AppendUint64(nil, math.Float64bits(n))}, nil
			}

			return -1, Object{}, fmt.Errorf("failed to parse number %q at line %d", line, line.number)
		}

		if operand[0] == '"' {
			str, err := parseString(operand)
			if err != nil {
				panic(err)
			}
			return command, Object{TYPE_STRING, []byte(str)}, nil
		}

		// if operand is not a number and not a string, then it must be a label
		if n, ok := labels[operand]; ok {
			return command, Object{TYPE_INT32, []byte{
				byte(n),
				byte(n >> 8),
				byte(n >> 16),
				byte(n >> 24),
			}}, nil
		}

		return -1, Object{}, fmt.Errorf("unknown label %q at line %d", operand, line.number)

	}
	return -1, Object{}, fmt.Errorf("too many arguments %q at line %d", line, line.number)
}

func stringToOperation(cmd string) Operation {
	if op, ok := operationMap[cmd]; ok {
		return op
	}
	return -1
}

func operationToString(o Operation) string {
	for str, op := range operationMap {
		if op == o {
			return str
		}
	}
	println(o)
	panic("unkown operation")
}

func parseNumber(input string) (any, error) {
	if input == "" {
		return nil, fmt.Errorf("empty string")
	}

	if i, err := strconv.Atoi(input); err == nil {
		return i, nil
	}

	if f, err := strconv.ParseFloat(input, 64); err == nil {
		return f, nil
	}

	return nil, fmt.Errorf("invalid number: %s", input)
}

func parseString(str string) (string, error) {
	if len(str) < 2 || str[0] != '"' || str[len(str)-1] != '"' {
		return "", fmt.Errorf("invalid string literal: must be enclosed in double quotes")
	}

	// Strip the outer quotes
	str = str[1 : len(str)-1]
	var result []rune

	for i := 0; i < len(str); i++ {
		if str[i] == '\\' {
			if i+1 >= len(str) {
				return "", fmt.Errorf("incomplete escape sequence at end of string")
			}
			next := str[i+1]
			i++ // skip the next byte

			switch next {
			case 'n':
				result = append(result, '\n')
			case 'r':
				result = append(result, '\r')
			case 't':
				result = append(result, '\t')
			case 'b':
				result = append(result, '\b')
			case 'f':
				result = append(result, '\f')
			case '"':
				result = append(result, '"')
			case '\\':
				result = append(result, '\\')
			case 'u': // \uXXXX - Unicode code point (4 hex digits)
				if i+5 >= len(str) {
					return "", fmt.Errorf("incomplete \\u escape sequence")
				}
				code, err := strconv.ParseUint(str[i+2:i+6], 16, 32)
				if err != nil {
					return "", fmt.Errorf("invalid \\u escape sequence: %s", str[i+2:i+6])
				}
				r := rune(code)
				if !utf8.ValidRune(r) {
					return "", fmt.Errorf("invalid Unicode code point: \\u%s", str[i+2:i+6])
				}
				result = append(result, r)
				i += 4 // skip the 4 hex digits
			case 'U': // \UXXXXXXXX - Unicode code point (8 hex digits)
				if i+9 >= len(str) {
					return "", fmt.Errorf("incomplete \\U escape sequence")
				}
				code, err := strconv.ParseUint(str[i+2:i+10], 16, 32)
				if err != nil {
					return "", fmt.Errorf("invalid \\U escape sequence: %s", str[i+2:i+10])
				}
				r := rune(code)
				if !utf8.ValidRune(r) {
					return "", fmt.Errorf("invalid Unicode code point: \\U%s", str[i+2:i+10])
				}
				result = append(result, r)
				i += 8 // skip the 8 hex digits
			default:
				return "", fmt.Errorf("unknown escape sequence: \\%c", next)
			}
		} else {
			// Regular character, decode UTF-8 rune
			r, size := utf8.DecodeRuneInString(str[i:])
			result = append(result, r)
			i += size - 1 // +1 from loop, so subtract 1
		}
	}

	return string(result), nil
}
