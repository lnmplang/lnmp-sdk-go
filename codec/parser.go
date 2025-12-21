// Package codec provides parsing and encoding for LNMP text and binary formats.
//
// This package corresponds to lnmp-codec in Rust.
package codec

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

// Parser parses LNMP text format into Records
type Parser struct {
	input  string
	pos    int
	length int
}

// NewParser creates a new Parser for the given input
func NewParser(input string) *Parser {
	return &Parser{
		input:  input,
		pos:    0,
		length: len(input),
	}
}

// Parse parses the input and returns a Record
func (p *Parser) Parse() (*core.Record, error) {
	record := core.NewRecord()

	for p.pos < p.length {
		p.skipWhitespace()
		if p.pos >= p.length {
			break
		}

		// Skip comments
		if p.peek() == '#' {
			p.skipLine()
			continue
		}

		// Parse field
		field, err := p.parseField()
		if err != nil {
			return nil, err
		}
		record.AddField(field)

		// Skip separator
		p.skipWhitespace()
		if p.pos < p.length {
			ch := p.peek()
			if ch == ';' || ch == '\n' {
				p.advance()
			}
		}
	}

	return record, nil
}

// parseField parses a single field (F<id>[:<hint>]=<value>[#<checksum>])
func (p *Parser) parseField() (core.Field, error) {
	// Expect 'F'
	if p.peek() != 'F' {
		return core.Field{}, fmt.Errorf("expected 'F' at position %d, got '%c'", p.pos, p.peek())
	}
	p.advance()

	// Parse FID
	fid, err := p.parseNumber()
	if err != nil {
		return core.Field{}, fmt.Errorf("invalid FID: %w", err)
	}

	// Optional type hint
	var typeHint *string
	if p.peek() == ':' {
		p.advance()
		hint := p.parseTypeHint()
		typeHint = &hint
	}

	// Expect '='
	if p.peek() != '=' {
		return core.Field{}, fmt.Errorf("expected '=' at position %d", p.pos)
	}
	p.advance()

	// Parse value
	value, err := p.parseValue()
	if err != nil {
		return core.Field{}, fmt.Errorf("invalid value: %w", err)
	}

	// Optional checksum
	var checksum *string
	if p.peek() == '#' {
		p.advance()
		cs := p.parseHex()
		checksum = &cs
	}

	return core.Field{
		FID:      core.Fid(fid),
		Value:    value,
		TypeHint: typeHint,
		Checksum: checksum,
	}, nil
}

// parseValue parses a value based on its syntax
func (p *Parser) parseValue() (core.Value, error) {
	ch := p.peek()

	switch {
	case ch == '"':
		return p.parseQuotedString()
	case ch == '[':
		return p.parseArray()
	case ch == '{':
		return p.parseNestedRecord()
	case ch == '-' || unicode.IsDigit(rune(ch)):
		return p.parseNumeric()
	default:
		return p.parseUnquotedString()
	}
}

// parseQuotedString parses a quoted string value
func (p *Parser) parseQuotedString() (core.Value, error) {
	if p.peek() != '"' {
		return core.Value{}, fmt.Errorf("expected '\"' at position %d", p.pos)
	}
	p.advance()

	var sb strings.Builder
	for p.pos < p.length {
		ch := p.peek()
		if ch == '"' {
			p.advance()
			return core.NewStringValue(sb.String()), nil
		}
		if ch == '\\' {
			p.advance()
			if p.pos >= p.length {
				return core.Value{}, fmt.Errorf("unexpected end of input after escape")
			}
			escaped := p.peek()
			p.advance()
			switch escaped {
			case 'n':
				sb.WriteByte('\n')
			case 'r':
				sb.WriteByte('\r')
			case 't':
				sb.WriteByte('\t')
			case '\\':
				sb.WriteByte('\\')
			case '"':
				sb.WriteByte('"')
			default:
				sb.WriteByte(escaped)
			}
		} else {
			sb.WriteByte(ch)
			p.advance()
		}
	}
	return core.Value{}, fmt.Errorf("unterminated string")
}

// parseUnquotedString parses an unquoted string value
func (p *Parser) parseUnquotedString() (core.Value, error) {
	start := p.pos
	for p.pos < p.length {
		ch := p.peek()
		if ch == ';' || ch == '\n' || ch == '#' || ch == '}' || ch == ']' {
			break
		}
		p.advance()
	}
	str := strings.TrimSpace(p.input[start:p.pos])

	// Check for boolean
	if str == "1" || strings.EqualFold(str, "true") {
		return core.NewBoolValue(true), nil
	}
	if str == "0" || strings.EqualFold(str, "false") {
		return core.NewBoolValue(false), nil
	}

	return core.NewStringValue(str), nil
}

