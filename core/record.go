// Package core - Extended record operations (matches record.rs)
package core

import (
	"sort"
)

// SortedFields returns fields sorted by FID for canonical ordering
func (r *Record) SortedFields() []Field {
	sorted := make([]Field, len(r.Fields))
	copy(sorted, r.Fields)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].FID < sorted[j].FID
	})
	return sorted
}

// CanonicalEq compares records semantically (field order independent)
func (r *Record) CanonicalEq(other *Record) bool {
	if len(r.Fields) != len(other.Fields) {
		return false
	}

	sorted1 := r.SortedFields()
	sorted2 := other.SortedFields()

	for i := range sorted1 {
		if sorted1[i].FID != sorted2[i].FID {
			return false
		}
		// Compare values by type and data
		if sorted1[i].Value.Type != sorted2[i].Value.Type {
			return false
		}
		if sorted1[i].Value.Data != sorted2[i].Value.Data {
			// Deep comparison for complex types
			if !valuesEqual(&sorted1[i].Value, &sorted2[i].Value) {
				return false
			}
		}
	}
	return true
}

// valuesEqual deep compares two values
func valuesEqual(a, b *Value) bool {
	if a.Type != b.Type {
		return false
	}

	switch a.Type {
	case TypeArray:
		arrA, okA := a.AsArray()
		arrB, okB := b.AsArray()
		if !okA || !okB || len(arrA) != len(arrB) {
			return false
		}
		for i := range arrA {
			if arrA[i] != arrB[i] {
				return false
			}
		}
		return true

	case TypeNested:
		recA, okA := a.AsNested()
		recB, okB := b.AsNested()
		if !okA || !okB {
			return false
		}
		return recA.CanonicalEq(recB)

	default:
		return a.Data == b.Data
	}
}

// IsCanonicalOrder returns true if fields are sorted by FID
func (r *Record) IsCanonicalOrder() bool {
	for i := 1; i < len(r.Fields); i++ {
		if r.Fields[i].FID < r.Fields[i-1].FID {
			return false
		}
	}
	return true
}

// ValidateFieldOrdering returns error if fields are not sorted
func (r *Record) ValidateFieldOrdering() *FieldOrderingError {
	for i := 1; i < len(r.Fields); i++ {
		if r.Fields[i].FID < r.Fields[i-1].FID {
			return &FieldOrderingError{
				Position:    i,
				CurrentFID:  r.Fields[i].FID,
				PreviousFID: r.Fields[i-1].FID,
			}
		}
	}
	return nil
}

// CountOrderingViolations returns number of out-of-order field pairs
func (r *Record) CountOrderingViolations() int {
	count := 0
	for i := 1; i < len(r.Fields); i++ {
		if r.Fields[i].FID < r.Fields[i-1].FID {
			count++
		}
	}
	return count
}

// RemoveField removes all fields with given FID
func (r *Record) RemoveField(fid Fid) {
	filtered := r.Fields[:0]
	for _, f := range r.Fields {
		if f.FID != fid {
			filtered = append(filtered, f)
		}
	}
	r.Fields = filtered
}

// IntoSortedFields returns a new record with sorted fields
func (r *Record) IntoSortedFields() *Record {
	return &Record{Fields: r.SortedFields()}
}

// FromFields creates a record from fields, sorting by FID
func FromFields(fields []Field) *Record {
	rec := &Record{Fields: fields}
	return rec.IntoSortedFields()
}

// FieldOrderingError represents a field ordering violation
type FieldOrderingError struct {
	Position    int
	CurrentFID  Fid
	PreviousFID Fid
}

func (e *FieldOrderingError) Error() string {
	return e.String()
}

func (e *FieldOrderingError) String() string {
	return "Field ordering violation at position " +
		itoa(e.Position) + ": F" + itoa(int(e.CurrentFID)) +
		" appears after F" + itoa(int(e.PreviousFID)) +
		" (expected ascending FID order)"
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	s := ""
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		s = string(rune('0'+i%10)) + s
		i /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}
