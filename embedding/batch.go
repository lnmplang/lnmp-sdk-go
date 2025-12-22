// Package embedding - Batch operations (matches batch.rs)
package embedding

import (
	"time"
)

// BatchStats contains statistics for a batch operation
type BatchStats struct {
	// Total number of vectors processed
	Total int
	// Number of vectors successfully processed
	Succeeded int
	// Number of vectors that failed
	Failed int
	// Total time taken for the operation
	TotalTime time.Duration
	// Average time per vector
	AvgTime time.Duration
}

// BatchResult contains results of a batch operation
type BatchResult struct {
	// Vectors contains the processed vectors
	Vectors []*Vector
	// Errors contains any errors that occurred (nil for successful)
	Errors []error
	// Stats contains operation statistics
	Stats BatchStats
}

// BatchEncoder encodes multiple vectors in batch
type BatchEncoder struct {
	encoder *Encoder
}

// NewBatchEncoder creates a new batch encoder
func NewBatchEncoder() *BatchEncoder {
	return &BatchEncoder{
		encoder: NewEncoder(),
	}
}

// EncodeBatch encodes multiple float64 vectors
func (b *BatchEncoder) EncodeBatch(vectors [][]float64) *BatchResult {
	start := time.Now()
	result := &BatchResult{
		Vectors: make([]*Vector, len(vectors)),
		Errors:  make([]error, len(vectors)),
	}

	succeeded := 0
	failed := 0

	for i, vec := range vectors {
		result.Vectors[i] = NewVector(vec)
		if result.Vectors[i] != nil {
			succeeded++
		} else {
			failed++
			result.Errors[i] = &BatchError{Index: i, Message: "failed to create vector"}
		}
	}

	elapsed := time.Since(start)
	result.Stats = BatchStats{
		Total:     len(vectors),
		Succeeded: succeeded,
		Failed:    failed,
		TotalTime: elapsed,
	}
	if len(vectors) > 0 {
		result.Stats.AvgTime = elapsed / time.Duration(len(vectors))
	}

	return result
}

// BatchError represents an error during batch processing
type BatchError struct {
	Index   int
	Message string
}

func (e *BatchError) Error() string {
	return e.Message
}

// BatchSimilarity computes similarities in batch
type BatchSimilarity struct{}

// NewBatchSimilarity creates a new batch similarity calculator
func NewBatchSimilarity() *BatchSimilarity {
	return &BatchSimilarity{}
}

// ComputeAll computes similarity between query and all candidates
func (b *BatchSimilarity) ComputeAll(query *Vector, candidates []*Vector) []float64 {
	if query == nil || len(candidates) == 0 {
		return nil
	}

	results := make([]float64, len(candidates))
	for i, candidate := range candidates {
		if candidate != nil && query.Data != nil && candidate.Data != nil {
			results[i] = CosineSimilarity(query.Data, candidate.Data)
		}
	}
	return results
}

// TopK finds top-k most similar vectors
func (b *BatchSimilarity) TopK(query *Vector, candidates []*Vector, k int) []SimilarResult {
	if query == nil || len(candidates) == 0 || k <= 0 {
		return nil
	}

	sims := b.ComputeAll(query, candidates)
	results := make([]SimilarResult, len(sims))
	for i, sim := range sims {
		results[i] = SimilarResult{Index: i, Similarity: sim}
	}

	// Sort by similarity descending
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].Similarity > results[i].Similarity {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	if k > len(results) {
		k = len(results)
	}
	return results[:k]
}

// SimilarResult represents a similarity search result
type SimilarResult struct {
	Index      int
	Similarity float64
}

// ParallelBatchEncoder encodes vectors in parallel
type ParallelBatchEncoder struct {
	workers   int
	batchSize int
}

// NewParallelBatchEncoder creates parallel encoder
func NewParallelBatchEncoder(workers, batchSize int) *ParallelBatchEncoder {
	if workers <= 0 {
		workers = 4
	}
	if batchSize <= 0 {
		batchSize = 100
	}
	return &ParallelBatchEncoder{
		workers:   workers,
		batchSize: batchSize,
	}
}

// EncodeBatch encodes vectors using multiple workers
func (p *ParallelBatchEncoder) EncodeBatch(vectors [][]float64) *BatchResult {
	// For simplicity, use sequential for now
	// TODO: implement actual parallel processing with goroutines
	encoder := NewBatchEncoder()
	return encoder.EncodeBatch(vectors)
}
