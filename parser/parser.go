package parser

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Parser for S-expressions
type Parser struct {
	lexer *Lexer
	token Token
}

func NewParser(input string) *Parser {
	lexer := NewLexer(input)
	parser := &Parser{lexer: lexer}
	parser.nextToken()
	return parser
}

func (p *Parser) nextToken() {
	p.token = p.lexer.NextToken()
}

func (p *Parser) Parse() (Node, error) {
	node, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	// Ensure we consume all input (except trailing whitespace)
	p.lexer.skipWhitespace()
	if p.token.Type != TokenEOF {
		return nil, fmt.Errorf("unexpected token at position %d: %s", p.token.Pos, p.token.Value)
	}

	return node, nil
}

func (p *Parser) parseExpression() (Node, error) {
	switch p.token.Type {
	case TokenLParen:
		return p.parseList()
	case TokenSymbol:
		atom := SymbolAtom{Value: p.token.Value, Pos: NodePosition(p.token.Pos)}
		p.nextToken()
		return atom, nil
	case TokenNumber:
		// Check if it's zero and parse as int64 because golang considers 0 a float
		if strings.TrimSpace(p.token.Value) == "0" {
			atom := IntAtom{Pos: NodePosition(p.token.Pos)}
			p.nextToken()
			return atom, nil
		}

		// Check if it's an integer
		if v, err := strconv.Atoi(p.token.Value); err == nil {
			atom := IntAtom{Value: int64(v), Pos: NodePosition(p.token.Pos)}
			p.nextToken()
			return atom, nil
		}
		// Check if it's a float
		if v, err := strconv.ParseFloat(p.token.Value, 64); err == nil {
			atom := FloatAtom{Value: v, Pos: NodePosition(p.token.Pos)}
			p.nextToken()
			return atom, nil
		}
		return nil, fmt.Errorf("%d unexpected token: %s", p.token.Pos, p.token.Value)
	case TokenString:
		atom := StringAtom{Value: p.token.Value, Pos: NodePosition(p.token.Pos)}
		p.nextToken()
		return atom, nil
	case TokenEOF:
		return nil, errors.New("unexpected end of input")
	default:
		return nil, fmt.Errorf("unexpected token: %s", p.token.Value)
	}
}

func (p *Parser) parseList() (Node, error) {
	if p.token.Type != TokenLParen {
		return nil, errors.New("expected '('")
	}
	p.nextToken() // consume '('

	var elements []Node

	for p.token.Type != TokenRParen && p.token.Type != TokenEOF {
		elem, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		elements = append(elements, elem)
	}

	if p.token.Type != TokenRParen {
		return nil, errors.New("expected ')'")
	}
	p.nextToken() // consume ')'

	return List{Elements: elements}, nil
}

// Convenience function
func ParseSExpression(input string) (Node, error) {
	parser := NewParser(input)
	return parser.Parse()
}

// ParseMultipleExpressions parses multiple top-level expressions
func ParseMultipleExpressions(input string) ([]Node, error) {
	parser := NewParser(input)
	var expressions []Node

	for parser.token.Type != TokenEOF {
		// Skip whitespace between expressions
		parser.lexer.skipWhitespace()
		if parser.token.Type == TokenEOF {
			break
		}

		node, err := parser.parseExpression()
		if err != nil {
			return nil, err
		}
		expressions = append(expressions, node)
	}

	return expressions, nil
}
