// Package sanitize provides lenient input sanitization for LNMP text.
//
// This package corresponds to lnmp-sanitize in Rust.
package sanitize

import (
	"strings"
	"unicode"
)

// Level represents sanitization aggressiveness
type Level string

const (
	LevelMinimal    Level = "Minimal"    // Only whitespace normalization
	LevelNormal     Level = "Normal"     // Quote repair, auto-quoting
	LevelAggressive Level = "Aggressive" // Boolean/number normalization
)

// Config configures sanitization behavior
type Config struct {
	Level             Level
	AutoQuoteStrings  bool
	AutoEscapeQuotes  bool
	NormalizeBooleans bool
	NormalizeNumbers  bool
}

// DefaultConfig returns default sanitization config
func DefaultConfig() *Config {
	return &Config{
		Level:             LevelNormal,
		AutoQuoteStrings:  true,
		AutoEscapeQuotes:  true,
		NormalizeBooleans: true,
		NormalizeNumbers:  false,
	}
}

// Sanitize leniently sanitizes LNMP text
func Sanitize(input string, config *Config) string {
	if config == nil {
		config = DefaultConfig()
	}

	result := input
	changed := false

	// Pass 1: Structural cleanup
	result = structuralCleanup(result, config, &changed)

	// Pass 2: Quote and escape repair
	if config.Level != LevelMinimal {
		result = quoteAndEscapeRepair(result, config, &changed)
		if config.AutoQuoteStrings {
			result = autoQuoteUnquotedValues(result, &changed)
		}
	}

	// Pass 3: Semantic normalization
	if config.Level == LevelAggressive {
		if config.NormalizeBooleans || config.NormalizeNumbers {
			result = normalizeTokens(result, config, &changed)
		}
	}

	return result
}

// SanitizeDefault sanitizes with default config
func SanitizeDefault(input string) string {
	return Sanitize(input, DefaultConfig())
}

func structuralCleanup(input string, config *Config, changed *bool) string {
	if config.Level == LevelMinimal {
		return minimalCleanup(input, changed)
	}

	var output strings.Builder
	output.Grow(len(input))

	inQuotes := false
	escapeNext := false
	var lastEmitted rune = 0

	for i, ch := range input {
		if escapeNext {
			output.WriteRune(ch)
			lastEmitted = ch
			escapeNext = false
			continue
		}

		switch ch {
		case '\\':
			output.WriteRune('\\')
			// Check next char
			if i+1 < len(input) {
				next := rune(input[i+1])
				if next == '"' || next == '\\' || next == 'n' || next == 'r' || next == 't' {
					escapeNext = true
				}
			}
			lastEmitted = '\\'

		case '"':
			inQuotes = !inQuotes
			output.WriteRune('"')
			lastEmitted = '"'

		case ';':
			if !inQuotes {
				output.WriteRune(';')
				lastEmitted = ';'
			} else {
				output.WriteRune(ch)
				lastEmitted = ch
			}

		case '\r':
			*changed = true
			output.WriteRune('\n')
			lastEmitted = '\n'

		case '\n':
			output.WriteRune('\n')
			lastEmitted = '\n'

		case ' ', '\t':
			if inQuotes {
				output.WriteRune(ch)
				lastEmitted = ch
			} else {
				// Skip leading/trailing whitespace around delimiters
				isBoundary := lastEmitted == 0 || lastEmitted == '\n' || lastEmitted == ';' ||
					lastEmitted == '=' || lastEmitted == '[' || lastEmitted == '{'
				if isBoundary {
					*changed = true
					continue
				}
				if lastEmitted == ' ' {
					*changed = true
					continue
				}
				output.WriteRune(' ')
				lastEmitted = ' '
			}

		default:
			output.WriteRune(ch)
			lastEmitted = ch
		}
	}

	// Close unclosed quotes
	if inQuotes && config.AutoEscapeQuotes {
		output.WriteRune('"')
		*changed = true
	}

	return output.String()
}

func minimalCleanup(input string, changed *bool) string {
	var output strings.Builder
	lines := strings.Split(input, "\n")

	for i, line := range lines {
		trimmed := strings.TrimRight(line, " \t")
		if len(trimmed) != len(line) {
			*changed = true
		}
		output.WriteString(trimmed)
		if i < len(lines)-1 {
			output.WriteRune('\n')
		}
	}

	return output.String()
}

