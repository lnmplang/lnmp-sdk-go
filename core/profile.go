// Package core - Protocol profiles for controlling determinism and validation
//
// The profile system allows configuring LNMP behavior for different use cases:
// - Loose: Maximum compatibility, minimal validation
// - Standard: Balanced mode with canonical output but flexible input
// - Strict: Maximum determinism for LLM drift prevention

package core

import "strings"

// Profile represents LNMP protocol profile
type Profile int

const (
	// ProfileLoose - Maximum backward compatibility
	// Accepts unsorted fields, type hints optional
	ProfileLoose Profile = iota

	// ProfileStandard - Balanced approach (default)
	// Canonical output, accepts non-canonical input
	ProfileStandard

	// ProfileStrict - Maximum determinism
	// Enforces canonical form, type hints required
	ProfileStrict
)

// String returns profile name
func (p Profile) String() string {
	switch p {
	case ProfileLoose:
		return "loose"
	case ProfileStandard:
		return "standard"
	case ProfileStrict:
		return "strict"
	default:
		return "unknown"
	}
}

// ParseProfile parses profile from string
func ParseProfile(s string) (Profile, bool) {
	switch strings.ToLower(s) {
	case "loose":
		return ProfileLoose, true
	case "standard":
		return ProfileStandard, true
	case "strict":
		return ProfileStrict, true
	default:
		return ProfileStandard, false
	}
}

// Config returns the configuration for this profile
func (p Profile) Config() *DeterministicConfig {
	switch p {
	case ProfileLoose:
		return LooseConfig()
	case ProfileStandard:
		return StandardConfig()
	case ProfileStrict:
		return StrictConfig()
	default:
		return StandardConfig()
	}
}

// DeterministicConfig controls validation and canonicalization
type DeterministicConfig struct {
	// RejectUnsortedFields fails if fields are not in FID order
	RejectUnsortedFields bool

	// RequireTypeHints fails if any field lacks type hint
	RequireTypeHints bool

	// CanonicalBoolean enforces 0/1 representation
	CanonicalBoolean bool

	// CanonicalString enables string normalization
	CanonicalString bool

	// MinBinaryVersion rejects binary data with lower version
	MinBinaryVersion byte

	// ValidateBinaryOrdering validates field order in binary
	ValidateBinaryOrdering bool
}

// StrictConfig creates config for strict deterministic mode (v0.5-D)
func StrictConfig() *DeterministicConfig {
	return &DeterministicConfig{
		RejectUnsortedFields:   true,
		RequireTypeHints:       true,
		CanonicalBoolean:       true,
		CanonicalString:        true,
		MinBinaryVersion:       0x05,
		ValidateBinaryOrdering: true,
	}
}

// StandardConfig creates config for standard mode
func StandardConfig() *DeterministicConfig {
	return &DeterministicConfig{
		RejectUnsortedFields:   false,
		RequireTypeHints:       false,
		CanonicalBoolean:       true,
		CanonicalString:        false,
		MinBinaryVersion:       0x04,
		ValidateBinaryOrdering: false,
	}
}

// LooseConfig creates config for loose mode
func LooseConfig() *DeterministicConfig {
	return &DeterministicConfig{
		RejectUnsortedFields:   false,
		RequireTypeHints:       false,
		CanonicalBoolean:       false,
		CanonicalString:        false,
		MinBinaryVersion:       0x04,
		ValidateBinaryOrdering: false,
	}
}

// DefaultConfig returns standard configuration
func DefaultConfig() *DeterministicConfig {
	return StandardConfig()
}

// IsStrict returns whether config enforces strict determinism
func (c *DeterministicConfig) IsStrict() bool {
	return c.RejectUnsortedFields &&
		c.RequireTypeHints &&
		c.CanonicalBoolean &&
		c.ValidateBinaryOrdering
}

// Profile returns the recommended profile for this config
func (c *DeterministicConfig) Profile() Profile {
	if c.IsStrict() {
		return ProfileStrict
	}
	if c.RejectUnsortedFields || c.RequireTypeHints {
		return ProfileStandard
	}
	return ProfileLoose
}
