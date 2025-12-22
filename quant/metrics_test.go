// Package quant - Tests for metrics
package quant

import (
	"testing"
)

func TestQuantizationMetrics(t *testing.T) {
	t.Run("NewQuantizationMetrics", func(t *testing.T) {
		m := NewQuantizationMetrics(-1.0, 1.0, 0.05)
		if m.OriginalMin != -1.0 {
			t.Errorf("expected OriginalMin -1.0, got %f", m.OriginalMin)
		}
		if m.OriginalMax != 1.0 {
			t.Errorf("expected OriginalMax 1.0, got %f", m.OriginalMax)
		}
		if m.LossRatio != 0.05 {
			t.Errorf("expected LossRatio 0.05, got %f", m.LossRatio)
		}
	})

	t.Run("DynamicRange", func(t *testing.T) {
		m := NewQuantizationMetrics(-1.0, 1.0, 0.05)
		if m.DynamicRange() != 2.0 {
			t.Errorf("expected DynamicRange 2.0, got %f", m.DynamicRange())
		}
	})

	t.Run("WithMSE", func(t *testing.T) {
		m := NewQuantizationMetrics(0, 1.0, 0.01)
		m.WithMSE(0.001)
		if m.MSE != 0.001 {
			t.Errorf("expected MSE 0.001, got %f", m.MSE)
		}
		if m.PSNR == 0 {
			t.Error("PSNR should be calculated")
		}
	})

	t.Run("QualityLevel", func(t *testing.T) {
		m := NewQuantizationMetrics(0, 1.0, 0.01)

		m.PSNR = 65
		if m.QualityLevel() != QualityExcellent {
			t.Errorf("expected QualityExcellent for PSNR 65")
		}

		m.PSNR = 45
		if m.QualityLevel() != QualityGood {
			t.Errorf("expected QualityGood for PSNR 45")
		}

		m.PSNR = 35
		if m.QualityLevel() != QualityAcceptable {
			t.Errorf("expected QualityAcceptable for PSNR 35")
		}

		m.PSNR = 25
		if m.QualityLevel() != QualityPoor {
			t.Errorf("expected QualityPoor for PSNR 25")
		}
	})

	t.Run("QualityLevelString", func(t *testing.T) {
		if QualityExcellent.String() != "Excellent (>60dB)" {
			t.Error("QualityExcellent string mismatch")
		}
		if QualityGood.String() != "Good (40-60dB)" {
			t.Error("QualityGood string mismatch")
		}
	})
}

func TestComputeQuantizationMetrics(t *testing.T) {
	t.Run("FP16Metrics", func(t *testing.T) {
		original := []float32{0.1, 0.5, 0.9, -0.3}
		qv, _ := QuantizeFP16(original)

		metrics := ComputeQuantizationMetrics(original, qv)
		if metrics == nil {
			t.Fatal("metrics should not be nil")
		}

		if metrics.OriginalMin != -0.3 {
			t.Errorf("expected min -0.3, got %f", metrics.OriginalMin)
		}
		if metrics.OriginalMax != 0.9 {
			t.Errorf("expected max 0.9, got %f", metrics.OriginalMax)
		}
		if metrics.CompressionRatio < 1.9 || metrics.CompressionRatio > 2.1 {
			t.Errorf("expected compression ~2x for FP16, got %f", metrics.CompressionRatio)
		}
	})

	t.Run("Int4Metrics", func(t *testing.T) {
		original := []float32{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8}
		qv, _ := QuantizeInt4(original)

		metrics := ComputeQuantizationMetrics(original, qv)
		if metrics == nil {
			t.Fatal("metrics should not be nil")
		}

		if metrics.CompressionRatio < 7.5 || metrics.CompressionRatio > 8.5 {
			t.Errorf("expected compression ~8x for Int4, got %f", metrics.CompressionRatio)
		}
	})

	t.Run("EmptyInput", func(t *testing.T) {
		metrics := ComputeQuantizationMetrics([]float32{}, nil)
		if metrics != nil {
			t.Error("metrics should be nil for empty input")
		}
	})
}

func TestComputeExactMSE(t *testing.T) {
	t.Run("FP16MSE", func(t *testing.T) {
		original := []float32{1.0, 2.0, 3.0, 4.0}
		qv, _ := QuantizeFP16(original)

		mse := ComputeExactMSE(original, qv)
		if mse < 0 {
			t.Error("MSE should not be negative")
		}
		if mse > 0.01 {
			t.Errorf("FP16 MSE should be very small, got %f", mse)
		}
	})
}
