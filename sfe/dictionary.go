// Package sfe - Semantic Dictionary for field names and equivalences
package sfe

import (
	"strings"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

// SemanticDictionary maps FIDs to names and provides equivalence mappings
type SemanticDictionary struct {
	fieldNames   map[core.Fid]string
	equivalences map[core.Fid]map[string]string
	normalized   map[core.Fid]map[string]string
	importance   map[core.Fid]uint8
}

// NewSemanticDictionary creates an empty dictionary
func NewSemanticDictionary() *SemanticDictionary {
	return &SemanticDictionary{
		fieldNames:   make(map[core.Fid]string),
		equivalences: make(map[core.Fid]map[string]string),
		normalized:   make(map[core.Fid]map[string]string),
		importance:   make(map[core.Fid]uint8),
	}
}

// FromCoreRegistry creates dictionary from core.FidNames
func FromCoreRegistry() *SemanticDictionary {
	dict := NewSemanticDictionary()
	for fid, name := range core.FidNames {
		dict.fieldNames[fid] = name
	}
	return dict
}

// GetFieldName returns the human-readable name for a FID
func (d *SemanticDictionary) GetFieldName(fid core.Fid) (string, bool) {
	name, ok := d.fieldNames[fid]
	return name, ok
}

// AddFieldName adds a field name mapping
func (d *SemanticDictionary) AddFieldName(fid core.Fid, name string) {
	d.fieldNames[fid] = name
}

// GetEquivalence returns the canonical value for a field
func (d *SemanticDictionary) GetEquivalence(fid core.Fid, value string) (string, bool) {
	if mappings, ok := d.equivalences[fid]; ok {
		if canonical, ok := mappings[value]; ok {
			return canonical, true
		}
	}
	return "", false
}

// GetEquivalenceNormalized performs case-insensitive lookup
func (d *SemanticDictionary) GetEquivalenceNormalized(fid core.Fid, value string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(value))
	if mappings, ok := d.normalized[fid]; ok {
		if canonical, ok := mappings[key]; ok {
			return canonical, true
		}
	}
	return "", false
}

// AddEquivalence adds an equivalence mapping
func (d *SemanticDictionary) AddEquivalence(fid core.Fid, from, to string) {
	if d.equivalences[fid] == nil {
		d.equivalences[fid] = make(map[string]string)
	}
	if d.normalized[fid] == nil {
		d.normalized[fid] = make(map[string]string)
	}
	d.equivalences[fid][from] = to
	d.normalized[fid][strings.ToLower(strings.TrimSpace(from))] = to
}

// GetImportance returns the importance level for a field
func (d *SemanticDictionary) GetImportance(fid core.Fid) (uint8, bool) {
	imp, ok := d.importance[fid]
	return imp, ok
}

// AddImportance sets the importance level for a field
func (d *SemanticDictionary) AddImportance(fid core.Fid, level uint8) {
	d.importance[fid] = level
}

// FieldCount returns number of defined fields
func (d *SemanticDictionary) FieldCount() int {
	return len(d.fieldNames)
}

// EquivalenceCount returns number of fields with equivalences
func (d *SemanticDictionary) EquivalenceCount() int {
	return len(d.equivalences)
}

// FieldNameEntries returns iterator over (fid, name) pairs
func (d *SemanticDictionary) FieldNameEntries() map[core.Fid]string {
	return d.fieldNames
}

// AddBooleanEquivalences adds standard boolean mappings
func (d *SemanticDictionary) AddBooleanEquivalences(fid core.Fid) {
	d.AddEquivalence(fid, "yes", "1")
	d.AddEquivalence(fid, "true", "1")
	d.AddEquivalence(fid, "Yes", "1")
	d.AddEquivalence(fid, "True", "1")
	d.AddEquivalence(fid, "no", "0")
	d.AddEquivalence(fid, "false", "0")
	d.AddEquivalence(fid, "No", "0")
	d.AddEquivalence(fid, "False", "0")
}
