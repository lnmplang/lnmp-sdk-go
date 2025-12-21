// Package quant - Generic decode interface (matches decode.rs)
package quant

// Decoder provides unified quantization decoding
type Decoder struct{}

// NewQuantDecoder creates decoder
func NewQuantDecoder() *Decoder {
	return &Decoder{}
}

// Decode dequantizes to float32
func (d *Decoder) Decode(qv *QuantizedVector) ([]float32, error) {
	if qv == nil {
		return nil, NewDimensionError(0, 0)
	}

	switch qv.Scheme {
	case SchemeFP16:
		return DequantizeFP16(qv)
	case SchemeInt4:
		return DequantizeInt4(qv)
	default:
		// Generic dequantization
		f64 := Dequantize(qv)
		return toFloat32(f64), nil
	}
}

// DecodeToFloat64 dequantizes to float64
func (d *Decoder) DecodeToFloat64(qv *QuantizedVector) ([]float64, error) {
	if qv == nil {
		return nil, NewDimensionError(0, 0)
	}
	return Dequantize(qv), nil
}

// DecodeBatch dequantizes multiple vectors
func (d *Decoder) DecodeBatch(qvs []*QuantizedVector) ([][]float32, error) {
	result := make([][]float32, len(qvs))
	for i, qv := range qvs {
		decoded, err := d.Decode(qv)
		if err != nil {
			return nil, err
		}
		result[i] = decoded
	}
	return result, nil
}

func toFloat32(f64 []float64) []float32 {
	result := make([]float32, len(f64))
	for i, v := range f64 {
		result[i] = float32(v)
	}
	return result
}
