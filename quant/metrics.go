// Package quant - Quantization metrics (matches metrics.rs)
package quant

import "math"

// QuantizationMetrics contains quality and debug info for quantization
type QuantizationMetrics struct {
	// OriginalMin is the minimum value in original embedding
	OriginalMin float32
	// OriginalMax is the maximum value in original embedding
	OriginalMax float32
	// LossRatio is approximate information loss (0.0 = no loss, 1.0 = complete loss)
	LossRatio float32
	// MSE is mean squared error between original and dequantized
	MSE float32
	// PSNR is peak signal-to-noise ratio in dB
	PSNR float32
	// CompressionRatio is original_size / compressed_size
	CompressionRatio float32
}

// NewQuantizationMetrics creates metrics from original data
func NewQuantizationMetrics(originalMin, originalMax, lossRatio float32) *QuantizationMetrics {
	return &QuantizationMetrics{
		OriginalMin: originalMin,
		OriginalMax: originalMax,
		LossRatio:   lossRatio,
	}
}

// DynamicRange returns the dynamic range of original data
func (m *QuantizationMetrics) DynamicRange() float32 {
	return m.OriginalMax - m.OriginalMin
}

// WithMSE sets MSE and calculates PSNR
func (m *QuantizationMetrics) WithMSE(mse float32) *QuantizationMetrics {
	m.MSE = mse
	if mse > 0 {
		maxVal := m.OriginalMax
		if -m.OriginalMin > maxVal {
			maxVal = -m.OriginalMin
		}
		m.PSNR = 20*float32(math.Log10(float64(maxVal))) - 10*float32(math.Log10(float64(mse)))
	}
	return m
}

// ComputeQuantizationMetrics calculates metrics for a quantization operation
func ComputeQuantizationMetrics(original []float32, qv *QuantizedVector) *QuantizationMetrics {
	if len(original) == 0 || qv == nil {
		return nil
	}

	// Find min/max
	min := original[0]
	max := original[0]
	for _, v := range original {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	// Calculate compression ratio
	originalSize := len(original) * 4 // float32 = 4 bytes
	compressedSize := len(qv.Data)
	compressionRatio := float32(originalSize) / float32(compressedSize)

	// Estimate loss ratio based on scheme
	var lossRatio float32
	switch qv.Scheme {
	case SchemeFP16:
		lossRatio = 0.001 // ~0.1% loss
	case SchemeInt8:
		lossRatio = 0.01 // ~1% loss
	case SchemeInt4:
		lossRatio = 0.05 // ~5% loss
	case SchemeBinary:
		lossRatio = 0.15 // ~15% loss
	default:
		lossRatio = 0.01
	}

	return &QuantizationMetrics{
		OriginalMin:      min,
		OriginalMax:      max,
		LossRatio:        lossRatio,
		CompressionRatio: compressionRatio,
	}
}

// ComputeExactMSE calculates exact MSE by dequantizing and comparing
func ComputeExactMSE(original []float32, qv *QuantizedVector) float32 {
	decoder := NewQuantDecoder()
	dequantized, err := decoder.Decode(qv)
	if err != nil || len(dequantized) != len(original) {
		return -1
	}

	var sumSqErr float64
	for i, orig := range original {
		diff := float64(orig - dequantized[i])
		sumSqErr += diff * diff
	}

	return float32(sumSqErr / float64(len(original)))
}

// QualityLevel represents quantization quality tier
type QualityLevel int

const (
	// QualityExcellent - PSNR > 60dB
	QualityExcellent QualityLevel = iota
	// QualityGood - PSNR > 40dB
	QualityGood
	// QualityAcceptable - PSNR > 30dB
	QualityAcceptable
	// QualityPoor - PSNR <= 30dB
	QualityPoor
)

// QualityLevel returns quality tier based on PSNR
func (m *QuantizationMetrics) QualityLevel() QualityLevel {
	switch {
	case m.PSNR > 60:
		return QualityExcellent
	case m.PSNR > 40:
		return QualityGood
	case m.PSNR > 30:
		return QualityAcceptable
	default:
		return QualityPoor
	}
}

// String returns human-readable quality description
func (q QualityLevel) String() string {
	switch q {
	case QualityExcellent:
		return "Excellent (>60dB)"
	case QualityGood:
		return "Good (40-60dB)"
	case QualityAcceptable:
		return "Acceptable (30-40dB)"
	case QualityPoor:
		return "Poor (<30dB)"
	default:
		return "Unknown"
	}
}
