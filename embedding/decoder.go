// Package embedding - Embedding Decoder (matches decoder.rs)
package embedding

import (
	"encoding/binary"
	"errors"
	"io"
	"unsafe"
)

// EmbeddingType represents the data type of embedding values
type EmbeddingType byte

const (
	// TypeF32 - 32-bit float
	TypeF32 EmbeddingType = 0x01
	// TypeF16 - 16-bit float (half precision)
	TypeF16 EmbeddingType = 0x02
	// TypeI8 - 8-bit signed integer
	TypeI8 EmbeddingType = 0x03
	// TypeU8 - 8-bit unsigned integer
	TypeU8 EmbeddingType = 0x04
	// TypeBinary - 1-bit binary
	TypeBinary EmbeddingType = 0x05
)

// String returns type name
func (t EmbeddingType) String() string {
	switch t {
	case TypeF32:
		return "F32"
	case TypeF16:
		return "F16"
	case TypeI8:
		return "I8"
	case TypeU8:
		return "U8"
	case TypeBinary:
		return "Binary"
	default:
		return "Unknown"
	}
}

// BytesPerElement returns bytes per element for this type
func (t EmbeddingType) BytesPerElement() int {
	switch t {
	case TypeF32:
		return 4
	case TypeF16:
		return 2
	case TypeI8, TypeU8:
		return 1
	case TypeBinary:
		return 0 // Bit-packed
	default:
		return 0
	}
}

// DecodedVector represents a decoded embedding vector
type DecodedVector struct {
	Dim        uint16
	Type       EmbeddingType
	Similarity byte
	Data       []byte
}

// BinaryDecoder decodes binary embedding data
type BinaryDecoder struct{}

// NewBinaryDecoder creates a new binary decoder
func NewBinaryDecoder() *BinaryDecoder {
	return &BinaryDecoder{}
}

// Decode decodes binary data to a DecodedVector
func (d *BinaryDecoder) Decode(data []byte) (*DecodedVector, error) {
	if len(data) < 4 {
		return nil, errors.New("data too short: need at least 4 bytes for header")
	}

	// Read header: dim (2 bytes) + dtype (1 byte) + similarity (1 byte)
	dim := binary.LittleEndian.Uint16(data[0:2])
	dtype := EmbeddingType(data[2])
	similarity := data[3]

	// Validate dtype
	if dtype < TypeF32 || dtype > TypeBinary {
		return nil, errors.New("invalid dtype byte")
	}

	// Extract vector data
	vectorData := make([]byte, len(data)-4)
	copy(vectorData, data[4:])

	return &DecodedVector{
		Dim:        dim,
		Type:       dtype,
		Similarity: similarity,
		Data:       vectorData,
	}, nil
}

// DecodeToFloat64 decodes and converts to float64 slice
func (d *BinaryDecoder) DecodeToFloat64(data []byte) ([]float64, error) {
	vec, err := d.Decode(data)
	if err != nil {
		return nil, err
	}

	switch vec.Type {
	case TypeF32:
		return d.decodeF32Vec(vec)
	case TypeF16:
		return d.decodeF16Vec(vec)
	case TypeI8:
		return d.decodeI8Vec(vec)
	case TypeU8:
		return d.decodeU8Vec(vec)
	default:
		return nil, errors.New("unsupported embedding type")
	}
}

func (d *BinaryDecoder) decodeF32Vec(vec *DecodedVector) ([]float64, error) {
	if len(vec.Data) < int(vec.Dim)*4 {
		return nil, errors.New("data too short for F32")
	}

	result := make([]float64, vec.Dim)
	for i := uint16(0); i < vec.Dim; i++ {
		bits := binary.LittleEndian.Uint32(vec.Data[i*4:])
		result[i] = float64(float32FromBits(bits))
	}
	return result, nil
}

func (d *BinaryDecoder) decodeF16Vec(vec *DecodedVector) ([]float64, error) {
	if len(vec.Data) < int(vec.Dim)*2 {
		return nil, errors.New("data too short for F16")
	}

	result := make([]float64, vec.Dim)
	for i := uint16(0); i < vec.Dim; i++ {
		bits := binary.LittleEndian.Uint16(vec.Data[i*2:])
		result[i] = float64(bits) / 65535.0
	}
	return result, nil
}

func (d *BinaryDecoder) decodeI8Vec(vec *DecodedVector) ([]float64, error) {
	if len(vec.Data) < int(vec.Dim) {
		return nil, errors.New("data too short for I8")
	}

	result := make([]float64, vec.Dim)
	for i := uint16(0); i < vec.Dim; i++ {
		result[i] = float64(int8(vec.Data[i])) / 127.0
	}
	return result, nil
}

func (d *BinaryDecoder) decodeU8Vec(vec *DecodedVector) ([]float64, error) {
	if len(vec.Data) < int(vec.Dim) {
		return nil, errors.New("data too short for U8")
	}

	result := make([]float64, vec.Dim)
	for i := uint16(0); i < vec.Dim; i++ {
		result[i] = float64(vec.Data[i]) / 255.0
	}
	return result, nil
}

func float32FromBits(b uint32) float32 {
	return *(*float32)(unsafe.Pointer(&b))
}

// StreamBinaryDecoder decodes embeddings from a stream
type StreamBinaryDecoder struct {
	reader io.Reader
}

// NewStreamBinaryDecoder creates a stream decoder
func NewStreamBinaryDecoder(r io.Reader) *StreamBinaryDecoder {
	return &StreamBinaryDecoder{reader: r}
}

// ReadNext reads the next embedding from the stream
func (s *StreamBinaryDecoder) ReadNext() (*DecodedVector, error) {
	header := make([]byte, 4)
	if _, err := io.ReadFull(s.reader, header); err != nil {
		return nil, err
	}

	dim := binary.LittleEndian.Uint16(header[0:2])
	dtype := EmbeddingType(header[2])
	similarity := header[3]

	var dataSize int
	switch dtype {
	case TypeF32:
		dataSize = int(dim) * 4
	case TypeF16:
		dataSize = int(dim) * 2
	case TypeI8, TypeU8:
		dataSize = int(dim)
	case TypeBinary:
		dataSize = (int(dim) + 7) / 8
	default:
		return nil, errors.New("unknown dtype")
	}

	data := make([]byte, dataSize)
	if _, err := io.ReadFull(s.reader, data); err != nil {
		return nil, err
	}

	return &DecodedVector{
		Dim:        dim,
		Type:       dtype,
		Similarity: similarity,
		Data:       data,
	}, nil
}
