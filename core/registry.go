// Package core - FID Registry for runtime validation (matches registry.rs)
package core

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// FidRegistry contains all registered field definitions
type FidRegistry struct {
	entries         map[Fid]*FidEntry
	version         string
	protocolVersion string
}

// FidEntry represents a single registry entry
type FidEntry struct {
	Fid          Fid
	Name         string
	ExpectedType ExpectedType
	Range        FidRange
	Status       RegistryStatus
	Since        string
	Description  string
}

// ExpectedType for a FID
type ExpectedType int

const (
	TypeExpectAny ExpectedType = iota
	TypeExpectInt
	TypeExpectFloat
	TypeExpectBool
	TypeExpectString
	TypeExpectStringArray
	TypeExpectIntArray
	TypeExpectFloatArray
	TypeExpectBoolArray
	TypeExpectRecord
	TypeExpectRecordArray
)

// FidRange category
type FidRange int

const (
	RangeCore     FidRange = iota // 0-255
	RangeStandard                 // 256-16383
	RangeExtended                 // 16384-32767
	RangePrivate                  // 32768-65535
)

// RegistryStatus lifecycle
type RegistryStatus int

const (
	RegStatusProposed RegistryStatus = iota
	RegStatusActive
	RegStatusDeprecated
	RegStatusTombstoned
)

// ValidationMode for FID checking
type ValidationMode int

const (
	ValidationNone ValidationMode = iota
	ValidationWarn
	ValidationError
)

// ValidationResult from FID validation
type ValidationResult struct {
	Valid        bool
	Fid          Fid
	ErrorType    ValidationErrorType
	ExpectedType ExpectedType
	FoundType    ValueType
	Name         string
	Range        FidRange
}

// ValidationErrorType categorizes validation errors
type ValidationErrorType int

const (
	ValidationOK ValidationErrorType = iota
	ValidationTypeMismatch
	ValidationUnknownFid
	ValidationDeprecatedFid
	ValidationTombstonedFid
)

// NewFidRegistry creates an empty registry
func NewFidRegistry() *FidRegistry {
	return &FidRegistry{
		entries: make(map[Fid]*FidEntry),
	}
}

// FromYamlString parses registry from YAML string
func (r *FidRegistry) FromYamlString(yaml string) error {
	scanner := bufio.NewScanner(strings.NewReader(yaml))
	var currentSection string
	var currentEntry *fidEntryBuilder

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Detect sections
		switch {
		case line == "core:":
			currentSection = "core"
			continue
		case line == "standard:":
			currentSection = "standard"
			continue
		case line == "extended:":
			currentSection = "extended"
			continue
		case strings.HasPrefix(line, "metadata:"):
			currentSection = "metadata"
			continue
		}

		// Parse metadata
		if currentSection == "metadata" {
			if k, v := parseYamlKV(line); k != "" {
				switch k {
				case "version":
					r.version = strings.Trim(v, "\"")
				case "protocol_version":
					r.protocolVersion = strings.Trim(v, "\"")
				}
			}
			continue
		}

		// Parse field entries
		if strings.HasPrefix(line, "- fid:") {
			// Save previous entry
			if currentEntry != nil {
				if entry := currentEntry.build(currentSection); entry != nil {
					r.entries[entry.Fid] = entry
				}
			}
			// Start new entry
			fidStr := strings.TrimSpace(strings.TrimPrefix(line, "- fid:"))
			if fid, err := strconv.ParseUint(fidStr, 10, 16); err == nil {
				currentEntry = &fidEntryBuilder{fid: Fid(fid)}
			}
		} else if currentEntry != nil {
			if k, v := parseYamlKV(line); k != "" {
				v = strings.Trim(v, "\"")
				switch k {
				case "name":
					currentEntry.name = v
				case "type":
					currentEntry.typeStr = v
				case "status":
					currentEntry.statusStr = v
				case "since":
					currentEntry.since = v
				case "description":
					currentEntry.description = v
				}
			}
		}
	}

	// Save last entry
	if currentEntry != nil {
		if entry := currentEntry.build(currentSection); entry != nil {
			r.entries[entry.Fid] = entry
		}
	}

	return nil
}

// FromYamlFile loads registry from file
func (r *FidRegistry) FromYamlFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return r.FromYamlString(string(content))
}

// Get returns entry for FID
func (r *FidRegistry) Get(fid Fid) *FidEntry {
	return r.entries[fid]
}

// Version returns registry version
func (r *FidRegistry) Version() string {
	return r.version
}

// ProtocolVersion returns protocol version
func (r *FidRegistry) ProtocolVersion() string {
	return r.protocolVersion
}

// Len returns number of entries
func (r *FidRegistry) Len() int {
	return len(r.entries)
}

