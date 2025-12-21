// Package codec - Semantic equivalence mapping
package codec

import "github.com/lnmplang/lnmp-sdk-go/core"

// EquivalenceMapper maps field values to canonical forms
type EquivalenceMapper struct {
	mappings map[core.Fid]map[string]string
}

// NewEquivalenceMapper creates empty mapper
func NewEquivalenceMapper() *EquivalenceMapper {
	return &EquivalenceMapper{
		mappings: make(map[core.Fid]map[string]string),
	}
}

// AddMapping adds a value mapping for a field
func (m *EquivalenceMapper) AddMapping(fid core.Fid, from, to string) {
	if m.mappings[fid] == nil {
		m.mappings[fid] = make(map[string]string)
	}
	m.mappings[fid][from] = to
}

// AddMappings adds multiple mappings for a field
func (m *EquivalenceMapper) AddMappings(fid core.Fid, pairs [][2]string) {
	for _, p := range pairs {
		m.AddMapping(fid, p[0], p[1])
	}
}

// ApplyBooleanMappings adds standard boolean equivalences
func (m *EquivalenceMapper) ApplyBooleanMappings(fid core.Fid) {
	boolMappings := [][2]string{
		{"yes", "1"}, {"Yes", "1"}, {"YES", "1"},
		{"true", "1"}, {"True", "1"}, {"TRUE", "1"},
		{"no", "0"}, {"No", "0"}, {"NO", "0"},
		{"false", "0"}, {"False", "0"}, {"FALSE", "0"},
	}
	m.AddMappings(fid, boolMappings)
}

// Map returns the canonical value for a field, or empty if none
func (m *EquivalenceMapper) Map(fid core.Fid, value string) (string, bool) {
	if fieldMappings, ok := m.mappings[fid]; ok {
		if canonical, ok := fieldMappings[value]; ok {
			return canonical, true
		}
	}
	return "", false
}

// HasMapping checks if a mapping exists
func (m *EquivalenceMapper) HasMapping(fid core.Fid, value string) bool {
	_, ok := m.Map(fid, value)
	return ok
}

// FieldCount returns number of fields with mappings
func (m *EquivalenceMapper) FieldCount() int {
	return len(m.mappings)
}

// MappingCount returns mappings for a specific field
func (m *EquivalenceMapper) MappingCount(fid core.Fid) int {
	if fieldMappings, ok := m.mappings[fid]; ok {
		return len(fieldMappings)
	}
	return 0
}

// ClearField removes all mappings for a field
func (m *EquivalenceMapper) ClearField(fid core.Fid) {
	delete(m.mappings, fid)
}

// Clear removes all mappings
func (m *EquivalenceMapper) Clear() {
	m.mappings = make(map[core.Fid]map[string]string)
}

// MapValue applies equivalence to a record value
func (m *EquivalenceMapper) MapValue(fid core.Fid, value *core.Value) core.Value {
	if value.Type != core.TypeString {
		return *value
	}

	if s, ok := value.AsString(); ok {
		if canonical, ok := m.Map(fid, s); ok {
			return core.NewStringValue(canonical)
		}
	}

	return *value
}

// MapRecord applies equivalences to all string fields
func (m *EquivalenceMapper) MapRecord(record *core.Record) *core.Record {
	if record == nil {
		return nil
	}

	result := core.NewRecord()
	for _, field := range record.Fields {
		mappedValue := m.MapValue(field.FID, &field.Value)
		result.Add(field.FID, mappedValue)
	}

	return result
}
