// Package quant - FP16 Half-precision quantization
package quant

import (
	"encoding/binary"
	"errors"
	"math"
)

// FP16 errors
var (
	ErrEmptyVector = errors.New("cannot quantize empty vector")
	ErrInvalidFP16 = errors.New("invalid FP16 data length")
	ErrWrongScheme = errors.New("wrong quantization scheme")
)

// QuantizeFP16 quantizes f32 vector to FP16 (2x compression)
func QuantizeFP16(values []float32) (*QuantizedVector, error) {
	if len(values) == 0 {
		return nil, ErrEmptyVector
	}

	// Each f16 is 2 bytes
	data := make([]byte, len(values)*2)
	for i, v := range values {
		fp16 := float32ToFP16(v)
		binary.LittleEndian.PutUint16(data[i*2:], fp16)
	}

	return &QuantizedVector{
		Dimension: len(values),
		Scheme:    SchemeFP16,
		Scale:     1.0,
		ZeroPoint: 0,
		Data:      data,
	}, nil
}

// DequantizeFP16 restores f32 vector from FP16
func DequantizeFP16(qv *QuantizedVector) ([]float32, error) {
	if qv.Scheme != SchemeFP16 {
		return nil, ErrWrongScheme
	}

	dim := qv.Dimension
	if len(qv.Data) != dim*2 {
		return nil, ErrInvalidFP16
	}

	values := make([]float32, dim)
	for i := 0; i < dim; i++ {
		fp16 := binary.LittleEndian.Uint16(qv.Data[i*2:])
		values[i] = fp16ToFloat32(fp16)
	}

	return values, nil
}

// FP16 conversion functions using IEEE 754 half-precision format
func float32ToFP16(f float32) uint16 {
	bits := math.Float32bits(f)
	sign := (bits >> 31) & 1
	exp := (bits >> 23) & 0xFF
	mant := bits & 0x7FFFFF

	// Handle special cases
	if exp == 0xFF {
		// Inf or NaN
		if mant != 0 {
			return uint16(sign<<15 | 0x7FFF) // NaN
		}
		return uint16(sign<<15 | 0x7C00) // Inf
	}

	// Bias conversion: f32 bias=127, f16 bias=15
	newExp := int(exp) - 127 + 15

	if newExp >= 31 {
		// Overflow -> Inf
		return uint16(sign<<15 | 0x7C00)
	}
	if newExp <= 0 {
		// Underflow / denormal
		if newExp < -10 {
			return uint16(sign << 15) // Zero
		}
		// Denormal
		mant |= 0x800000
		shift := uint(14 - newExp)
		mant >>= shift
		return uint16(sign<<15 | (mant >> 13))
	}

	// Normal number
	return uint16(sign<<15 | uint32(newExp)<<10 | (mant >> 13))
}

func fp16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) & 1
	exp := uint32(h>>10) & 0x1F
	mant := uint32(h) & 0x3FF

	var f32 uint32

	if exp == 0 {
		if mant == 0 {
			// Zero
			f32 = sign << 31
		} else {
			// Denormal -> normalize
			exp = 1
			for (mant & 0x400) == 0 {
				mant <<= 1
				exp--
			}
			mant &= 0x3FF
			f32 = sign<<31 | (exp+127-15)<<23 | mant<<13
		}
	} else if exp == 31 {
		// Inf or NaN
		if mant == 0 {
			f32 = sign<<31 | 0x7F800000 // Inf
		} else {
			f32 = sign<<31 | 0x7FC00000 // NaN
		}
	} else {
		// Normal
		f32 = sign<<31 | (exp+127-15)<<23 | mant<<13
	}

	return math.Float32frombits(f32)
}
