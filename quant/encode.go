// Package quant - Generic encode interface (matches encode.rs)
package quant

// Encoder provides unified quantization encoding
type Encoder struct {
	scheme Scheme
	config *QuantConfig
}

// QuantConfig for encoding
type QuantConfig struct {
	Scheme     Scheme
	Scale      float64
	ZeroPoint  int
	MinValue   float64
	MaxValue   float64
	TargetBits int
}

// NewQuantEncoder creates encoder with scheme
func NewQuantEncoder(scheme Scheme) *Encoder {
	return &Encoder{
		scheme: scheme,
		config: &QuantConfig{
			Scheme:     scheme,
			TargetBits: schemeBits(scheme),
		},
	}
}

// WithConfig sets custom config
func (e *Encoder) WithConfig(cfg *QuantConfig) *Encoder {
	e.config = cfg
	return e
}

// Encode quantizes float32 vector
func (e *Encoder) Encode(data []float32) (*QuantizedVector, error) {
	switch e.scheme {
	case SchemeFP16:
		return QuantizeFP16(data)
	case SchemeInt4:
		return QuantizeInt4(data)
	default:
		// Fallback to FP16
		return QuantizeFP16(data)
	}
}

// EncodeFloat64 quantizes float64 vector
func (e *Encoder) EncodeFloat64(data []float64) (*QuantizedVector, error) {
	// Convert to float32 and use scheme
	f32 := make([]float32, len(data))
	for i, v := range data {
		f32[i] = float32(v)
	}
	return e.Encode(f32)
}

// EncodeBatch quantizes multiple vectors
func (e *Encoder) EncodeBatch(vectors [][]float32) ([]*QuantizedVector, error) {
	result := make([]*QuantizedVector, len(vectors))
	for i, vec := range vectors {
		qv, err := e.Encode(vec)
		if err != nil {
			return nil, err
		}
		result[i] = qv
	}
	return result, nil
}

// Helper to get bits per element
func schemeBits(s Scheme) int {
	switch s {
	case SchemeFP16:
		return 16
	case SchemeInt8:
		return 8
	case SchemeInt4:
		return 4
	case SchemeBinary:
		return 1
	default:
		return 8
	}
}