func quoteAndEscapeRepair(input string, config *Config, changed *bool) string {
	var output strings.Builder
	output.Grow(len(input))

	inQuotes := false
	escapeNext := false

	for _, ch := range input {
		if escapeNext {
			output.WriteRune(ch)
			escapeNext = false
			continue
		}

		switch ch {
		case '\\':
			output.WriteRune('\\')
			escapeNext = true
		case '"':
			inQuotes = !inQuotes
			output.WriteRune('"')
		default:
			output.WriteRune(ch)
		}
	}

	// Close unclosed quotes
	if inQuotes && config.AutoEscapeQuotes {
		output.WriteRune('"')
		*changed = true
	}

	return output.String()
}

func autoQuoteUnquotedValues(input string, changed *bool) string {
	var output strings.Builder
	output.Grow(len(input))

	i := 0
	for i < len(input) {
		if input[i] == '=' {
			output.WriteByte('=')
			i++

			// Find value end
			valueStart := i
			inQuotes := false
			escapeNext := false

			for i < len(input) {
				ch := input[i]
				if escapeNext {
					escapeNext = false
					i++
					continue
				}
				if ch == '\\' {
					escapeNext = true
					i++
					continue
				}
				if ch == '"' {
					inQuotes = !inQuotes
					i++
					continue
				}
				if !inQuotes && (ch == ';' || ch == '\n') {
					break
				}
				i++
			}

			value := input[valueStart:i]
			trimmed := strings.TrimSpace(value)

			// Check if needs quoting
			needsQuotes := len(trimmed) > 0 &&
				!strings.HasPrefix(trimmed, "\"") &&
				!strings.HasPrefix(trimmed, "[") &&
				!strings.HasPrefix(trimmed, "{") &&
				(strings.Contains(trimmed, "\"") || containsWhitespace(trimmed))

			if needsQuotes {
				escaped := escapeForQuoting(value)
				output.WriteString("\"" + strings.TrimSpace(escaped) + "\"")
				*changed = true
			} else {
				output.WriteString(value)
			}

			// Write delimiter if present
			if i < len(input) && (input[i] == ';' || input[i] == '\n') {
				output.WriteByte(input[i])
				i++
			}
		} else {
			output.WriteByte(input[i])
			i++
		}
	}

	return output.String()
}

func normalizeTokens(input string, config *Config, changed *bool) string {
	var output strings.Builder
	output.Grow(len(input))

	var token strings.Builder
	inQuotes := false
	escapeNext := false

	flushToken := func() {
		if token.Len() == 0 {
			return
		}
		t := token.String()
		token.Reset()

		// Boolean normalization
		if config.NormalizeBooleans {
			lower := strings.ToLower(t)
			if lower == "true" || lower == "yes" {
				output.WriteString("1")
				*changed = true
				return
			}
			if lower == "false" || lower == "no" {
				output.WriteString("0")
				*changed = true
				return
			}
		}

		// Number normalization (remove leading zeros)
		if config.NormalizeNumbers && len(t) > 1 && t[0] == '0' && isAllDigits(t) {
			normalized := strings.TrimLeft(t, "0")
			if normalized == "" {
				normalized = "0"
			}
			output.WriteString(normalized)
			*changed = true
			return
		}

		output.WriteString(t)
	}

	for _, ch := range input {
		if escapeNext {
			output.WriteRune(ch)
			escapeNext = false
			continue
		}

		if ch == '\\' && inQuotes {
			output.WriteRune('\\')
			escapeNext = true
			continue
		}

		if ch == '"' {
			flushToken()
			inQuotes = !inQuotes
			output.WriteRune('"')
			continue
		}

		if inQuotes {
			output.WriteRune(ch)
			continue
		}

		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '-' {
			token.WriteRune(ch)
		} else {
			flushToken()
			output.WriteRune(ch)
		}
	}

	flushToken()
	return output.String()
}

func containsWhitespace(s string) bool {
	for _, ch := range s {
		if unicode.IsSpace(ch) {
			return true
		}
	}
	return false
}

func escapeForQuoting(s string) string {
	var result strings.Builder
	for _, ch := range s {
		switch ch {
		case '"':
			result.WriteString("\\\"")
		case '\\':
			result.WriteString("\\\\")
		default:
			result.WriteRune(ch)
		}
	}
	return result.String()
}

func isAllDigits(s string) bool {
	for _, ch := range s {
		if !unicode.IsDigit(ch) {
			return false
		}
	}
	return len(s) > 0
}
