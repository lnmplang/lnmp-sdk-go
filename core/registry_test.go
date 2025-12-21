package core

import (
	"testing"
)

func TestFidRegistry(t *testing.T) {
	t.Run("NewFidRegistry", func(t *testing.T) {
		reg := NewFidRegistry()
		if reg == nil {
			t.Fatal("NewFidRegistry returned nil")
		}
		if reg.Len() != 0 {
			t.Errorf("expected empty registry, got %d entries", reg.Len())
		}
	})

	t.Run("AddEntry", func(t *testing.T) {
		reg := NewFidRegistry()
		entry := &FidEntry{
			Fid:          Fid(100),
			Name:         "test_field",
			ExpectedType: TypeExpectInt,
			Range:        RangeCore,
			Status:       RegStatusActive,
		}
		reg.AddEntry(entry)

		if reg.Len() != 1 {
			t.Errorf("expected 1 entry, got %d", reg.Len())
		}

		got := reg.Get(Fid(100))
		if got == nil {
			t.Fatal("Get returned nil")
		}
		if got.Name != "test_field" {
			t.Errorf("expected name 'test_field', got '%s'", got.Name)
		}
	})

	t.Run("GetFidRange", func(t *testing.T) {
		tests := []struct {
			fid      Fid
			expected FidRange
		}{
			{0, RangeCore},
			{255, RangeCore},
			{256, RangeStandard},
			{16383, RangeStandard},
			{16384, RangeExtended},
			{32767, RangeExtended},
			{32768, RangePrivate},
			{65535, RangePrivate},
		}

		for _, tt := range tests {
			got := GetFidRange(tt.fid)
			if got != tt.expected {
				t.Errorf("GetFidRange(%d) = %v, want %v", tt.fid, got, tt.expected)
			}
		}
	})

	t.Run("ValidateField_Private", func(t *testing.T) {
		reg := NewFidRegistry()
		field := &Field{
			FID:   Fid(40000), // Private range
			Value: Value{Type: TypeString, Data: "anything"},
		}

		result := reg.ValidateField(field)
		if !result.Valid {
			t.Error("private range should always be valid")
		}
	})

	t.Run("ValidateField_Unknown", func(t *testing.T) {
		reg := NewFidRegistry()
		field := &Field{
			FID:   Fid(100), // Not in registry
			Value: Value{Type: TypeInt, Data: int64(123)},
		}

		result := reg.ValidateField(field)
		if result.Valid {
			t.Error("unknown FID should not be valid")
		}
		if result.ErrorType != ValidationUnknownFid {
			t.Errorf("expected ValidationUnknownFid, got %v", result.ErrorType)
		}
	})

	t.Run("ValidateField_TypeMatch", func(t *testing.T) {
		reg := NewFidRegistry()
		reg.AddEntry(&FidEntry{
			Fid:          Fid(100),
			Name:         "int_field",
			ExpectedType: TypeExpectInt,
			Status:       RegStatusActive,
		})

		field := &Field{
			FID:   Fid(100),
			Value: Value{Type: TypeInt, Data: int64(123)},
		}

		result := reg.ValidateField(field)
		if !result.Valid {
			t.Error("matching type should be valid")
		}
	})

	t.Run("ValidateField_TypeMismatch", func(t *testing.T) {
		reg := NewFidRegistry()
		reg.AddEntry(&FidEntry{
			Fid:          Fid(100),
			Name:         "int_field",
			ExpectedType: TypeExpectInt,
			Status:       RegStatusActive,
		})

		field := &Field{
			FID:   Fid(100),
			Value: Value{Type: TypeString, Data: "not an int"},
		}

		result := reg.ValidateField(field)
		if result.Valid {
			t.Error("type mismatch should not be valid")
		}
		if result.ErrorType != ValidationTypeMismatch {
			t.Errorf("expected ValidationTypeMismatch, got %v", result.ErrorType)
		}
	})

	t.Run("ParseExpectedType", func(t *testing.T) {
		tests := []struct {
			input    string
			expected ExpectedType
		}{
			{"int", TypeExpectInt},
			{"integer", TypeExpectInt},
			{"float", TypeExpectFloat},
			{"bool", TypeExpectBool},
			{"string", TypeExpectString},
			{"any", TypeExpectAny},
			{"unknown", TypeExpectAny},
		}

		for _, tt := range tests {
			got := ParseExpectedType(tt.input)
			if got != tt.expected {
				t.Errorf("ParseExpectedType(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		}
	})

	t.Run("ParseRegistryStatus", func(t *testing.T) {
		tests := []struct {
			input    string
			expected RegistryStatus
		}{
			{"ACTIVE", RegStatusActive},
			{"DEPRECATED", RegStatusDeprecated},
			{"TOMBSTONED", RegStatusTombstoned},
			{"PROPOSED", RegStatusProposed},
			{"unknown", RegStatusActive},
		}

		for _, tt := range tests {
			got := ParseRegistryStatus(tt.input)
			if got != tt.expected {
				t.Errorf("ParseRegistryStatus(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		}
	})
}

func TestRecordCanonical(t *testing.T) {
	t.Run("SortedFields", func(t *testing.T) {
		record := &Record{
			Fields: []Field{
				{FID: Fid(30), Value: Value{Type: TypeInt}},
				{FID: Fid(10), Value: Value{Type: TypeInt}},
				{FID: Fid(20), Value: Value{Type: TypeInt}},
			},
		}

		sorted := record.SortedFields()
		if len(sorted) != 3 {
			t.Fatalf("expected 3 fields, got %d", len(sorted))
		}
		if sorted[0].FID != 10 || sorted[1].FID != 20 || sorted[2].FID != 30 {
			t.Error("fields not sorted correctly")
		}
	})

	t.Run("IsCanonicalOrder", func(t *testing.T) {
		sorted := &Record{
			Fields: []Field{
				{FID: Fid(10)},
				{FID: Fid(20)},
				{FID: Fid(30)},
			},
		}
		if !sorted.IsCanonicalOrder() {
			t.Error("sorted record should be in canonical order")
		}

		unsorted := &Record{
			Fields: []Field{
				{FID: Fid(30)},
				{FID: Fid(10)},
				{FID: Fid(20)},
			},
		}
		if unsorted.IsCanonicalOrder() {
			t.Error("unsorted record should not be in canonical order")
		}
	})

	t.Run("ValidateFieldOrdering", func(t *testing.T) {
		sorted := &Record{
			Fields: []Field{
				{FID: Fid(10)},
				{FID: Fid(20)},
			},
		}
		if err := sorted.ValidateFieldOrdering(); err != nil {
			t.Errorf("sorted record should have no ordering error: %v", err)
		}

		unsorted := &Record{
			Fields: []Field{
				{FID: Fid(20)},
				{FID: Fid(10)},
			},
		}
		if err := unsorted.ValidateFieldOrdering(); err == nil {
			t.Error("unsorted record should have ordering error")
		}
	})

	t.Run("CanonicalEq", func(t *testing.T) {
		r1 := &Record{
			Fields: []Field{
				{FID: Fid(10), Value: Value{Type: TypeInt, Data: int64(1)}},
				{FID: Fid(20), Value: Value{Type: TypeInt, Data: int64(2)}},
			},
		}
		r2 := &Record{
			Fields: []Field{
				{FID: Fid(20), Value: Value{Type: TypeInt, Data: int64(2)}},
				{FID: Fid(10), Value: Value{Type: TypeInt, Data: int64(1)}},
			},
		}

		if !r1.CanonicalEq(r2) {
			t.Error("records with same fields in different order should be canonically equal")
		}
	})
}
