// Package llb provides LNMP-LLM Bridge Layer for prompt optimization.
//
// This package corresponds to lnmp-llb in Rust.
package llb

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

// SemanticDictionary maps FIDs to human-readable names
type SemanticDictionary struct {
	names map[core.Fid]string
}

// NewSemanticDictionary creates a new dictionary
func NewSemanticDictionary() *SemanticDictionary {
	return &SemanticDictionary{names: make(map[core.Fid]string)}
}

// FromPairs creates dictionary from FID-name pairs
func FromPairs(pairs []struct {
	FID  core.Fid
	Name string
}) *SemanticDictionary {
	d := NewSemanticDictionary()
	for _, p := range pairs {
		d.names[p.FID] = p.Name
	}
	return d
}

// FromFidNames creates dictionary from core.FidNames
func FromFidNames() *SemanticDictionary {
	d := NewSemanticDictionary()
	for fid, name := range core.FidNames {
		d.names[fid] = name
	}
	return d
}

// Get returns the name for a FID
func (d *SemanticDictionary) Get(fid core.Fid) (string, bool) {
	name, ok := d.names[fid]
	return name, ok
}

// Add adds a FID-name mapping
func (d *SemanticDictionary) Add(fid core.Fid, name string) {
	d.names[fid] = name
}

// ExplainEncoder encodes records with human-readable explanations
type ExplainEncoder struct {
	dictionary *SemanticDictionary
}

// NewExplainEncoder creates an encoder with the given dictionary
func NewExplainEncoder(dict *SemanticDictionary) *ExplainEncoder {
	return &ExplainEncoder{dictionary: dict}
}

// NewExplainEncoderDefault creates encoder using core.FidNames
func NewExplainEncoderDefault() *ExplainEncoder {
	return NewExplainEncoder(FromFidNames())
}

// Encode encodes a record with field explanations as comments
// Output format: F12:i=14532         # user_id
func (e *ExplainEncoder) Encode(record *core.Record) string {
	if record == nil || len(record.Fields) == 0 {
		return ""
	}

	var lines []string
	maxLen := 0

	// First pass: find max field length
	for _, field := range record.Fields {
		fieldStr := formatField(&field)
		if len(fieldStr) > maxLen {
			maxLen = len(fieldStr)
		}
	}

	// Second pass: format with aligned comments
	for _, field := range record.Fields {
		fieldStr := formatField(&field)
		padding := maxLen - len(fieldStr) + 4

		name, ok := e.dictionary.Get(field.FID)
		if ok {
			lines = append(lines, fieldStr+strings.Repeat(" ", padding)+"# "+name)
		} else {
			lines = append(lines, fieldStr)
		}
	}

	return strings.Join(lines, "\n")
}

// formatField formats a single field
func formatField(field *core.Field) string {
	hint := getTypeHint(&field.Value)
	valueStr := formatValue(&field.Value)
	return fmt.Sprintf("F%d:%s=%s", field.FID, hint, valueStr)
}

// PromptOptConfig configures prompt optimization
type PromptOptConfig struct {
	// OmitArrayQuotes removes quotes from simple array elements
	OmitArrayQuotes bool
	// OmitTypeHints removes type hints
	OmitTypeHints bool
}

// DefaultPromptOptConfig returns default config
func DefaultPromptOptConfig() *PromptOptConfig {
	return &PromptOptConfig{
		OmitArrayQuotes: true,
		OmitTypeHints:   true,
	}
}

// PromptOptimizer optimizes records for LLM token efficiency
type PromptOptimizer struct {
	config *PromptOptConfig
}

// NewPromptOptimizer creates an optimizer
func NewPromptOptimizer(config *PromptOptConfig) *PromptOptimizer {
	return &PromptOptimizer{config: config}
}

// NewPromptOptimizerDefault creates optimizer with default config
func NewPromptOptimizerDefault() *PromptOptimizer {
	return NewPromptOptimizer(DefaultPromptOptConfig())
}

