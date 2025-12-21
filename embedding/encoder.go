// Package embedding - Binary encoding for embeddings
package embedding

import (
	"encoding/binary"
	"errors"
	"math"
)

// Encoder encodes vectors to binary format
type Encoder struct {
	Precision int // Float precision (16, 32, 64)
}

// NewEncoder creates default encoder (32-bit)
func NewEncoder() *Encoder {
	return &Encoder{Precision: 32}
}

// Encode converts vector to bytes
func (e *Encoder) Encode(v *Vector) ([]byte, error) {
	if v == nil || len(v.Data) == 0 {
		return nil, errors.New("empty vector")
	}

	switch e.Precision {
	case 16:
		return e.encodeF16(v.Data)
	case 32:
		return e.encodeF32(v.Data)
	case 64:
		return e.encodeF64(v.Data)
	default:
		return e.encodeF32(v.Data)
	}
}

func (e *Encoder) encodeF16(data []float64) ([]byte, error) {
	buf := make([]byte, len(data)*2)
	for i, v := range data {
		f16 := float32ToFP16(float32(v))
		binary.LittleEndian.PutUint16(buf[i*2:], f16)
	}
	return buf, nil
}

func (e *Encoder) encodeF32(data []float64) ([]byte, error) {
	buf := make([]byte, len(data)*4)
	for i, v := range data {
		bits := math.Float32bits(float32(v))
		binary.LittleEndian.PutUint32(buf[i*4:], bits)
	}
	return buf, nil
}

func (e *Encoder) encodeF64(data []float64) ([]byte, error) {
	buf := make([]byte, len(data)*8)
	for i, v := range data {
		bits := math.Float64bits(v)
		binary.LittleEndian.PutUint64(buf[i*8:], bits)
	}
	return buf, nil
}

// Decoder decodes vectors from binary
type Decoder struct {
	Precision int
}

// NewDecoder creates default decoder
func NewDecoder() *Decoder {
	return &Decoder{Precision: 32}
}

// Decode converts bytes to vector
func (d *Decoder) Decode(data []byte) (*Vector, error) {
	switch d.Precision {
	case 16:
		return d.decodeF16(data)
	case 32:
		return d.decodeF32(data)
	case 64:
		return d.decodeF64(data)
	default:
		return d.decodeF32(data)
	}
}

func (d *Decoder) decodeF16(data []byte) (*Vector, error) {
	if len(data)%2 != 0 {
		return nil, errors.New("invalid F16 data length")
	}
	vals := make([]float64, len(data)/2)
	for i := 0; i < len(vals); i++ {
		f16 := binary.LittleEndian.Uint16(data[i*2:])
		vals[i] = float64(fp16ToFloat32(f16))
	}
	return NewVector(vals), nil
}

func (d *Decoder) decodeF32(data []byte) (*Vector, error) {
	if len(data)%4 != 0 {
		return nil, errors.New("invalid F32 data length")
	}
	vals := make([]float64, len(data)/4)
	for i := 0; i < len(vals); i++ {
		bits := binary.LittleEndian.Uint32(data[i*4:])
		vals[i] = float64(math.Float32frombits(bits))
	}
	return NewVector(vals), nil
}

func (d *Decoder) decodeF64(data []byte) (*Vector, error) {
	if len(data)%8 != 0 {
		return nil, errors.New("invalid F64 data length")
	}
	vals := make([]float64, len(data)/8)
	for i := 0; i < len(vals); i++ {
		bits := binary.LittleEndian.Uint64(data[i*8:])
		vals[i] = math.Float64frombits(bits)
	}
	return NewVector(vals), nil
}

// FP16 conversion helpers
func float32ToFP16(f float32) uint16 {
	bits := math.Float32bits(f)
	sign := (bits >> 31) & 1
	exp := (bits >> 23) & 0xFF
	mant := bits & 0x7FFFFF

	if exp == 0xFF {
		if mant != 0 {
			return uint16(sign<<15 | 0x7FFF)
		}
		return uint16(sign<<15 | 0x7C00)
	}

	newExp := int(exp) - 127 + 15
	if newExp >= 31 {
		return uint16(sign<<15 | 0x7C00)
	}
	if newExp <= 0 {
		return uint16(sign << 15)
	}

	return uint16(sign<<15 | uint32(newExp)<<10 | (mant >> 13))
}

func fp16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) & 1
	exp := uint32(h>>10) & 0x1F
	mant := uint32(h) & 0x3FF

	var f32 uint32
	if exp == 0 {
		if mant == 0 {
			f32 = sign << 31
		} else {
			exp = 1
			for (mant & 0x400) == 0 {
				mant <<= 1
				exp--
			}
			mant &= 0x3FF
			f32 = sign<<31 | (exp+127-15)<<23 | mant<<13
		}
	} else if exp == 31 {
		if mant == 0 {
			f32 = sign<<31 | 0x7F800000
		} else {
			f32 = sign<<31 | 0x7FC00000
		}
	} else {
		f32 = sign<<31 | (exp+127-15)<<23 | mant<<13
	}

	return math.Float32frombits(f32)
}
