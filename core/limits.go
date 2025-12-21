// Package core - Structural limits for validating LNMP records
//
// These limits constrain untrusted inputs before parsing/encoding.

package core

import "fmt"

// StructuralError represents limit violations
type StructuralError struct {
	Kind    string
	Max     int
	Seen    int
	Message string
}

func (e *StructuralError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("%s exceeded (max=%d, saw=%d)", e.Kind, e.Max, e.Seen)
}

// Error constructors
func errMaxDepth(max, seen int) *StructuralError {
	return &StructuralError{Kind: "max depth", Max: max, Seen: seen}
}

func errMaxFields(max, seen int) *StructuralError {
	return &StructuralError{Kind: "max fields", Max: max, Seen: seen}
}

func errMaxStringLen(max, seen int) *StructuralError {
	return &StructuralError{Kind: "max string length", Max: max, Seen: seen}
}

func errMaxArrayLen(max, seen int) *StructuralError {
	return &StructuralError{Kind: "max array length", Max: max, Seen: seen}
}

// StructuralLimits configures validation limits
type StructuralLimits struct {
	// MaxDepth: maximum nesting depth (root = 0)
	MaxDepth int

	// MaxFields: maximum total fields (including nested)
	MaxFields int

	// MaxStringLen: maximum string length in bytes
	MaxStringLen int

	// MaxArrayItems: maximum array item count
	MaxArrayItems int
}

// DefaultLimits returns reasonable defaults
func DefaultLimits() *StructuralLimits {
	return &StructuralLimits{
		MaxDepth:      32,
		MaxFields:     4096,
		MaxStringLen:  16 * 1024,
		MaxArrayItems: 1024,
	}
}

// StrictLimits returns strict limits for LLM use
func StrictLimits() *StructuralLimits {
	return &StructuralLimits{
		MaxDepth:      8,
		MaxFields:     256,
		MaxStringLen:  4 * 1024,
		MaxArrayItems: 128,
	}
}

// ValidateRecord validates a record against limits
func (l *StructuralLimits) ValidateRecord(record *Record) error {
	if record == nil {
		return nil
	}
	fieldCount := 0
	return l.validateFields(record.Fields, 0, &fieldCount)
}

func (l *StructuralLimits) validateFields(fields []Field, depth int, fieldCount *int) error {
	if depth > l.MaxDepth {
		return errMaxDepth(l.MaxDepth, depth)
	}

	for _, field := range fields {
		*fieldCount++
		if *fieldCount > l.MaxFields {
			return errMaxFields(l.MaxFields, *fieldCount)
		}
		if err := l.validateValue(&field.Value, depth+1, fieldCount); err != nil {
			return err
		}
	}

	return nil
}

func (l *StructuralLimits) validateValue(value *Value, depth int, fieldCount *int) error {
	switch value.Type {
	case TypeString:
		if s, ok := value.AsString(); ok && len(s) > l.MaxStringLen {
			return errMaxStringLen(l.MaxStringLen, len(s))
		}

	case TypeArray:
		if arr, ok := value.AsArray(); ok {
			if len(arr) > l.MaxArrayItems {
				return errMaxArrayLen(l.MaxArrayItems, len(arr))
			}
			for _, s := range arr {
				if len(s) > l.MaxStringLen {
					return errMaxStringLen(l.MaxStringLen, len(s))
				}
			}
		}

	case TypeIntArray:
		if arr, ok := value.Data.([]int64); ok && len(arr) > l.MaxArrayItems {
			return errMaxArrayLen(l.MaxArrayItems, len(arr))
		}

	case TypeFloatArray:
		if arr, ok := value.Data.([]float64); ok && len(arr) > l.MaxArrayItems {
			return errMaxArrayLen(l.MaxArrayItems, len(arr))
		}

	case TypeBoolArray:
		if arr, ok := value.Data.([]bool); ok && len(arr) > l.MaxArrayItems {
			return errMaxArrayLen(l.MaxArrayItems, len(arr))
		}

	case TypeNested:
		if nested, ok := value.AsNested(); ok {
			return l.validateFields(nested.Fields, depth, fieldCount)
		}
	}

	return nil
}

// ValidateLimits is shorthand for DefaultLimits().ValidateRecord(record)
func ValidateLimits(record *Record) error {
	return DefaultLimits().ValidateRecord(record)
}
