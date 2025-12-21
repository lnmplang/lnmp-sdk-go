// Package codec - Value normalization for semantic equivalence
package codec

import (
	"fmt"
	"strings"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

// StringCaseRule for case transformation
type StringCaseRule int

const (
	StringCaseNone StringCaseRule = iota
	StringCaseLower
	StringCaseUpper
)

// NormalizationConfig for value normalization
type NormalizationConfig struct {
	StringCase          StringCaseRule
	FloatPrecision      int
	RemoveTrailingZeros bool
}

// DefaultNormalizationConfig returns defaults
func DefaultNormalizationConfig() *NormalizationConfig {
	return &NormalizationConfig{
		StringCase:          StringCaseNone,
		FloatPrecision:      0,
		RemoveTrailingZeros: true,
	}
}

// ValueNormalizer normalizes values for semantic equivalence
type ValueNormalizer struct {
	config *NormalizationConfig
}

// NewValueNormalizer creates a normalizer
func NewValueNormalizer(config *NormalizationConfig) *ValueNormalizer {
	if config == nil {
		config = DefaultNormalizationConfig()
	}
	return &ValueNormalizer{config: config}
}

// Normalize normalizes a value to canonical form
func (n *ValueNormalizer) Normalize(value *core.Value) core.Value {
	switch value.Type {
	case core.TypeFloat:
		if f, ok := value.AsFloat(); ok {
			return core.NewFloatValue(n.normalizeFloat(f))
		}
	case core.TypeString:
		if s, ok := value.AsString(); ok {
			return core.NewStringValue(n.normalizeString(s))
		}
	case core.TypeArray:
		if arr, ok := value.AsArray(); ok {
			normalized := make([]string, len(arr))
			for i, s := range arr {
				normalized[i] = n.normalizeString(s)
			}
			return core.NewArrayValue(normalized)
		}
	}
	return *value
}

// NormalizeBool converts string to boolean
func (n *ValueNormalizer) NormalizeBool(value string) (bool, bool) {
	switch strings.ToLower(value) {
	case "true", "yes", "1":
		return true, true
	case "false", "no", "0":
		return false, true
	default:
		return false, false
	}
}

func (n *ValueNormalizer) normalizeFloat(f float64) float64 {
	if f == 0.0 {
		return 0.0
	}
	if n.config.FloatPrecision > 0 {
		multiplier := 1.0
		for i := 0; i < n.config.FloatPrecision; i++ {
			multiplier *= 10
		}
		f = float64(int(f*multiplier+0.5)) / multiplier
	}
	return f
}

func (n *ValueNormalizer) normalizeString(s string) string {
	switch n.config.StringCase {
	case StringCaseLower:
		return strings.ToLower(s)
	case StringCaseUpper:
		return strings.ToUpper(s)
	default:
		return s
	}
}

// FormatFloat formats float with trailing zeros removed
func (n *ValueNormalizer) FormatFloat(f float64) string {
	result := fmt.Sprintf("%g", f)
	if n.config.RemoveTrailingZeros && strings.Contains(result, ".") {
		result = strings.TrimRight(result, "0")
		result = strings.TrimRight(result, ".")
	}
	return result
}