// ValidateField validates a single field
func (r *FidRegistry) ValidateField(field *Field) ValidationResult {
	fidRange := GetFidRange(field.FID)

	// Private range always valid
	if fidRange == RangePrivate {
		return ValidationResult{Valid: true}
	}

	entry := r.entries[field.FID]
	if entry == nil {
		return ValidationResult{
			Valid:     false,
			Fid:       field.FID,
			ErrorType: ValidationUnknownFid,
			Range:     fidRange,
		}
	}

	// Check status
	switch entry.Status {
	case RegStatusTombstoned:
		return ValidationResult{
			Valid:     false,
			Fid:       field.FID,
			ErrorType: ValidationTombstonedFid,
			Name:      entry.Name,
		}
	case RegStatusDeprecated:
		typeResult := r.checkType(entry, &field.Value)
		if typeResult.Valid {
			return ValidationResult{
				Valid:     false,
				Fid:       field.FID,
				ErrorType: ValidationDeprecatedFid,
				Name:      entry.Name,
			}
		}
		return typeResult
	}

	return r.checkType(entry, &field.Value)
}

// ValidateRecord validates all fields
func (r *FidRegistry) ValidateRecord(record *Record) []ValidationResult {
	var results []ValidationResult
	for i := range record.Fields {
		result := r.ValidateField(&record.Fields[i])
		if !result.Valid {
			results = append(results, result)
		}
	}
	return results
}

func (r *FidRegistry) checkType(entry *FidEntry, value *Value) ValidationResult {
	matches := false

	switch entry.ExpectedType {
	case TypeExpectAny:
		matches = true
	case TypeExpectInt:
		matches = value.Type == TypeInt
	case TypeExpectFloat:
		matches = value.Type == TypeFloat
	case TypeExpectBool:
		matches = value.Type == TypeBool
	case TypeExpectString:
		matches = value.Type == TypeString
	case TypeExpectStringArray:
		matches = value.Type == TypeArray
	case TypeExpectIntArray:
		matches = value.Type == TypeIntArray
	case TypeExpectFloatArray:
		matches = value.Type == TypeFloatArray
	case TypeExpectBoolArray:
		matches = value.Type == TypeBoolArray
	case TypeExpectRecord:
		matches = value.Type == TypeNested
	case TypeExpectRecordArray:
		matches = value.Type == TypeArray
	}

	if matches {
		return ValidationResult{Valid: true}
	}

	return ValidationResult{
		Valid:        false,
		Fid:          entry.Fid,
		ErrorType:    ValidationTypeMismatch,
		ExpectedType: entry.ExpectedType,
		FoundType:    value.Type,
	}
}

// AddEntry adds entry programmatically
func (r *FidRegistry) AddEntry(entry *FidEntry) {
	r.entries[entry.Fid] = entry
}

// GetFidRange returns range for FID
func GetFidRange(fid Fid) FidRange {
	switch {
	case fid <= 255:
		return RangeCore
	case fid <= 16383:
		return RangeStandard
	case fid <= 32767:
		return RangeExtended
	default:
		return RangePrivate
	}
}

// ParseExpectedType parses type from string
func ParseExpectedType(s string) ExpectedType {
	switch strings.ToLower(s) {
	case "int", "integer":
		return TypeExpectInt
	case "float", "double":
		return TypeExpectFloat
	case "bool", "boolean":
		return TypeExpectBool
	case "string", "str":
		return TypeExpectString
	case "stringarray", "string_array":
		return TypeExpectStringArray
	case "intarray", "int_array":
		return TypeExpectIntArray
	case "floatarray", "float_array":
		return TypeExpectFloatArray
	case "boolarray", "bool_array":
		return TypeExpectBoolArray
	case "record", "nestedrecord":
		return TypeExpectRecord
	case "recordarray", "record_array":
		return TypeExpectRecordArray
	default:
		return TypeExpectAny
	}
}

// ParseRegistryStatus parses status from string
func ParseRegistryStatus(s string) RegistryStatus {
	switch strings.ToUpper(s) {
	case "PROPOSED":
		return RegStatusProposed
	case "ACTIVE":
		return RegStatusActive
	case "DEPRECATED":
		return RegStatusDeprecated
	case "TOMBSTONED":
		return RegStatusTombstoned
	default:
		return RegStatusActive
	}
}

// Helper to parse YAML key:value
func parseYamlKV(line string) (string, string) {
	idx := strings.Index(line, ":")
	if idx < 0 {
		return "", ""
	}
	key := strings.TrimSpace(line[:idx])
	value := strings.TrimSpace(line[idx+1:])
	return key, value
}

// Builder for FidEntry
type fidEntryBuilder struct {
	fid         Fid
	name        string
	typeStr     string
	statusStr   string
	since       string
	description string
}

func (b *fidEntryBuilder) build(section string) *FidEntry {
	if b.name == "" {
		return nil
	}

	var fidRange FidRange
	switch section {
	case "core":
		fidRange = RangeCore
	case "standard":
		fidRange = RangeStandard
	case "extended":
		fidRange = RangeExtended
	default:
		fidRange = GetFidRange(b.fid)
	}

	return &FidEntry{
		Fid:          b.fid,
		Name:         b.name,
		ExpectedType: ParseExpectedType(b.typeStr),
		Range:        fidRange,
		Status:       ParseRegistryStatus(b.statusStr),
		Since:        b.since,
		Description:  b.description,
	}
}
