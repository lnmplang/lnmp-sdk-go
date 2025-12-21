// Package core provides the fundamental types and constants for LNMP protocol.
//
// This package corresponds to lnmp-core in Rust and contains:
// - Value types (Int, Float, Bool, String, Array, Nested)
// - Field and Record structures
// - FID (Field ID) constants
// - SC32 checksum computation
package core

// ValueType represents the type of an LNMP value
type ValueType uint8

const (
	TypeNull   ValueType = 0
	TypeBool   ValueType = 1
	TypeInt    ValueType = 2
	TypeFloat  ValueType = 3
	TypeString ValueType = 4
	TypeArray  ValueType = 5
	TypeNested ValueType = 6
	TypeBytes  ValueType = 7

	// Typed arrays (v0.5.5)
	TypeIntArray   ValueType = 8
	TypeFloatArray ValueType = 9
	TypeBoolArray  ValueType = 10
)

// Value represents an LNMP value with type information
type Value struct {
	Type ValueType   `json:"type"`
	Data interface{} `json:"data"`
}

// NewNullValue creates a null value
func NewNullValue() Value {
	return Value{Type: TypeNull, Data: nil}
}

// NewBoolValue creates a boolean value
func NewBoolValue(v bool) Value {
	return Value{Type: TypeBool, Data: v}
}

// NewIntValue creates an integer value
func NewIntValue(v int64) Value {
	return Value{Type: TypeInt, Data: v}
}

// NewFloatValue creates a float value
func NewFloatValue(v float64) Value {
	return Value{Type: TypeFloat, Data: v}
}

// NewStringValue creates a string value
func NewStringValue(v string) Value {
	return Value{Type: TypeString, Data: v}
}

// NewArrayValue creates a string array value
func NewArrayValue(v []string) Value {
	return Value{Type: TypeArray, Data: v}
}

// NewIntArrayValue creates an integer array value
func NewIntArrayValue(v []int64) Value {
	return Value{Type: TypeIntArray, Data: v}
}

// NewFloatArrayValue creates a float array value
func NewFloatArrayValue(v []float64) Value {
	return Value{Type: TypeFloatArray, Data: v}
}

// NewBoolArrayValue creates a boolean array value
func NewBoolArrayValue(v []bool) Value {
	return Value{Type: TypeBoolArray, Data: v}
}

// NewNestedValue creates a nested record value
func NewNestedValue(r *Record) Value {
	return Value{Type: TypeNested, Data: r}
}

// NewBytesValue creates a bytes value
func NewBytesValue(v []byte) Value {
	return Value{Type: TypeBytes, Data: v}
}

// AsBool returns the value as bool
func (v *Value) AsBool() (bool, bool) {
	if v.Type != TypeBool {
		return false, false
	}
	b, ok := v.Data.(bool)
	return b, ok
}

// AsInt returns the value as int64
func (v *Value) AsInt() (int64, bool) {
	if v.Type != TypeInt {
		return 0, false
	}
	switch n := v.Data.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
		return int64(n), true
	}
	return 0, false
}

// AsFloat returns the value as float64
func (v *Value) AsFloat() (float64, bool) {
	if v.Type != TypeFloat {
		return 0, false
	}
	f, ok := v.Data.(float64)
	return f, ok
}

// AsString returns the value as string
func (v *Value) AsString() (string, bool) {
	if v.Type != TypeString {
		return "", false
	}
	s, ok := v.Data.(string)
	return s, ok
}

// AsArray returns the value as string array
func (v *Value) AsArray() ([]string, bool) {
	if v.Type != TypeArray {
		return nil, false
	}
	arr, ok := v.Data.([]string)
	return arr, ok
}

// AsNested returns the value as nested record
func (v *Value) AsNested() (*Record, bool) {
	if v.Type != TypeNested {
		return nil, false
	}
	r, ok := v.Data.(*Record)
	return r, ok
}

// Field represents an LNMP field with FID and value
type Field struct {
	FID      Fid     `json:"fid"`
	Value    Value   `json:"value"`
	TypeHint *string `json:"type_hint,omitempty"`
	Checksum *string `json:"checksum,omitempty"`
}

// NewField creates a new Field with the given FID and value
func NewField(fid Fid, value Value) Field {
	return Field{FID: fid, Value: value}
}

// Record represents an LNMP record containing multiple fields
type Record struct {
	Fields []Field `json:"fields"`
}

// NewRecord creates a new empty record
func NewRecord() *Record {
	return &Record{Fields: make([]Field, 0)}
}

// AddField adds a field to the record
func (r *Record) AddField(field Field) *Record {
	r.Fields = append(r.Fields, field)
	return r
}

// Add is a convenience method to add a field with FID and value
func (r *Record) Add(fid Fid, value Value) *Record {
	return r.AddField(NewField(fid, value))
}

// Get returns the first field with the given FID
func (r *Record) Get(fid Fid) *Field {
	for i := range r.Fields {
		if r.Fields[i].FID == fid {
			return &r.Fields[i]
		}
	}
	return nil
}

// GetValue returns the value of the first field with the given FID
func (r *Record) GetValue(fid Fid) *Value {
	field := r.Get(fid)
	if field == nil {
		return nil
	}
	return &field.Value
}

// Has returns true if the record has a field with the given FID
func (r *Record) Has(fid Fid) bool {
	return r.Get(fid) != nil
}

// Len returns the number of fields in the record
func (r *Record) Len() int {
	return len(r.Fields)
}

// RecordBuilder provides a fluent API for building records
type RecordBuilder struct {
	record *Record
}

// NewRecordBuilder creates a new RecordBuilder
func NewRecordBuilder() *RecordBuilder {
	return &RecordBuilder{record: NewRecord()}
}

// WithInt adds an integer field
func (b *RecordBuilder) WithInt(fid Fid, value int64) *RecordBuilder {
	b.record.Add(fid, NewIntValue(value))
	return b
}

// WithFloat adds a float field
func (b *RecordBuilder) WithFloat(fid Fid, value float64) *RecordBuilder {
	b.record.Add(fid, NewFloatValue(value))
	return b
}

// WithBool adds a boolean field
func (b *RecordBuilder) WithBool(fid Fid, value bool) *RecordBuilder {
	b.record.Add(fid, NewBoolValue(value))
	return b
}

// WithString adds a string field
func (b *RecordBuilder) WithString(fid Fid, value string) *RecordBuilder {
	b.record.Add(fid, NewStringValue(value))
	return b
}

// WithArray adds a string array field
func (b *RecordBuilder) WithArray(fid Fid, value []string) *RecordBuilder {
	b.record.Add(fid, NewArrayValue(value))
	return b
}

// WithNested adds a nested record field
func (b *RecordBuilder) WithNested(fid Fid, record *Record) *RecordBuilder {
	b.record.Add(fid, NewNestedValue(record))
	return b
}

// Build returns the constructed record
func (b *RecordBuilder) Build() *Record {
	return b.record
}
