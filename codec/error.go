// Package codec - Error types (matches error.rs)
package codec

import "fmt"

// ErrorType represents parsing/encoding error types
type ErrorType int

const (
	ErrInvalidCharacter ErrorType = iota
	ErrUnterminatedString
	ErrUnexpectedToken
	ErrInvalidFieldID
	ErrInvalidValue
	ErrInvalidChecksum
	ErrUnexpectedEndOfFile // Renamed to avoid conflict with binary.go
	ErrInvalidEscape
	ErrStrictModeViolation
	ErrTypeHintMismatch
	ErrInvalidTypeHint
	ErrChecksumMismatch
	ErrNestingTooDeep
	ErrInvalidNestedStructure
	ErrDuplicateFieldID
	ErrUnclosedStructure
	ErrValidation
	ErrFidValidation
)

// LnmpError represents a parsing or encoding error
type LnmpError struct {
	Type    ErrorType
	Message string
	Line    int
	Column  int
	FieldID *uint16
	Details map[string]string
}

func (e *LnmpError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s at line %d, column %d", e.Message, e.Line, e.Column)
	}
	return e.Message
}

// Position returns error position
func (e *LnmpError) Position() (int, int) {
	return e.Line, e.Column
}

// ErrorContext provides source context for errors
type ErrorContext struct {
	Line          int
	Column        int
	SourceSnippet string
	SourceFile    string
}

// NewErrorContext creates error context
func NewErrorContext(line, column int) *ErrorContext {
	return &ErrorContext{Line: line, Column: column}
}

// WithSnippet adds source snippet
func (c *ErrorContext) WithSnippet(source string) *ErrorContext {
	lines := splitLines(source)
	start := max(0, c.Line-2)
	end := min(len(lines), c.Line+1)
	c.SourceSnippet = joinLines(lines[start:end])
	return c
}

// Error constructors

// NewInvalidCharacterError creates invalid character error
func NewInvalidCharacterError(char rune, line, column int) *LnmpError {
	return &LnmpError{
		Type:    ErrInvalidCharacter,
		Message: fmt.Sprintf("Invalid character '%c'", char),
		Line:    line,
		Column:  column,
	}
}

// NewUnterminatedStringError creates unterminated string error
func NewUnterminatedStringError(line, column int) *LnmpError {
	return &LnmpError{
		Type:    ErrUnterminatedString,
		Message: "Unterminated string",
		Line:    line,
		Column:  column,
	}
}

// NewUnexpectedTokenError creates unexpected token error
func NewUnexpectedTokenError(expected, found string, line, column int) *LnmpError {
	return &LnmpError{
		Type:    ErrUnexpectedToken,
		Message: fmt.Sprintf("Expected %s, found %s", expected, found),
		Line:    line,
		Column:  column,
	}
}

// NewInvalidFieldIDError creates invalid field ID error
func NewInvalidFieldIDError(value string, line, column int) *LnmpError {
	return &LnmpError{
		Type:    ErrInvalidFieldID,
		Message: fmt.Sprintf("Invalid field ID: '%s'", value),
		Line:    line,
		Column:  column,
	}
}

// NewInvalidValueError creates invalid value error
func NewInvalidValueError(fieldID uint16, reason string, line, column int) *LnmpError {
	return &LnmpError{
		Type:    ErrInvalidValue,
		Message: fmt.Sprintf("Invalid value for field %d: %s", fieldID, reason),
		Line:    line,
		Column:  column,
		FieldID: &fieldID,
	}
}

// NewChecksumMismatchError creates checksum mismatch error
func NewChecksumMismatchError(fieldID uint16, expected, found string, line, column int) *LnmpError {
	return &LnmpError{
		Type:    ErrChecksumMismatch,
		Message: fmt.Sprintf("Checksum mismatch for field %d: expected %s, found %s", fieldID, expected, found),
		Line:    line,
		Column:  column,
		FieldID: &fieldID,
		Details: map[string]string{"expected": expected, "found": found},
	}
}

// NewNestingTooDeepError creates nesting too deep error
func NewNestingTooDeepError(maxDepth, actualDepth, line, column int) *LnmpError {
	return &LnmpError{
		Type:    ErrNestingTooDeep,
		Message: fmt.Sprintf("Nesting too deep: maximum %d, reached %d", maxDepth, actualDepth),
		Line:    line,
		Column:  column,
	}
}

// NewDuplicateFieldIDError creates duplicate field ID error
func NewDuplicateFieldIDError(fieldID uint16, line, column int) *LnmpError {
	return &LnmpError{
		Type:    ErrDuplicateFieldID,
		Message: fmt.Sprintf("Duplicate field ID: F%d", fieldID),
		Line:    line,
		Column:  column,
		FieldID: &fieldID,
	}
}

// NewTypeHintMismatchError creates type hint mismatch error
func NewTypeHintMismatchError(fieldID uint16, expected, actual string, line, column int) *LnmpError {
	return &LnmpError{
		Type:    ErrTypeHintMismatch,
		Message: fmt.Sprintf("Type hint mismatch for F%d: expected %s, got %s", fieldID, expected, actual),
		Line:    line,
		Column:  column,
		FieldID: &fieldID,
	}
}

// NewValidationError creates validation error
func NewValidationError(msg string) *LnmpError {
	return &LnmpError{
		Type:    ErrValidation,
		Message: msg,
	}
}

// FormatWithSource formats error with source context
func (e *LnmpError) FormatWithSource(source string) string {
	lines := splitLines(source)
	output := fmt.Sprintf("Error: %s\n  |\n", e.Message)

	start := max(0, e.Line-2)
	end := min(len(lines), e.Line+1)

	for i := start; i < end; i++ {
		lineNum := i + 1
		output += fmt.Sprintf("%d | %s\n", lineNum, lines[i])
		if lineNum == e.Line {
			spaces := ""
			for j := 0; j < e.Column-1; j++ {
				spaces += " "
			}
			output += fmt.Sprintf("  | %s^ here\n", spaces)
		}
	}
	output += "  |\n"
	return output
}

// Helper functions
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func joinLines(lines []string) string {
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
