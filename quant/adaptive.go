// Package quant - Adaptive quantization selection
package quant

// AccuracyTarget for adaptive quantization
type AccuracyTarget int

const (
	// AccuracyMaximum ~99.9%, uses FP16 (2x)
	AccuracyMaximum AccuracyTarget = iota
	// AccuracyHigh ~99%, uses Int8 (4x)
	AccuracyHigh
	// AccuracyBalanced ~95-97%, uses Int4 (8x)
	AccuracyBalanced
	// AccuracyCompact ~85-90%, uses Binary (32x)
	AccuracyCompact
)

// CompressionTarget for adaptive quantization
type CompressionTarget int

const (
	// CompressionConservative 2x (FP16)
	CompressionConservative CompressionTarget = iota
	// CompressionModerate 4x (Int8)
	CompressionModerate
	// CompressionAggressive 8x (Int4)
	CompressionAggressive
	// CompressionMaximum 32x (Binary)
	CompressionMaximum
)

// SchemeForAccuracy returns scheme for accuracy target
func SchemeForAccuracy(target AccuracyTarget) Scheme {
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

// SchemeForCompression returns scheme for compression target
func SchemeForCompression(target CompressionTarget) Scheme {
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

// QuantizeAdaptive quantizes with accuracy target
func QuantizeAdaptive(values []float32, target AccuracyTarget) (*QuantizedVector, error) {
	scheme := SchemeForAccuracy(target)
	return QuantizeWithScheme(values, scheme)
}

// QuantizeForCompression quantizes with compression target
func QuantizeForCompression(values []float32, target CompressionTarget) (*QuantizedVector, error) {
	scheme := SchemeForCompression(target)
	return QuantizeWithScheme(values, scheme)
}

// QuantizeWithScheme selects and applies scheme
func QuantizeWithScheme(values []float32, scheme Scheme) (*QuantizedVector, error) {
	switch scheme {
	case SchemeFP16:
		return QuantizeFP16(values)
	case SchemeInt4:
		return QuantizeInt4(values)
	default:
		// Convert to float64 for existing Quantize
		f64 := make([]float64, len(values))
		for i, v := range values {
			f64[i] = float64(v)
		}
		return Quantize(f64, scheme), nil
	}
}

// RecommendScheme suggests scheme based on vector properties
func RecommendScheme(values []float32, prioritizeSpeed bool) Scheme {
	if len(values) == 0 {
		return SchemeInt8
	}

	// For speed, use Int8 (simpler math)
	if prioritizeSpeed {
		return SchemeInt8
	}

	// Large vectors benefit from higher compression
	if len(values) > 1024 {
		return SchemeInt4
	}

	// Default to balanced
	return SchemeInt8
}

// EstimateSize returns expected bytes for scheme
func EstimateSize(dimension int, scheme Scheme) int {
	switch scheme {
	case SchemeFP16:
		return dimension * 2
	case SchemeInt8:
		return dimension
	case SchemeInt4:
		return (dimension + 1) / 2
	case SchemeBinary:
		return (dimension + 7) / 8
	default:
		return dimension
	}
}
