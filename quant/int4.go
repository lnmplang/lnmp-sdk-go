// Package quant - QInt4: 4-bit quantization with nibble packing
package quant

import (
	"errors"
)

// Int4 errors
var (
	ErrEmptyInt4Vector = errors.New("cannot quantize empty vector")
	ErrInvalidInt4Data = errors.New("invalid Int4 data length")
	ErrWrongInt4Scheme = errors.New("wrong quantization scheme for Int4")
)

// QuantizeInt4 quantizes f32 vector to 4-bit (8x compression)
// Two values are packed into each byte (nibble packing)
func QuantizeInt4(values []float32) (*QuantizedVector, error) {
	if len(values) == 0 {
		return nil, ErrEmptyInt4Vector
	}

	// Find min and max
	minVal, maxVal := values[0], values[0]
	for _, v := range values {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	// Calculate scale for 4-bit range [0, 15]
	scale := float64(1.0)
	if maxVal-minVal > 1e-10 {
		scale = float64(maxVal-minVal) / 15.0
	}

	invScale := 1.0 / scale

	// Pack 2 values per byte
	numBytes := (len(values) + 1) / 2
	data := make([]byte, numBytes)

	for i := 0; i < len(values); i += 2 {
		// Quantize first value to [0,15]
		normalized1 := float64(values[i]-minVal) * invScale
		val1 := byte(normalized1 + 0.5)
		if val1 > 15 {
			val1 = 15
		}

		// Quantize second value (or 0 if odd dimension)
		val2 := byte(0)
		if i+1 < len(values) {
			normalized2 := float64(values[i+1]-minVal) * invScale
			val2 = byte(normalized2 + 0.5)
			if val2 > 15 {
				val2 = 15
			}
		}

		// Pack: high nibble = val1, low nibble = val2
		data[i/2] = (val1 << 4) | val2
	}

	return &QuantizedVector{
		Dimension: len(values),
		Scheme:    SchemeInt4,
		Scale:     scale,
		ZeroPoint: int(minVal * 1000), // Store minVal encoded
		Data:      data,
	}, nil
}

// DequantizeInt4 restores f32 vector from 4-bit packed
func DequantizeInt4(qv *QuantizedVector) ([]float32, error) {
	if qv.Scheme != SchemeInt4 {
		return nil, ErrWrongInt4Scheme
	}

	dim := qv.Dimension
	minVal := float32(qv.ZeroPoint) / 1000.0
	scale := float32(qv.Scale)

	values := make([]float32, 0, dim)

	for _, packed := range qv.Data {
		// Extract high nibble
		val1 := (packed >> 4) & 0x0F
		restored1 := float32(val1)*scale + minVal
		values = append(values, restored1)

		// Extract low nibble if not past dimension
		if len(values) < dim {
			val2 := packed & 0x0F
			restored2 := float32(val2)*scale + minVal
			values = append(values, restored2)
		}
	}

	// Truncate to exact dimension
	if len(values) > dim {
		values = values[:dim]
	}

	return values, nil
}

// CompressionRatioInt4 returns 8x for valid Int4 vectors
func CompressionRatioInt4(dimension int) float64 {
	if dimension == 0 {
		return 0
	}
	originalBytes := dimension * 4 // float32
	packedBytes := (dimension + 1) / 2
	return float64(originalBytes) / float64(packedBytes)
}
