// Package envelope - Error types (matches error.rs)
package envelope

import "fmt"

// EnvelopeError represents envelope operation errors
type EnvelopeError struct {
	Type    EnvelopeErrorType
	Message string
	Offset  int
	Context string
}

// EnvelopeErrorType defines error categories
type EnvelopeErrorType int

const (
	// ErrInvalidTlvType - invalid TLV type code
	ErrInvalidTlvType EnvelopeErrorType = iota
	// ErrInvalidTlvLength - invalid TLV length
	ErrInvalidTlvLength
	// ErrUnexpectedEof - unexpected end of data
	ErrUnexpectedEof
	// ErrInvalidUtf8 - invalid UTF-8 in string field
	ErrInvalidUtf8
	// ErrInvalidTimestamp - invalid timestamp value
	ErrInvalidTimestamp
	// ErrInvalidSequence - invalid sequence value
	ErrInvalidSequence
	// ErrStringTooLong - string exceeds maximum length
	ErrStringTooLong
	// ErrMalformedHeader - malformed envelope header
	ErrMalformedHeader
	// ErrDuplicateTlvEntry - duplicate TLV entry
	ErrDuplicateTlvEntry
	// ErrNonCanonicalOrder - TLV entries not in canonical order
	ErrNonCanonicalOrder
	// ErrIo - IO error
	ErrIo
)

// Error implements error interface
func (e *EnvelopeError) Error() string {
	if e.Offset > 0 {
		return fmt.Sprintf("%s at offset %d: %s", e.typeString(), e.Offset, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.typeString(), e.Message)
}

func (e *EnvelopeError) typeString() string {
	switch e.Type {
	case ErrInvalidTlvType:
		return "InvalidTlvType"
	case ErrInvalidTlvLength:
		return "InvalidTlvLength"
	case ErrUnexpectedEof:
		return "UnexpectedEof"
	case ErrInvalidUtf8:
		return "InvalidUtf8"
	case ErrInvalidTimestamp:
		return "InvalidTimestamp"
	case ErrInvalidSequence:
		return "InvalidSequence"
	case ErrStringTooLong:
		return "StringTooLong"
	case ErrMalformedHeader:
		return "MalformedHeader"
	case ErrDuplicateTlvEntry:
		return "DuplicateTlvEntry"
	case ErrNonCanonicalOrder:
		return "NonCanonicalOrder"
	case ErrIo:
		return "IoError"
	default:
		return "EnvelopeError"
	}
}

// NewInvalidTlvTypeError creates invalid TLV type error
func NewInvalidTlvTypeError(typeCode byte) *EnvelopeError {
	return &EnvelopeError{
		Type:    ErrInvalidTlvType,
		Message: fmt.Sprintf("invalid TLV type code: 0x%02x", typeCode),
	}
}

// NewUnexpectedEofError creates unexpected EOF error
func NewUnexpectedEofError(offset int) *EnvelopeError {
	return &EnvelopeError{
		Type:    ErrUnexpectedEof,
		Offset:  offset,
		Message: "unexpected end of data",
	}
}

// NewMalformedHeaderError creates malformed header error
func NewMalformedHeaderError(msg string) *EnvelopeError {
	return &EnvelopeError{
		Type:    ErrMalformedHeader,
		Message: msg,
	}
}

// NewStringTooLongError creates string too long error
func NewStringTooLongError(field string, maxLen int) *EnvelopeError {
	return &EnvelopeError{
		Type:    ErrStringTooLong,
		Message: fmt.Sprintf("field '%s' exceeds maximum length of %d bytes", field, maxLen),
		Context: field,
	}
}

// NewDuplicateTlvError creates duplicate TLV error
func NewDuplicateTlvError(typeCode byte) *EnvelopeError {
	return &EnvelopeError{
		Type:    ErrDuplicateTlvEntry,
		Message: fmt.Sprintf("duplicate TLV entry for type 0x%02x", typeCode),
	}
}

// NewNonCanonicalOrderError creates non-canonical order error
func NewNonCanonicalOrderError(current, previous byte) *EnvelopeError {
	return &EnvelopeError{
		Type:    ErrNonCanonicalOrder,
		Message: fmt.Sprintf("TLV not in canonical order: 0x%02x after 0x%02x", current, previous),
	}
}
