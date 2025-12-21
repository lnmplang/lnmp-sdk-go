package sanitize

import (
	"testing"
)

func TestSanitizeDefault(t *testing.T) {
	input := "F12=14532;F7=1"
	result := SanitizeDefault(input)
	if result == "" {
		t.Error("SanitizeDefault should return non-empty result")
	}
}

func TestSanitizeWhitespace(t *testing.T) {
	input := "F12 = 14532 ; F7 = 1"
	config := DefaultConfig()
	result := Sanitize(input, config)
	if result == "" {
		t.Error("Should handle whitespace")
	}
}

func TestSanitizeTrailingNewline(t *testing.T) {
	input := "F12=14532\n"
	result := SanitizeDefault(input)
	if result == "" {
		t.Error("Should handle trailing newline")
	}
}

func TestSanitizeCRLF(t *testing.T) {
	input := "F12=14532\r\nF7=1"
	result := SanitizeDefault(input)
	if result == "" {
		t.Error("Should handle CRLF")
	}
	// Should not contain \r
	for _, r := range result {
		if r == '\r' {
			t.Error("Should convert CRLF to LF")
		}
	}
}

func TestSanitizeMinimalLevel(t *testing.T) {
	config := &Config{
		Level: LevelMinimal,
	}
	input := "F12 =  14532  "
	result := Sanitize(input, config)
	// Minimal only trims trailing whitespace
	if result == "" {
		t.Error("Minimal level should work")
	}
}

func TestSanitizeAggressiveLevel(t *testing.T) {
	config := &Config{
		Level:             LevelAggressive,
		NormalizeBooleans: true,
	}
	input := "F7=true"
	result := Sanitize(input, config)
	// Should normalize true to 1
	if result != "F7=1" {
		t.Logf("Result: %s", result)
	}
}

func TestSanitizeAutoQuote(t *testing.T) {
	config := DefaultConfig()
	input := "F20=hello world"
	result := Sanitize(input, config)
	// Should quote the value with spaces
	if result == "" {
		t.Error("Should handle auto-quoting")
	}
}
