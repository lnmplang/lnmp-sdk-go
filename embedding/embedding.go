// Package embedding provides vector embedding operations for LNMP.
//
// This package corresponds to lnmp-embedding in Rust.
package embedding

import (
	"math"
)

// Vector represents a vector embedding
type Vector struct {
	Data      []float64 `json:"data"`
	Dimension int       `json:"dimension"`
	Model     string    `json:"model,omitempty"`
}

// NewVector creates a new vector from float64 slice
func NewVector(data []float64) *Vector {
	return &Vector{
		Data:      data,
		Dimension: len(data),
	}
}

// Delta contains information about changes between two vectors
type Delta struct {
	Indices     []int     `json:"indices"`
	Values      []float64 `json:"values"`
	ChangeCount int       `json:"change_count"`
	Compression float64   `json:"compression"`
}

// ComputeDelta calculates the delta between two vectors
func ComputeDelta(base, updated []float64) *Delta {
	if len(base) != len(updated) {
		return nil
	}

	const epsilon = 1e-9
	delta := &Delta{
		Indices: make([]int, 0),
		Values:  make([]float64, 0),
	}

	for i := range base {
		if math.Abs(base[i]-updated[i]) > epsilon {
			delta.Indices = append(delta.Indices, i)
			delta.Values = append(delta.Values, updated[i])
		}
	}

	delta.ChangeCount = len(delta.Indices)
	if len(base) > 0 {
		delta.Compression = 1.0 - float64(delta.ChangeCount)/float64(len(base))
	}

	return delta
}

// ApplyDelta reconstructs a vector by applying delta to base
func ApplyDelta(base []float64, delta *Delta) []float64 {
	result := make([]float64, len(base))
	copy(result, base)

	for i, idx := range delta.Indices {
		if idx < len(result) && i < len(delta.Values) {
			result[idx] = delta.Values[i]
		}
	}

	return result
}

// CosineSimilarity calculates the cosine similarity between two vectors
func CosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0.0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// EuclideanDistance calculates the Euclidean distance between two vectors
func EuclideanDistance(a, b []float64) float64 {
	if len(a) != len(b) {
		return math.MaxFloat64
	}

	var sum float64
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}

	return math.Sqrt(sum)
}

// DotProduct calculates the dot product of two vectors
func DotProduct(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0.0
	}

	var sum float64
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

// Normalize normalizes a vector to unit length
func Normalize(v []float64) []float64 {
	var norm float64
	for _, val := range v {
		norm += val * val
	}
	norm = math.Sqrt(norm)

	if norm == 0 {
		return v
	}

	result := make([]float64, len(v))
	for i, val := range v {
		result[i] = val / norm
	}
	return result
}
