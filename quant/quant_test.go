package quant

import (
	"testing"
)

func TestFP16RoundTrip(t *testing.T) {
	original := []float32{0.1, 0.2, 0.3, 0.4, 0.5, -0.1, -0.5, 1.0, -1.0, 0.0}

	// Quantize
	qv, err := QuantizeFP16(original)
	if err != nil {
		t.Fatalf("QuantizeFP16 failed: %v", err)
	}

	t.Logf("FP16: %d values -> %d bytes (%.1fx compression)",
		len(original), len(qv.Data), float64(len(original)*4)/float64(len(qv.Data)))

	// Dequantize
	restored, err := DequantizeFP16(qv)
	if err != nil {
		t.Fatalf("DequantizeFP16 failed: %v", err)
	}

	// Check accuracy
	for i, orig := range original {
		diff := orig - restored[i]
		if diff < 0 {
			diff = -diff
		}
		if diff > 0.01 {
			t.Errorf("Value %d: orig=%f, restored=%f, diff=%f", i, orig, restored[i], diff)
		}
	}
}

func TestInt4RoundTrip(t *testing.T) {
	original := []float32{0.0, 0.25, 0.5, 0.75, 1.0}

	// Quantize
	qv, err := QuantizeInt4(original)
	if err != nil {
		t.Fatalf("QuantizeInt4 failed: %v", err)
	}

	t.Logf("Int4: %d values -> %d bytes (%.1fx compression)",
		len(original), len(qv.Data), float64(len(original)*4)/float64(len(qv.Data)))

	// Dequantize
	restored, err := DequantizeInt4(qv)
	if err != nil {
		t.Fatalf("DequantizeInt4 failed: %v", err)
	}

	// Int4 has lower precision
	for i, orig := range original {
		diff := orig - restored[i]
		if diff < 0 {
			diff = -diff
		}
		if diff > 0.15 {
			t.Errorf("Value %d: orig=%f, restored=%f, diff=%f", i, orig, restored[i], diff)
		}
	}
}

func TestAdaptiveQuantization(t *testing.T) {
	values := []float32{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8}

	targets := []AccuracyTarget{
		AccuracyMaximum,
		AccuracyHigh,
		AccuracyBalanced,
		AccuracyCompact,
	}

	expectedSchemes := []Scheme{
		SchemeFP16,
		SchemeInt8,
		SchemeInt4,
		SchemeBinary,
	}

	for i, target := range targets {
		scheme := SchemeForAccuracy(target)
		if scheme != expectedSchemes[i] {
			t.Errorf("Target %d: got scheme %s, want %s", target, scheme, expectedSchemes[i])
		}

		qv, err := QuantizeAdaptive(values, target)
		if err != nil {
			t.Errorf("QuantizeAdaptive(%d) failed: %v", target, err)
			continue
		}

		t.Logf("Target %d: scheme=%s, bytes=%d", target, qv.Scheme, len(qv.Data))
	}
}

func TestBatchQuantization(t *testing.T) {
	vectors := [][]float32{
		{0.1, 0.2, 0.3, 0.4},
		{0.5, 0.6, 0.7, 0.8},
		{0.9, 1.0, 0.0, -0.1},
	}

	bq := NewBatchQuantizer(SchemeFP16)
	results, err := bq.QuantizeBatch(vectors)
	if err != nil {
		t.Logf("Batch quantize warning: %v", err)
	}

	if len(results) != len(vectors) {
		t.Errorf("Result count = %d, want %d", len(results), len(vectors))
	}

	for i, qv := range results {
		if qv == nil {
			t.Errorf("Result %d is nil", i)
			continue
		}
		if qv.Dimension != len(vectors[i]) {
			t.Errorf("Result %d dimension = %d, want %d", i, qv.Dimension, len(vectors[i]))
		}
	}

	// Compute stats
	stats := ComputeBatchStats(results)
	t.Logf("Batch stats: vectors=%d, compression=%.1fx", stats.TotalVectors, stats.Compression)
}

func TestEstimateSize(t *testing.T) {
	dim := 1024

	tests := []struct {
		scheme Scheme
		expect int
	}{
		{SchemeFP16, 2048},  // 1024 * 2
		{SchemeInt8, 1024},  // 1024 * 1
		{SchemeInt4, 512},   // 1024 / 2
		{SchemeBinary, 128}, // 1024 / 8
	}

	for _, tt := range tests {
		size := EstimateSize(dim, tt.scheme)
		if size != tt.expect {
			t.Errorf("EstimateSize(%d, %s) = %d, want %d", dim, tt.scheme, size, tt.expect)
		}
	}
}