// OptimizeArray optimizes a string array for token reduction
func (o *PromptOptimizer) OptimizeArray(arr []string) string {
	if len(arr) == 0 {
		return "[]"
	}

	if o.config.OmitArrayQuotes {
		// Check if we can omit quotes (no special chars)
		canOmit := true
		for _, s := range arr {
			if strings.ContainsAny(s, " ,;\"\\[]{}") {
				canOmit = false
				break
			}
		}
		if canOmit {
			return "[" + strings.Join(arr, ",") + "]"
		}
	}

	// Quote elements
	var parts []string
	for _, s := range arr {
		parts = append(parts, "\""+escapeString(s)+"\"")
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// ShortFormConfig configures ShortForm encoding
type ShortFormConfig struct {
	// OmitF removes 'F' prefix from field IDs
	OmitF bool
	// UseSemicolon uses semicolon separator
	UseSemicolon bool
}

// ShortFormEncoder provides extreme token reduction
type ShortFormEncoder struct {
	config *ShortFormConfig
}

// NewShortFormEncoder creates a ShortForm encoder
func NewShortFormEncoder(config *ShortFormConfig) *ShortFormEncoder {
	return &ShortFormEncoder{config: config}
}

// NewShortFormEncoderDefault creates encoder with defaults
func NewShortFormEncoderDefault() *ShortFormEncoder {
	return &ShortFormEncoder{config: &ShortFormConfig{OmitF: true, UseSemicolon: false}}
}

// Encode encodes record in ShortForm (12=14532 7=1)
func (e *ShortFormEncoder) Encode(record *core.Record) string {
	if record == nil || len(record.Fields) == 0 {
		return ""
	}

	var parts []string
	for _, field := range record.Fields {
		var key string
		if e.config.OmitF {
			key = strconv.FormatUint(uint64(field.FID), 10)
		} else {
			key = fmt.Sprintf("F%d", field.FID)
		}
		value := formatValueShort(&field.Value)
		parts = append(parts, key+"="+value)
	}

	if e.config.UseSemicolon {
		return strings.Join(parts, ";")
	}
	return strings.Join(parts, " ")
}

// --- Helpers ---

func getTypeHint(value *core.Value) string {
	switch value.Type {
	case core.TypeInt:
		return "i"
	case core.TypeFloat:
		return "f"
	case core.TypeBool:
		return "b"
	case core.TypeString:
		return "s"
	case core.TypeArray:
		return "sa"
	default:
		return ""
	}
}

func formatValue(value *core.Value) string {
	switch value.Type {
	case core.TypeInt:
		if i, ok := value.AsInt(); ok {
			return strconv.FormatInt(i, 10)
		}
	case core.TypeFloat:
		if f, ok := value.AsFloat(); ok {
			return strconv.FormatFloat(f, 'f', -1, 64)
		}
	case core.TypeBool:
		if b, ok := value.AsBool(); ok {
			if b {
				return "1"
			}
			return "0"
		}
	case core.TypeString:
		if s, ok := value.AsString(); ok {
			return s
		}
	case core.TypeArray:
		if arr, ok := value.AsArray(); ok {
			return "[" + strings.Join(arr, ",") + "]"
		}
	}
	return fmt.Sprintf("%v", value.Data)
}

func formatValueShort(value *core.Value) string {
	switch value.Type {
	case core.TypeInt:
		if i, ok := value.AsInt(); ok {
			return strconv.FormatInt(i, 10)
		}
	case core.TypeFloat:
		if f, ok := value.AsFloat(); ok {
			return strconv.FormatFloat(f, 'f', -1, 64)
		}
	case core.TypeBool:
		if b, ok := value.AsBool(); ok {
			if b {
				return "1"
			}
			return "0"
		}
	case core.TypeString:
		if s, ok := value.AsString(); ok {
			return s
		}
	case core.TypeArray:
		if arr, ok := value.AsArray(); ok {
			return "[" + strings.Join(arr, ",") + "]"
		}
	}
	return fmt.Sprintf("%v", value.Data)
}

func escapeString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}
