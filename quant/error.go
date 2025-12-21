// Package quant - Error types (matches error.rs)
package quant

import "fmt"

// QuantError represents quantization errors
type QuantError struct {
	Type    QuantErrorType
	Message string
	Scheme  Scheme
}

// QuantErrorType categorizes errors
type QuantErrorType int

const (
	ErrInvalidDimension QuantErrorType = iota
	ErrInvalidScale
	ErrOverflow
	ErrUnderflow
	ErrInvalidScheme
	ErrDataTooShort
	ErrPrecisionLoss
)

func (e *QuantError) Error() string {
	return fmt.Sprintf("quant error [%v]: %s", e.Type, e.Message)
}

// NewDimensionError creates dimension error
func NewDimensionError(expected, got int) *QuantError {
	return &QuantError{
		Type:    ErrInvalidDimension,
		Message: fmt.Sprintf("expected dimension %d, got %d", expected, got),
	}
}

// NewScaleError creates scale error
func NewScaleError(scale float64) *QuantError {
	return &QuantError{
		Type:    ErrInvalidScale,
		Message: fmt.Sprintf("invalid scale: %f", scale),
	}
}

// NewOverflowError creates overflow error
func NewOverflowError(value float64) *QuantError {
	return &QuantError{
		Type:    ErrOverflow,
		Message: fmt.Sprintf("value overflow: %f", value),
	}
}

// NewSchemeError creates scheme error
func NewSchemeError(scheme Scheme) *QuantError {
	return &QuantError{
		Type:    ErrInvalidScheme,
		Message: fmt.Sprintf("unsupported scheme: %s", scheme),
		Scheme:  scheme,
	}
}

// NewDataTooShortError creates data length error
func NewDataTooShortError(expected, got int) *QuantError {
	return &QuantError{
		Type:    ErrDataTooShort,
		Message: fmt.Sprintf("data too short: need %d bytes, got %d", expected, got),
	}
}
