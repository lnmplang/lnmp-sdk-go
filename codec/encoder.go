package codec

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

// EncoderConfig configures the encoder behavior
type EncoderConfig struct {
	Canonical        bool // Sort fields by FID
	IncludeTypeHints bool // Include type hints (:i, :s, etc.)
	IncludeChecksums bool // Include SC32 checksums
	Inline           bool // Use semicolon separator instead of newlines
}

// DefaultEncoderConfig returns the default encoder configuration
func DefaultEncoderConfig() EncoderConfig {
	return EncoderConfig{
		Canonical:        true,
		IncludeTypeHints: false,
		IncludeChecksums: false,
		Inline:           false,
	}
}

// Encoder encodes Records to LNMP text format
type Encoder struct {
	config EncoderConfig
}

// NewEncoder creates a new Encoder with default configuration
func NewEncoder() *Encoder {
	return &Encoder{config: DefaultEncoderConfig()}
}

// NewEncoderWithConfig creates a new Encoder with the given configuration
func NewEncoderWithConfig(config EncoderConfig) *Encoder {
	return &Encoder{config: config}
}

// Encode encodes a Record to LNMP text format
func (e *Encoder) Encode(record *core.Record) string {
	if record == nil || len(record.Fields) == 0 {
		return ""
	}

	fields := record.Fields
	if e.config.Canonical {
		// Sort by FID
		sorted := make([]core.Field, len(fields))
		copy(sorted, fields)
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].FID < sorted[j].FID
		})
		fields = sorted
	}

	var parts []string
	for _, field := range fields {
		parts = append(parts, e.encodeField(&field))
	}

	if e.config.Inline {
		return strings.Join(parts, ";")
	}
	return strings.Join(parts, "\n")
}

// EncodeInline encodes a Record to inline LNMP format (semicolon-separated)
func (e *Encoder) EncodeInline(record *core.Record) string {
	oldInline := e.config.Inline
	e.config.Inline = true
	result := e.Encode(record)
	e.config.Inline = oldInline
	return result
}

// encodeField encodes a single field
func (e *Encoder) encodeField(field *core.Field) string {
	var sb strings.Builder

	// F<id>
	sb.WriteString("F")
	sb.WriteString(strconv.FormatUint(uint64(field.FID), 10))

	// Optional type hint
	if e.config.IncludeTypeHints {
		hint := e.getTypeHint(&field.Value)
		if hint != "" {
			sb.WriteString(":")
			sb.WriteString(hint)
		}
	} else if field.TypeHint != nil {
		sb.WriteString(":")
		sb.WriteString(*field.TypeHint)
	}

	// =
	sb.WriteString("=")

	// Value
	sb.WriteString(e.encodeValue(&field.Value))

	// Optional checksum
	if e.config.IncludeChecksums && field.Checksum != nil {
		sb.WriteString("#")
		sb.WriteString(*field.Checksum)
	}

	return sb.String()
}

// encodeValue encodes a value
func (e *Encoder) encodeValue(value *core.Value) string {
	switch value.Type {
	case core.TypeNull:
		return "null"
	case core.TypeBool:
		if b, ok := value.AsBool(); ok {
			if b {
				return "1"
			}
			return "0"
		}
	case core.TypeInt:
		if i, ok := value.AsInt(); ok {
			return strconv.FormatInt(i, 10)
		}
	case core.TypeFloat:
		if f, ok := value.AsFloat(); ok {
			return strconv.FormatFloat(f, 'f', -1, 64)
		}
	case core.TypeString:
		if s, ok := value.AsString(); ok {
			return e.encodeString(s)
		}
	case core.TypeArray:
		if arr, ok := value.AsArray(); ok {
			return e.encodeStringArray(arr)
		}
		// Check for record array
		if records, ok := value.Data.([]*core.Record); ok {
			return e.encodeRecordArray(records)
		}
	case core.TypeNested:
		if rec, ok := value.AsNested(); ok {
			return e.encodeNestedRecord(rec)
		}
	case core.TypeIntArray:
		if arr, ok := value.Data.([]int64); ok {
			return e.encodeIntArray(arr)
		}
	case core.TypeFloatArray:
		if arr, ok := value.Data.([]float64); ok {
			return e.encodeFloatArray(arr)
		}
	}
	return fmt.Sprintf("%v", value.Data)
}

