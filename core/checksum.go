// Package core - SC32 Semantic Checksum System
//
// This file implements the SC32 (Semantic Checksum 32-bit) system for LNMP v0.3.
// Checksums prevent LLM input drift and ensure consistency.

package core

import (
	"fmt"
	"hash/crc32"
	"sort"
	"strings"
)

// SemanticChecksum computes and validates SC32 checksums
type SemanticChecksum struct{}

// Compute computes SC32 checksum for a field
// The checksum is computed from: FID + type_hint + normalized_value
func Compute(fid Fid, typeHint string, value *Value) uint32 {
	serialized := serializeForChecksum(fid, typeHint, value)
	// CRC32/ISO-HDLC (IEEE polynomial)
	return crc32.ChecksumIEEE([]byte(serialized))
}

// Validate checks if checksum matches field
func Validate(fid Fid, typeHint string, value *Value, checksum uint32) bool {
	computed := Compute(fid, typeHint, value)
	return computed == checksum
}

// FormatChecksum formats checksum as 8-character uppercase hex string
func FormatChecksum(checksum uint32) string {
	return fmt.Sprintf("%08X", checksum)
}

// ParseChecksum parses a hexadecimal checksum string
// Returns 0,false if invalid
func ParseChecksum(s string) (uint32, bool) {
	// Strip 0x prefix if present
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "0X")

	// SC32 requires exactly 8 hex digits
	if len(s) != 8 {
		return 0, false
	}

	var result uint32
	_, err := fmt.Sscanf(strings.ToUpper(s), "%08X", &result)
	if err != nil {
		return 0, false
	}
	return result, true
}

// serializeForChecksum creates canonical string for checksum computation
// Format: {fid}:{type_hint}:{normalized_value}
func serializeForChecksum(fid Fid, typeHint string, value *Value) string {
	hint := typeHint
	if hint == "" {
		hint = inferTypeHint(value)
	}
	valueStr := serializeValue(value)
	return fmt.Sprintf("%d:%s:%s", fid, hint, valueStr)
}

// inferTypeHint infers type hint from value
func inferTypeHint(value *Value) string {
	if value == nil {
		return ""
	}
	switch value.Type {
	case TypeInt:
		return "i"
	case TypeFloat:
		return "f"
	case TypeBool:
		return "b"
	case TypeString:
		return "s"
	case TypeArray:
		return "sa"
	case TypeIntArray:
		return "ia"
	case TypeFloatArray:
		return "fa"
	case TypeBoolArray:
		return "ba"
	case TypeNested:
		return "r"
	default:
		return ""
	}
}

// serializeValue serializes value to canonical string
func serializeValue(value *Value) string {
	if value == nil {
		return ""
	}

	switch value.Type {
	case TypeNull:
		return "null"

	case TypeInt:
		if i, ok := value.AsInt(); ok {
			return fmt.Sprintf("%d", i)
		}

	case TypeFloat:
		if f, ok := value.AsFloat(); ok {
			// Normalize -0.0 to 0.0
			if f == 0 {
				f = 0
			}
			return formatFloat(f)
		}

	case TypeBool:
		if b, ok := value.AsBool(); ok {
			if b {
				return "1"
			}
			return "0"
		}

	case TypeString:
		if s, ok := value.AsString(); ok {
			return s
		}

	case TypeArray:
		if arr, ok := value.AsArray(); ok {
			return strings.Join(arr, ",")
		}

	case TypeIntArray:
		if arr, ok := value.Data.([]int64); ok {
			parts := make([]string, len(arr))
			for i, v := range arr {
				parts[i] = fmt.Sprintf("%d", v)
			}
			return strings.Join(parts, ",")
		}

	case TypeFloatArray:
		if arr, ok := value.Data.([]float64); ok {
			parts := make([]string, len(arr))
			for i, v := range arr {
				if v == 0 {
					v = 0 // Normalize -0
				}
				parts[i] = formatFloat(v)
			}
			return strings.Join(parts, ",")
		}

	case TypeBoolArray:
		if arr, ok := value.Data.([]bool); ok {
			parts := make([]string, len(arr))
			for i, v := range arr {
				if v {
					parts[i] = "1"
				} else {
					parts[i] = "0"
				}
			}
			return strings.Join(parts, ",")
		}

	case TypeNested:
		if rec, ok := value.AsNested(); ok {
			return serializeNestedRecord(rec)
		}
	}

	return fmt.Sprintf("%v", value.Data)
}

// serializeNestedRecord serializes a nested record in sorted order
func serializeNestedRecord(record *Record) string {
	if record == nil || len(record.Fields) == 0 {
		return "{}"
	}

	// Sort fields by FID
	sorted := make([]Field, len(record.Fields))
	copy(sorted, record.Fields)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].FID < sorted[j].FID
	})

	parts := make([]string, len(sorted))
	for i, field := range sorted {
		hint := inferTypeHint(&field.Value)
		valStr := serializeValue(&field.Value)
		parts[i] = fmt.Sprintf("%d:%s:%s", field.FID, hint, valStr)
	}

	return "{" + strings.Join(parts, ";") + "}"
}

// formatFloat formats float with trailing zeros removed
func formatFloat(f float64) string {
	s := fmt.Sprintf("%v", f)

	// If no decimal point, return as-is
	if !strings.Contains(s, ".") {
		return s
	}

	// Remove trailing zeros after decimal
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

// TypeHint represents type annotations for values
type TypeHint string

const (
	TypeHintInt         TypeHint = "i"
	TypeHintFloat       TypeHint = "f"
	TypeHintBool        TypeHint = "b"
	TypeHintString      TypeHint = "s"
	TypeHintStringArray TypeHint = "sa"
	TypeHintIntArray    TypeHint = "ia"
	TypeHintFloatArray  TypeHint = "fa"
	TypeHintBoolArray   TypeHint = "ba"
	TypeHintRecord      TypeHint = "r"
	TypeHintRecordArray TypeHint = "ra"
	TypeHintEmbedding   TypeHint = "e"
)

// Validates returns true if value matches type hint
func (h TypeHint) Validates(value *Value) bool {
	if value == nil {
		return false
	}

	switch h {
	case TypeHintInt:
		return value.Type == TypeInt
	case TypeHintFloat:
		return value.Type == TypeFloat
	case TypeHintBool:
		return value.Type == TypeBool
	case TypeHintString:
		return value.Type == TypeString
	case TypeHintStringArray:
		return value.Type == TypeArray
	case TypeHintIntArray:
		return value.Type == TypeIntArray
	case TypeHintFloatArray:
		return value.Type == TypeFloatArray
	case TypeHintBoolArray:
		return value.Type == TypeBoolArray
	case TypeHintRecord:
		return value.Type == TypeNested
	default:
		return false
	}
}
