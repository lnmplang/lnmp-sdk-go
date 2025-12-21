// Package embedding - Extended delta encoding utilities
package embedding

import (
	"math"
)

// DeltaConfig configures delta encoding behavior
type DeltaConfig struct {
	// Threshold for considering values as changed
	Threshold float64
	// UseRelative uses percentage-based changes
	UseRelative bool
}

// DefaultDeltaConfig returns default configuration
func DefaultDeltaConfig() *DeltaConfig {
	return &DeltaConfig{
		Threshold:   1e-6,
		UseRelative: false,
	}
}

// DeltaEncoder encodes differences between vectors
type DeltaEncoder struct {
	config *DeltaConfig
}

// NewDeltaEncoder creates a new delta encoder
func NewDeltaEncoder(config *DeltaConfig) *DeltaEncoder {
	if config == nil {
		config = DefaultDeltaConfig()
	}
	return &DeltaEncoder{config: config}
}

// Encode computes delta between two slices
func (e *DeltaEncoder) Encode(base, current []float64) *Delta {
	if len(base) != len(current) {
		return nil
	}

	indices := make([]int, 0)
	values := make([]float64, 0)

	for i := 0; i < len(base); i++ {
		diff := current[i] - base[i]
		if e.isSignificant(diff, base[i]) {
			indices = append(indices, i)
			if e.config.UseRelative && base[i] != 0 {
				values = append(values, diff/base[i])
			} else {
				values = append(values, current[i])
			}
		}
	}

	compression := 0.0
	if len(base) > 0 {
		compression = 1.0 - float64(len(indices))/float64(len(base))
	}

	return &Delta{
		Indices:     indices,
		Values:      values,
		ChangeCount: len(indices),
		Compression: compression,
	}
}

// Decode applies delta to base slice
func (e *DeltaEncoder) Decode(base []float64, delta *Delta) []float64 {
	if delta == nil {
		return base
	}

	result := make([]float64, len(base))
	copy(result, base)

	for i, idx := range delta.Indices {
		if idx < len(result) && i < len(delta.Values) {
			if e.config.UseRelative {
				result[idx] = base[idx] * (1 + delta.Values[i])
			} else {
				result[idx] = delta.Values[i]
			}
		}
	}

	return result
}

func (e *DeltaEncoder) isSignificant(diff, base float64) bool {
	if e.config.UseRelative && base != 0 {
		return math.Abs(diff/base) > e.config.Threshold
	}
	return math.Abs(diff) > e.config.Threshold
}

// CompressionStats for a delta
type CompressionStats struct {
	OriginalDim  int
	ChangedCount int
	Ratio        float64
}

// Stats returns compression statistics
func (d *Delta) Stats() *CompressionStats {
	return &CompressionStats{
		OriginalDim:  d.ChangeCount + int(float64(d.ChangeCount)/(1.0-d.Compression)),
		ChangedCount: d.ChangeCount,
		Ratio:        d.Compression,
	}
}

// VectorDelta computes delta between two Vector structs
func VectorDelta(base, updated *Vector) *Delta {
	if base == nil || updated == nil {
		return nil
	}
	return ComputeDelta(base.Data, updated.Data)
}

// ApplyVectorDelta applies delta to a Vector
func ApplyVectorDelta(base *Vector, delta *Delta) *Vector {
	if base == nil || delta == nil {
		return base
	}
	resultData := ApplyDelta(base.Data, delta)
	return NewVector(resultData)
}