// parseNumeric parses an integer or float value
func (p *Parser) parseNumeric() (core.Value, error) {
	start := p.pos

	// Handle negative sign
	if p.peek() == '-' {
		p.advance()
	}

	// Parse digits
	hasDecimal := false
	for p.pos < p.length {
		ch := p.peek()
		if ch == '.' {
			if hasDecimal {
				break
			}
			hasDecimal = true
			p.advance()
		} else if unicode.IsDigit(rune(ch)) {
			p.advance()
		} else {
			break
		}
	}

	numStr := p.input[start:p.pos]

	if hasDecimal {
		f, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return core.Value{}, err
		}
		return core.NewFloatValue(f), nil
	}

	// Check if it's a boolean (1 or 0)
	if numStr == "1" {
		return core.NewBoolValue(true), nil
	}
	if numStr == "0" {
		return core.NewBoolValue(false), nil
	}

	i, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		return core.Value{}, err
	}
	return core.NewIntValue(i), nil
}

// parseArray parses an array value
func (p *Parser) parseArray() (core.Value, error) {
	if p.peek() != '[' {
		return core.Value{}, fmt.Errorf("expected '[' at position %d", p.pos)
	}
	p.advance()
	p.skipWhitespace()

	// Check for record array
	if p.peek() == '{' {
		return p.parseRecordArray()
	}

	// String array
	var items []string
	for p.pos < p.length {
		p.skipWhitespace()
		if p.peek() == ']' {
			p.advance()
			return core.NewArrayValue(items), nil
		}

		// Parse item
		var item string
		if p.peek() == '"' {
			val, err := p.parseQuotedString()
			if err != nil {
				return core.Value{}, err
			}
			item, _ = val.AsString()
		} else {
			start := p.pos
			for p.pos < p.length {
				ch := p.peek()
				if ch == ',' || ch == ']' {
					break
				}
				p.advance()
			}
			item = strings.TrimSpace(p.input[start:p.pos])
		}
		items = append(items, item)

		p.skipWhitespace()
		if p.peek() == ',' {
			p.advance()
		}
	}

	return core.Value{}, fmt.Errorf("unterminated array")
}

// parseRecordArray parses an array of nested records
func (p *Parser) parseRecordArray() (core.Value, error) {
	var records []*core.Record
	for p.pos < p.length {
		p.skipWhitespace()
		if p.peek() == ']' {
			p.advance()
			// Return as array of nested records
			return core.Value{Type: core.TypeArray, Data: records}, nil
		}

		if p.peek() == '{' {
			val, err := p.parseNestedRecord()
			if err != nil {
				return core.Value{}, err
			}
			rec, _ := val.AsNested()
			records = append(records, rec)
		}

		p.skipWhitespace()
		if p.peek() == ',' {
			p.advance()
		}
	}

	return core.Value{}, fmt.Errorf("unterminated record array")
}

// parseNestedRecord parses a nested record
func (p *Parser) parseNestedRecord() (core.Value, error) {
	if p.peek() != '{' {
		return core.Value{}, fmt.Errorf("expected '{' at position %d", p.pos)
	}
	p.advance()

	record := core.NewRecord()
	for p.pos < p.length {
		p.skipWhitespace()
		if p.peek() == '}' {
			p.advance()
			return core.NewNestedValue(record), nil
		}

		field, err := p.parseField()
		if err != nil {
			return core.Value{}, err
		}
		record.AddField(field)

		p.skipWhitespace()
		if p.peek() == ';' {
			p.advance()
		}
	}

	return core.Value{}, fmt.Errorf("unterminated nested record")
}

// Helper methods
func (p *Parser) peek() byte {
	if p.pos >= p.length {
		return 0
	}
	return p.input[p.pos]
}

func (p *Parser) advance() {
	p.pos++
}

func (p *Parser) skipWhitespace() {
	for p.pos < p.length {
		ch := p.peek()
		if ch != ' ' && ch != '\t' && ch != '\r' {
			break
		}
		p.advance()
	}
}

func (p *Parser) skipLine() {
	for p.pos < p.length && p.peek() != '\n' {
		p.advance()
	}
	if p.pos < p.length {
		p.advance()
	}
}

func (p *Parser) parseNumber() (int64, error) {
	start := p.pos
	for p.pos < p.length && unicode.IsDigit(rune(p.peek())) {
		p.advance()
	}
	if start == p.pos {
		return 0, fmt.Errorf("expected number at position %d", p.pos)
	}
	return strconv.ParseInt(p.input[start:p.pos], 10, 64)
}

func (p *Parser) parseTypeHint() string {
	start := p.pos
	for p.pos < p.length {
		ch := p.peek()
		if ch == '=' {
			break
		}
		p.advance()
	}
	return p.input[start:p.pos]
}

func (p *Parser) parseHex() string {
	start := p.pos
	for p.pos < p.length {
		ch := p.peek()
		if !((ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'F') || (ch >= 'a' && ch <= 'f')) {
			break
		}
		p.advance()
	}
	return p.input[start:p.pos]
}

// Parse is a convenience function to parse LNMP text
func Parse(input string) (*core.Record, error) {
	return NewParser(input).Parse()
}