// encodeString encodes a string, quoting if necessary
func (e *Encoder) encodeString(s string) string {
	// Check if quoting is needed
	needsQuote := false
	for _, ch := range s {
		if ch == ' ' || ch == ';' || ch == '\n' || ch == '"' || ch == '\\' || ch == '#' {
			needsQuote = true
			break
		}
	}

	if !needsQuote && len(s) > 0 {
		return s
	}

	// Quote and escape
	var sb strings.Builder
	sb.WriteByte('"')
	for _, ch := range s {
		switch ch {
		case '"':
			sb.WriteString("\\\"")
		case '\\':
			sb.WriteString("\\\\")
		case '\n':
			sb.WriteString("\\n")
		case '\r':
			sb.WriteString("\\r")
		case '\t':
			sb.WriteString("\\t")
		default:
			sb.WriteRune(ch)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

// encodeStringArray encodes a string array
func (e *Encoder) encodeStringArray(arr []string) string {
	var sb strings.Builder
	sb.WriteByte('[')
	for i, s := range arr {
		if i > 0 {
			sb.WriteByte(',')
		}
		// Always quote array elements for clarity
		sb.WriteByte('"')
		for _, ch := range s {
			switch ch {
			case '"':
				sb.WriteString("\\\"")
			case '\\':
				sb.WriteString("\\\\")
			default:
				sb.WriteRune(ch)
			}
		}
		sb.WriteByte('"')
	}
	sb.WriteByte(']')
	return sb.String()
}

// encodeIntArray encodes an integer array
func (e *Encoder) encodeIntArray(arr []int64) string {
	var sb strings.Builder
	sb.WriteByte('[')
	for i, v := range arr {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.FormatInt(v, 10))
	}
	sb.WriteByte(']')
	return sb.String()
}

// encodeFloatArray encodes a float array
func (e *Encoder) encodeFloatArray(arr []float64) string {
	var sb strings.Builder
	sb.WriteByte('[')
	for i, v := range arr {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
	}
	sb.WriteByte(']')
	return sb.String()
}

// encodeRecordArray encodes an array of records
func (e *Encoder) encodeRecordArray(records []*core.Record) string {
	var sb strings.Builder
	sb.WriteByte('[')
	for i, rec := range records {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(e.encodeNestedRecord(rec))
	}
	sb.WriteByte(']')
	return sb.String()
}

// encodeNestedRecord encodes a nested record
func (e *Encoder) encodeNestedRecord(record *core.Record) string {
	if record == nil {
		return "{}"
	}

	// Use inline format for nested records
	oldInline := e.config.Inline
	e.config.Inline = true
	inner := e.Encode(record)
	e.config.Inline = oldInline

	return "{" + inner + "}"
}

// getTypeHint returns the type hint for a value
func (e *Encoder) getTypeHint(value *core.Value) string {
	switch value.Type {
	case core.TypeBool:
		return "b"
	case core.TypeInt:
		return "i"
	case core.TypeFloat:
		return "f"
	case core.TypeString:
		return "s"
	case core.TypeArray:
		return "sa"
	case core.TypeIntArray:
		return "ia"
	case core.TypeFloatArray:
		return "fa"
	case core.TypeBoolArray:
		return "ba"
	default:
		return ""
	}
}

// Encode is a convenience function to encode a Record to canonical LNMP text
func Encode(record *core.Record) string {
	return NewEncoder().Encode(record)
}

// EncodeInline is a convenience function to encode a Record to inline LNMP text
func EncodeInline(record *core.Record) string {
	return NewEncoder().EncodeInline(record)
}
