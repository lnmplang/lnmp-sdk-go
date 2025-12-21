// Package spatial - Error types (matches error.rs)
package spatial

import "fmt"

// SpatialError represents spatial encoding/decoding errors
type SpatialError struct {
	Type    SpatialErrorType
	Message string
}

// SpatialErrorType categorizes errors
type SpatialErrorType int

const (
	ErrTruncatedData SpatialErrorType = iota
	ErrInvalidFormat
	ErrOutOfBounds
	ErrInvalidQuaternion
	ErrInvalidBounds
	ErrChecksumMismatch
)

func (e *SpatialError) Error() string {
	return fmt.Sprintf("spatial error [%v]: %s", e.Type, e.Message)
}

// NewTruncatedError creates truncated data error
func NewTruncatedError(expected, got int) *SpatialError {
	return &SpatialError{
		Type:    ErrTruncatedData,
		Message: fmt.Sprintf("truncated data: need %d bytes, got %d", expected, got),
	}
}

// NewInvalidFormatError creates format error
func NewInvalidFormatError(reason string) *SpatialError {
	return &SpatialError{
		Type:    ErrInvalidFormat,
		Message: reason,
	}
}

// NewOutOfBoundsError creates bounds error
func NewOutOfBoundsError(value, min, max float64) *SpatialError {
	return &SpatialError{
		Type:    ErrOutOfBounds,
		Message: fmt.Sprintf("value %f out of bounds [%f, %f]", value, min, max),
	}
}

// NewInvalidQuaternionError creates quaternion error
func NewInvalidQuaternionError() *SpatialError {
	return &SpatialError{
		Type:    ErrInvalidQuaternion,
		Message: "quaternion is not normalized",
	}
}

// NewChecksumError creates checksum error
func NewChecksumError(expected, got uint32) *SpatialError {
	return &SpatialError{
		Type:    ErrChecksumMismatch,
		Message: fmt.Sprintf("checksum mismatch: expected %08X, got %08X", expected, got),
	}
}
