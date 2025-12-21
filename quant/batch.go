// Package quant - Batch quantization operations
package quant

// BatchQuantizer handles multiple vectors
type BatchQuantizer struct {
	Scheme Scheme
}

// NewBatchQuantizer creates batch quantizer
func NewBatchQuantizer(scheme Scheme) *BatchQuantizer {
	return &BatchQuantizer{Scheme: scheme}
}

// QuantizeBatch quantizes multiple vectors
func (b *BatchQuantizer) QuantizeBatch(vectors [][]float32) ([]*QuantizedVector, error) {
	results := make([]*QuantizedVector, len(vectors))
	var lastErr error

	for i, vec := range vectors {
		qv, err := QuantizeWithScheme(vec, b.Scheme)
		if err != nil {
			lastErr = err
			continue
		}
		results[i] = qv
	}

	return results, lastErr
}

// DequantizeBatch restores multiple vectors
func (b *BatchQuantizer) DequantizeBatch(vectors []*QuantizedVector) ([][]float32, error) {
	results := make([][]float32, len(vectors))
	var lastErr error

	for i, qv := range vectors {
		if qv == nil {
			continue
		}

		switch qv.Scheme {
		case SchemeFP16:
			vals, err := DequantizeFP16(qv)
			if err != nil {
				lastErr = err
				continue
			}
			results[i] = vals

		case SchemeInt4:
			vals, err := DequantizeInt4(qv)
			if err != nil {
				lastErr = err
				continue
			}
			results[i] = vals

		default:
			// Use generic dequantize
			f64 := Dequantize(qv)
			f32 := make([]float32, len(f64))
			for j, v := range f64 {
				f32[j] = float32(v)
			}
			results[i] = f32
		}
	}

	return results, lastErr
}

// BatchStats returns statistics for batch
type BatchStats struct {
	TotalVectors   int
	TotalOrigBytes int
	TotalQuantized int
	Compression    float64
	SuccessCount   int
	ErrorCount     int
}

// Stats returns batch statistics
func ComputeBatchStats(vectors []*QuantizedVector) *BatchStats {
	stats := &BatchStats{}

	for _, qv := range vectors {
		if qv == nil {
			stats.ErrorCount++
			continue
		}

		stats.TotalVectors++
		stats.SuccessCount++
		stats.TotalQuantized += len(qv.Data)

		// Estimate original size
		switch qv.Scheme {
		case SchemeFP16:
			stats.TotalOrigBytes += qv.Dimension * 4
		case SchemeInt4:
			stats.TotalOrigBytes += qv.Dimension * 4
		default:
			stats.TotalOrigBytes += qv.Dimension * 4
		}
	}

	if stats.TotalQuantized > 0 {
		stats.Compression = float64(stats.TotalOrigBytes) / float64(stats.TotalQuantized)
	}

	return stats
}

// ParallelBatchQuantizer for concurrent processing
type ParallelBatchQuantizer struct {
	Scheme  Scheme
	Workers int
}

// NewParallelBatchQuantizer creates parallel quantizer
func NewParallelBatchQuantizer(scheme Scheme, workers int) *ParallelBatchQuantizer {
	if workers <= 0 {
		workers = 4
	}
	return &ParallelBatchQuantizer{
		Scheme:  scheme,
		Workers: workers,
	}
}

// Note: Actual parallel implementation would use goroutines
// This is a stub that falls back to sequential
func (p *ParallelBatchQuantizer) QuantizeBatch(vectors [][]float32) ([]*QuantizedVector, error) {
	bq := NewBatchQuantizer(p.Scheme)
	return bq.QuantizeBatch(vectors)
}
