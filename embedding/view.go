// Package embedding - Zero-copy views for embeddings
package embedding

// View provides read-only view into vector data
type View struct {
	data   []float64
	offset int
	length int
}

// NewView creates a view over existing data
func NewView(data []float64) *View {
	return &View{
		data:   data,
		offset: 0,
		length: len(data),
	}
}

// Slice creates a sub-view
func (v *View) Slice(start, end int) *View {
	if start < 0 {
		start = 0
	}
	if end > v.length {
		end = v.length
	}
	if start >= end {
		return &View{data: v.data, offset: v.offset, length: 0}
	}

	return &View{
		data:   v.data,
		offset: v.offset + start,
		length: end - start,
	}
}

// Get returns value at index
func (v *View) Get(i int) float64 {
	if i < 0 || i >= v.length {
		return 0
	}
	return v.data[v.offset+i]
}

// Len returns view length
func (v *View) Len() int {
	return v.length
}

// ToSlice copies to new slice
func (v *View) ToSlice() []float64 {
	result := make([]float64, v.length)
	copy(result, v.data[v.offset:v.offset+v.length])
	return result
}

// ForEach iterates over values
func (v *View) ForEach(fn func(i int, val float64)) {
	for i := 0; i < v.length; i++ {
		fn(i, v.data[v.offset+i])
	}
}

// Sum returns sum of all values
func (v *View) Sum() float64 {
	var sum float64
	for i := 0; i < v.length; i++ {
		sum += v.data[v.offset+i]
	}
	return sum
}

// Mean returns average value
func (v *View) Mean() float64 {
	if v.length == 0 {
		return 0
	}
	return v.Sum() / float64(v.length)
}

// VectorView wraps Vector with view semantics
type VectorView struct {
	vec *Vector
}

// NewVectorView creates view over vector
func NewVectorView(vec *Vector) *VectorView {
	return &VectorView{vec: vec}
}

// Data returns view of vector data
func (vv *VectorView) Data() *View {
	if vv.vec == nil {
		return &View{}
	}
	return NewView(vv.vec.Data)
}

// Dimension returns vector dimension
func (vv *VectorView) Dimension() int {
	if vv.vec == nil {
		return 0
	}
	return vv.vec.Dimension
}

// Model returns vector model
func (vv *VectorView) Model() string {
	if vv.vec == nil {
		return ""
	}
	return vv.vec.Model
}

// SlicedView returns partial view
func (vv *VectorView) SlicedView(start, end int) *View {
	return vv.Data().Slice(start, end)
}

// DotProduct computes dot product with another view
func (vv *VectorView) DotProduct(other *VectorView) float64 {
	if vv.vec == nil || other.vec == nil {
		return 0
	}
	return DotProduct(vv.vec.Data, other.vec.Data)
}

// CosineSimilarity computes cosine similarity
func (vv *VectorView) CosineSimilarity(other *VectorView) float64 {
	if vv.vec == nil || other.vec == nil {
		return 0
	}
	return CosineSimilarity(vv.vec.Data, other.vec.Data)
}

// AsVector returns underlying vector (shared reference)
func (vv *VectorView) AsVector() *Vector {
	return vv.vec
}

// Clone creates a deep copy
func (vv *VectorView) Clone() *Vector {
	if vv.vec == nil {
		return nil
	}
	data := make([]float64, len(vv.vec.Data))
	copy(data, vv.vec.Data)
	return &Vector{
		Data:      data,
		Dimension: vv.vec.Dimension,
		Model:     vv.vec.Model,
	}
}
