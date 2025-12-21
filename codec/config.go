// Package codec - Configuration for parser and encoder
package codec

import "github.com/lnmplang/lnmp-sdk-go/core"

// ParsingMode configuration
type ParsingMode int

const (
	// ParsingModeLoose tolerates formatting variations (default)
	ParsingModeLoose ParsingMode = iota
	// ParsingModeStrict only accepts canonical format
	ParsingModeStrict
)

// TextInputMode controls pre-processing
type TextInputMode int

const (
	TextInputModeStrict TextInputMode = iota
	TextInputModeLenient
)

// ParserConfig configures parsing behavior
type ParserConfig struct {
	// Mode: strict or loose parsing
	Mode ParsingMode

	// ValidateChecksums when present
	ValidateChecksums bool

	// NormalizeValues converts text to numeric/boolean when possible
	NormalizeValues bool

	// RequireChecksums on all fields
	RequireChecksums bool

	// MaxNestingDepth limit (0 = unlimited)
	MaxNestingDepth int

	// TextInputMode for pre-processing
	TextInputMode TextInputMode

	// StructuralLimits for validation
	StructuralLimits *core.StructuralLimits

	// ProfileConfig from core
	ProfileConfig *core.DeterministicConfig
}

// DefaultParserConfig returns default configuration
func DefaultParserConfig() *ParserConfig {
	return &ParserConfig{
		Mode:              ParsingModeLoose,
		ValidateChecksums: false,
		NormalizeValues:   true,
		RequireChecksums:  false,
		MaxNestingDepth:   0,
		TextInputMode:     TextInputModeStrict,
		StructuralLimits:  nil,
		ProfileConfig:     nil,
	}
}

// StrictParserConfig returns strict configuration
func StrictParserConfig() *ParserConfig {
	return &ParserConfig{
		Mode:              ParsingModeStrict,
		ValidateChecksums: true,
		NormalizeValues:   false,
		RequireChecksums:  false,
		MaxNestingDepth:   32,
		TextInputMode:     TextInputModeStrict,
		StructuralLimits:  core.StrictLimits(),
		ProfileConfig:     core.StrictConfig(),
	}
}

// FromProfile creates config from profile
func FromProfile(profile core.Profile) *ParserConfig {
	config := profile.Config()
	mode := ParsingModeLoose
	if config.RejectUnsortedFields {
		mode = ParsingModeStrict
	}

	return &ParserConfig{
		Mode:              mode,
		ValidateChecksums: config.RequireTypeHints,
		NormalizeValues:   !config.CanonicalBoolean,
		RequireChecksums:  false,
		MaxNestingDepth:   0,
		TextInputMode:     TextInputModeStrict,
		StructuralLimits:  nil,
		ProfileConfig:     config,
	}
}

// WithStructuralLimits sets limits
func (c *ParserConfig) WithStructuralLimits(limits *core.StructuralLimits) *ParserConfig {
	c.StructuralLimits = limits
	return c
}

// PromptOptimizationConfig for LLM-optimized encoding
type PromptOptimizationConfig struct {
	MinimizeSymbols      bool
	AlignTokenBoundaries bool
	OptimizeArrays       bool
}

// FullEncoderConfig with all options
type FullEncoderConfig struct {
	// IncludeTypeHints in output
	IncludeTypeHints bool

	// Canonical format (sorted fields)
	Canonical bool

	// EnableChecksums adds SC32 checksums
	EnableChecksums bool

	// EnableExplainMode adds inline comments
	EnableExplainMode bool

	// PromptOptimization settings
	PromptOptimization PromptOptimizationConfig

	// NormalizationConfig for values
	NormalizationConfig *NormalizationConfig
}

// DefaultFullEncoderConfig returns default config
func DefaultFullEncoderConfig() *FullEncoderConfig {
	return &FullEncoderConfig{
		IncludeTypeHints:    false,
		Canonical:           true,
		EnableChecksums:     false,
		EnableExplainMode:   false,
		PromptOptimization:  PromptOptimizationConfig{},
		NormalizationConfig: DefaultNormalizationConfig(),
	}
}

// WithChecksums enables checksums
func (c *FullEncoderConfig) WithChecksums(enable bool) *FullEncoderConfig {
	c.EnableChecksums = enable
	return c
}

// WithExplainMode enables explain mode
func (c *FullEncoderConfig) WithExplainMode(enable bool) *FullEncoderConfig {
	c.EnableExplainMode = enable
	return c
}

// WithTypeHints enables type hints
func (c *FullEncoderConfig) WithTypeHints(enable bool) *FullEncoderConfig {
	c.IncludeTypeHints = enable
	return c
}
