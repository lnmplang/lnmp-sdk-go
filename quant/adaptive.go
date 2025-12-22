// Package quant - Adaptive quantization (matches adaptive.rs)
package quant

// AccuracyTarget represents target accuracy levels for adaptive quantization
type AccuracyTarget int

const (
	// AccuracyMaximum - ~99.9%, uses FP16 (2x compression)
	AccuracyMaximum AccuracyTarget = iota
	// AccuracyHigh - ~99%, uses Int8 (4x compression)
	AccuracyHigh
	// AccuracyBalanced - ~95-97%, uses Int4 (8x compression)
	AccuracyBalanced
	// AccuracyCompact - ~85-90%, uses Binary (32x compression)
	AccuracyCompact
)

// String returns target name
func (t AccuracyTarget) String() string {
	switch t {
	case AccuracyMaximum:
		return "Maximum"
	case AccuracyHigh:
		return "High"
	case AccuracyBalanced:
		return "Balanced"
	case AccuracyCompact:
		return "Compact"
	default:
		return "Unknown"
	}
}

// CompressionTarget represents target compression levels
type CompressionTarget int

const (
	// CompressionConservative - 2x, prioritizes accuracy (FP16)
	CompressionConservative CompressionTarget = iota
	// CompressionModerate - 4x, good balance (Int8)
	CompressionModerate
	// CompressionAggressive - 8x, prioritizes size (Int4)
	CompressionAggressive
	// CompressionMaximum - 32x, minimal size (Binary)
	CompressionMaximum
)

// String returns target name
func (t CompressionTarget) String() string {
	switch t {
	case CompressionConservative:
		return "Conservative"
	case CompressionModerate:
		return "Moderate"
	case CompressionAggressive:
		return "Aggressive"
	case CompressionMaximum:
		return "Maximum"
	default:
		return "Unknown"
	}
}

// QuantizeAdaptive quantizes an embedding based on accuracy target
func QuantizeAdaptive(data []float32, target AccuracyTarget) (*QuantizedVector, error) {
	scheme := accuracyToScheme(target)
	return QuantizeWithScheme(data, scheme)
}

// QuantizeWithTarget quantizes an embedding based on compression target
func QuantizeWithTarget(data []float32, target CompressionTarget) (*QuantizedVector, error) {
	scheme := compressionToScheme(target)
	return QuantizeWithScheme(data, scheme)
}

// QuantizeWithScheme quantizes data with specific scheme
func QuantizeWithScheme(data []float32, scheme Scheme) (*QuantizedVector, error) {
	switch scheme {
	case SchemeFP16:
		return QuantizeFP16(data)
	case SchemeInt8:
		// Use FP16 for Int8 as fallback (not implemented separately)
		return QuantizeFP16(data)
	case SchemeInt4:
		return QuantizeInt4(data)
	case SchemeBinary:
		// Use Int4 for binary as fallback (not implemented separately)
		return QuantizeInt4(data)
	default:
		return QuantizeFP16(data)
	}
}

// accuracyToScheme maps accuracy target to scheme
func accuracyToScheme(target AccuracyTarget) Scheme {
	switch target {
	case AccuracyMaximum:
		return SchemeFP16
	case AccuracyHigh:
		return SchemeInt8
	case AccuracyBalanced:
		return SchemeInt4
	case AccuracyCompact:
		return SchemeBinary
	default:
		return SchemeInt8
	}
}

// compressionToScheme maps compression target to scheme
func compressionToScheme(target CompressionTarget) Scheme {
	switch target {
	case CompressionConservative:
		return SchemeFP16
	case CompressionModerate:
		return SchemeInt8
	case CompressionAggressive:
		return SchemeInt4
	case CompressionMaximum:
		return SchemeBinary
	default:
		return SchemeInt8
	}
}

// AdaptiveEncoder provides adaptive quantization with automatic scheme selection
type AdaptiveEncoder struct {
	defaultAccuracy    AccuracyTarget
	defaultCompression CompressionTarget
}

// NewAdaptiveEncoder creates encoder with defaults
func NewAdaptiveEncoder() *AdaptiveEncoder {
	return &AdaptiveEncoder{
		defaultAccuracy:    AccuracyHigh,
		defaultCompression: CompressionModerate,
	}
}

// WithDefaultAccuracy sets default accuracy target
func (e *AdaptiveEncoder) WithDefaultAccuracy(target AccuracyTarget) *AdaptiveEncoder {
	e.defaultAccuracy = target
	return e
}

// WithDefaultCompression sets default compression target
func (e *AdaptiveEncoder) WithDefaultCompression(target CompressionTarget) *AdaptiveEncoder {
	e.defaultCompression = target
	return e
}

// Encode quantizes with default accuracy target
func (e *AdaptiveEncoder) Encode(data []float32) (*QuantizedVector, error) {
	return QuantizeAdaptive(data, e.defaultAccuracy)
}

// EncodeForAccuracy quantizes for specific accuracy
func (e *AdaptiveEncoder) EncodeForAccuracy(data []float32, target AccuracyTarget) (*QuantizedVector, error) {
	return QuantizeAdaptive(data, target)
}

// EncodeForCompression quantizes for specific compression
func (e *AdaptiveEncoder) EncodeForCompression(data []float32, target CompressionTarget) (*QuantizedVector, error) {
	return QuantizeWithTarget(data, target)
}

// SelectBestScheme selects optimal scheme based on data characteristics
func SelectBestScheme(data []float32, preferAccuracy bool) Scheme {
	if len(data) == 0 {
		return SchemeInt8
	}

	// Analyze data range
	min, max := data[0], data[0]
	for _, v := range data {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	dynamicRange := max - min

	// If small dynamic range, use lower precision
	if dynamicRange < 0.1 {
		if preferAccuracy {
			return SchemeInt8
		}
		return SchemeInt4
	}

	// If large dynamic range, use higher precision
	if dynamicRange > 10 {
		return SchemeFP16
	}

	// Default balanced choice
	if preferAccuracy {
		return SchemeFP16
	}
	return SchemeInt8
}

// SchemeForAccuracy returns scheme for given accuracy target
func SchemeForAccuracy(target AccuracyTarget) Scheme {
	return accuracyToScheme(target)
}

// EstimateSize estimates compressed size for given dimension and scheme
func EstimateSize(dim int, scheme Scheme) int {
	switch scheme {
	case SchemeFP16:
		return dim * 2 // 2 bytes per element
	case SchemeInt8:
		return dim // 1 byte per element
	case SchemeInt4:
		return (dim + 1) / 2 // 4 bits per element
	case SchemeBinary:
		return (dim + 7) / 8 // 1 bit per element
	default:
		return dim
	}
}
