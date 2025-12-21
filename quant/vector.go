// Package quant - Vector operations (matches vector.rs)
package quant

import "math"

// Vector provides operations on quantized vectors
type Vector struct {
	QV *QuantizedVector
}

// NewVector wraps quantized vector
func NewVector(qv *QuantizedVector) *Vector {
	return &Vector{QV: qv}
}

// Dimension returns vector dimension
func (v *Vector) Dimension() int {
	return v.QV.Dimension
}

// CompressionRatio returns compression ratio vs float32
func (v *Vector) CompressionRatio() float64 {
	original := v.QV.Dimension * 4 // float32 = 4 bytes
	return float64(original) / float64(len(v.QV.Data))
}

// MemoryBytes returns total memory usage
func (v *Vector) MemoryBytes() int {
	// struct overhead + data
	return 48 + len(v.QV.Data)
}

// Clone creates a copy
func (v *Vector) Clone() *Vector {
	qvCopy := &QuantizedVector{
		Scheme:    v.QV.Scheme,
		Dimension: v.QV.Dimension,
		Scale:     v.QV.Scale,
		ZeroPoint: v.QV.ZeroPoint,
		Data:      make([]byte, len(v.QV.Data)),
	}
	copy(qvCopy.Data, v.QV.Data)
	return NewVector(qvCopy)
}

// CosineSimilarity computes cosine similarity with another vector
func (v *Vector) CosineSimilarity(other *Vector) (float64, error) {
	decoder := NewQuantDecoder()

	vec1, err := decoder.DecodeToFloat64(v.QV)
	if err != nil {
		return 0, err
	}

	vec2, err := decoder.DecodeToFloat64(other.QV)
	if err != nil {
		return 0, err
	}

	if len(vec1) != len(vec2) {
		return 0, NewDimensionError(len(vec1), len(vec2))
	}

	return cosine(vec1, vec2), nil
}

// DotProduct computes dot product with another vector
func (v *Vector) DotProduct(other *Vector) (float64, error) {
	decoder := NewQuantDecoder()

	vec1, err := decoder.DecodeToFloat64(v.QV)
	if err != nil {
		return 0, err
	}

	vec2, err := decoder.DecodeToFloat64(other.QV)
	if err != nil {
		return 0, err
	}

	if len(vec1) != len(vec2) {
		return 0, NewDimensionError(len(vec1), len(vec2))
	}

	return dot(vec1, vec2), nil
}

// EuclideanDistance computes L2 distance
func (v *Vector) EuclideanDistance(other *Vector) (float64, error) {
	decoder := NewQuantDecoder()

	vec1, err := decoder.DecodeToFloat64(v.QV)
	if err != nil {
		return 0, err
	}

	vec2, err := decoder.DecodeToFloat64(other.QV)
	if err != nil {
		return 0, err
	}

	if len(vec1) != len(vec2) {
		return 0, NewDimensionError(len(vec1), len(vec2))
	}

	var sumSq float64
	for i := range vec1 {
		diff := vec1[i] - vec2[i]
		sumSq += diff * diff
	}
	return math.Sqrt(sumSq), nil
}

// Norm returns L2 norm
func (v *Vector) Norm() (float64, error) {
	decoder := NewQuantDecoder()
	vec, err := decoder.DecodeToFloat64(v.QV)
	if err != nil {
		return 0, err
	}

	var sumSq float64
	for _, val := range vec {
		sumSq += val * val
	}
	return math.Sqrt(sumSq), nil
}

func cosine(a, b []float64) float64 {
	dotProd := dot(a, b)
	normA := norm(a)
	normB := norm(b)
	if normA == 0 || normB == 0 {
		return 0
	}
	return dotProd / (normA * normB)
}

func dot(a, b []float64) float64 {
	var sum float64
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func norm(v []float64) float64 {
	var sumSq float64
	for _, val := range v {
		sumSq += val * val
	}
	return math.Sqrt(sumSq)
}
