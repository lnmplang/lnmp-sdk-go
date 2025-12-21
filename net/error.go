// Package net - Error types (matches error.rs)
package net

import "fmt"

// NetError represents network layer errors
type NetError struct {
	Type    NetErrorType
	Message string
}

// NetErrorType categorizes errors
type NetErrorType int

const (
	ErrInvalidMessage NetErrorType = iota
	ErrRoutingFailed
	ErrTimeout
	ErrConnectionClosed
	ErrRateLimited
	ErrPayloadTooLarge
)

func (e *NetError) Error() string {
	return fmt.Sprintf("net error [%v]: %s", e.Type, e.Message)
}

// NewInvalidMessageError creates invalid message error
func NewInvalidMessageError(reason string) *NetError {
	return &NetError{
		Type:    ErrInvalidMessage,
		Message: reason,
	}
}

// NewRoutingError creates routing error
func NewRoutingError(reason string) *NetError {
	return &NetError{
		Type:    ErrRoutingFailed,
		Message: reason,
	}
}

// NewTimeoutError creates timeout error
func NewTimeoutError(durationMs int) *NetError {
	return &NetError{
		Type:    ErrTimeout,
		Message: fmt.Sprintf("operation timed out after %dms", durationMs),
	}
}

// NewRateLimitError creates rate limit error
func NewRateLimitError(limit int) *NetError {
	return &NetError{
		Type:    ErrRateLimited,
		Message: fmt.Sprintf("rate limited: max %d requests", limit),
	}
}

// NewPayloadTooLargeError creates payload size error
func NewPayloadTooLargeError(size, max int) *NetError {
	return &NetError{
		Type:    ErrPayloadTooLarge,
		Message: fmt.Sprintf("payload too large: %d bytes, max %d", size, max),
	}
}
