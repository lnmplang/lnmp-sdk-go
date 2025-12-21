// Package quant - Binary encoding for quantized vectors (matches binary.rs)
package quant

import (
	"encoding/binary"
	"errors"
	"math"
)

// BinaryEncoder encodes quantized vectors to binary format
type BinaryEncoder struct{}

// NewQuantBinaryEncoder creates new encoder
func NewQuantBinaryEncoder() *BinaryEncoder {
	return &BinaryEncoder{}
}

// schemeToInt maps scheme string to byte
func schemeToInt(s Scheme) byte {
	switch s {
	case SchemeFP16:
		return 1
	case SchemeInt8:
		return 2
	case SchemeInt4:
		return 3
	case SchemeBinary:
		return 4
	default:
		return 0
	}
}

// intToScheme maps byte to scheme string
func intToScheme(b byte) Scheme {
	switch b {
	case 1:
		return SchemeFP16
	case 2:
		return SchemeInt8
	case 3:
		return SchemeInt4
	case 4:
		return SchemeBinary
	default:
		return SchemeInt8
	}
}

// Encode encodes a quantized vector to bytes
func (e *BinaryEncoder) Encode(qv *QuantizedVector) ([]byte, error) {
	if qv == nil {
		return nil, errors.New("nil quantized vector")
	}

	// Header: scheme(1) + dimension(4) + scale(8) + zero_point(4) = 17 bytes
	headerSize := 17
	totalSize := headerSize + len(qv.Data)

	buf := make([]byte, totalSize)
	buf[0] = schemeToInt(qv.Scheme)
	binary.LittleEndian.PutUint32(buf[1:5], uint32(qv.Dimension))
	binary.LittleEndian.PutUint64(buf[5:13], math.Float64bits(qv.Scale))
	binary.LittleEndian.PutUint32(buf[13:17], uint32(qv.ZeroPoint))
	copy(buf[17:], qv.Data)

	return buf, nil
}

// BinaryQuantDecoder decodes quantized vectors from binary
type BinaryQuantDecoder struct{}

// NewQuantBinaryDecoder creates new decoder
func NewQuantBinaryDecoder() *BinaryQuantDecoder {
	return &BinaryQuantDecoder{}
}

// Decode decodes bytes to quantized vector
func (d *BinaryQuantDecoder) Decode(data []byte) (*QuantizedVector, error) {
	if len(data) < 17 {
		return nil, errors.New("insufficient data for header")
	}

	scheme := intToScheme(data[0])
	dimension := int(binary.LittleEndian.Uint32(data[1:5]))
	scale := math.Float64frombits(binary.LittleEndian.Uint64(data[5:13]))
	zeroPoint := int(binary.LittleEndian.Uint32(data[13:17]))

	qv := &QuantizedVector{
		Scheme:    scheme,
		Dimension: dimension,
		Scale:     scale,
		ZeroPoint: zeroPoint,
		Data:      make([]byte, len(data)-17),
	}
	copy(qv.Data, data[17:])

	return qv, nil
}

// Metrics for quantization quality
type QuantMetrics struct {
	OriginalSize  int
	QuantizedSize int
	CompressionX  float64
	MaxError      float64
	MeanError     float64
	RMSError      float64
}

// ComputeMetrics calculates quantization metrics
func ComputeMetrics(original []float32, qv *QuantizedVector) *QuantMetrics {
	if qv == nil || len(original) == 0 {
		return nil
	}

	// Dequantize
	var restored []float32
	switch qv.Scheme {
	case SchemeFP16:
		restored, _ = DequantizeFP16(qv)
	case SchemeInt4:
		restored, _ = DequantizeInt4(qv)
	default:
		f64 := Dequantize(qv)
		restored = make([]float32, len(f64))
		for i, v := range f64 {
			restored[i] = float32(v)
		}
	}

	if len(restored) != len(original) {
		return nil
	}

	var maxErr, sumErr, sumSqErr float64
	for i := range original {
		diff := float64(original[i] - restored[i])
		if diff < 0 {
			diff = -diff
		}
		if diff > maxErr {
			maxErr = diff
		}
		sumErr += diff
		sumSqErr += diff * diff
	}

	n := float64(len(original))
	return &QuantMetrics{
		OriginalSize:  len(original) * 4,
		QuantizedSize: len(qv.Data),
		CompressionX:  float64(len(original)*4) / float64(len(qv.Data)),
		MaxError:      maxErr,
		MeanError:     sumErr / n,
		RMSError:      math.Sqrt(sumSqErr / n),
	}
}
