// Package quant provides vector quantization for LNMP.
//
// This package corresponds to lnmp-quant in Rust.
package quant

// Scheme represents the quantization scheme
type Scheme string

const (
	SchemeFP16   Scheme = "FP16"
	SchemeInt8   Scheme = "Int8"
	SchemeInt4   Scheme = "Int4"
	SchemeBinary Scheme = "Binary"
)

// QuantizedVector represents a quantized vector
type QuantizedVector struct {
	Data      []byte  `json:"data"`
	Scheme    Scheme  `json:"scheme"`
	Scale     float64 `json:"scale"`
	ZeroPoint int     `json:"zero_point"`
	Dimension int     `json:"dimension"`
}

// Quantize quantizes a vector using the specified scheme
func Quantize(vec []float64, scheme Scheme) *QuantizedVector {
	if len(vec) == 0 {
		return nil
	}

	// Find min/max
	minVal, maxVal := vec[0], vec[0]
	for _, v := range vec {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	q := &QuantizedVector{
		Scheme:    scheme,
		Dimension: len(vec),
	}

	switch scheme {
	case SchemeInt8:
		q.Scale = (maxVal - minVal) / 255.0
		if q.Scale == 0 {
			q.Scale = 1.0
		}
		q.ZeroPoint = int(-minVal / q.Scale)

		q.Data = make([]byte, len(vec))
		for i, v := range vec {
			quantized := int((v-minVal)/q.Scale + 0.5)
			if quantized < 0 {
				quantized = 0
			}
			if quantized > 255 {
				quantized = 255
			}
			q.Data[i] = byte(quantized)
		}

	case SchemeBinary:
		numBytes := (len(vec) + 7) / 8
		q.Data = make([]byte, numBytes)
		q.Scale = 1.0
		q.ZeroPoint = 0

		for i, v := range vec {
			if v > 0 {
				q.Data[i/8] |= 1 << (7 - i%8)
			}
		}

	default:
		return Quantize(vec, SchemeInt8)
	}

	return q
}

// Dequantize converts a quantized vector back to float64
func Dequantize(q *QuantizedVector) []float64 {
	if q == nil {
		return nil
	}

	vec := make([]float64, q.Dimension)

	switch q.Scheme {
	case SchemeInt8:
		for i := 0; i < q.Dimension && i < len(q.Data); i++ {
			vec[i] = float64(q.Data[i])*q.Scale - float64(q.ZeroPoint)*q.Scale
		}

	case SchemeBinary:
		for i := 0; i < q.Dimension; i++ {
			byteIdx := i / 8
			bitIdx := 7 - i%8
			if byteIdx < len(q.Data) && (q.Data[byteIdx]&(1<<bitIdx)) != 0 {
				vec[i] = 1.0
			} else {
				vec[i] = -1.0
			}
		}

	default:
		return Dequantize(&QuantizedVector{
			Data:      q.Data,
			Scheme:    SchemeInt8,
			Scale:     q.Scale,
			ZeroPoint: q.ZeroPoint,
			Dimension: q.Dimension,
		})
	}

	return vec
}
