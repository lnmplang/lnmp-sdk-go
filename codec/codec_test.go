package codec

import (
	"testing"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

func TestParseSimple(t *testing.T) {
	record, err := Parse("F12=14532;F7=1")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if record.Len() != 2 {
		t.Errorf("Expected 2 fields, got %d", record.Len())
	}

	// Check F12
	f12 := record.Get(12)
	if f12 == nil {
		t.Fatal("Expected F12")
	}
	if val, ok := f12.Value.AsInt(); !ok || val != 14532 {
		t.Errorf("Expected F12=14532, got %v", f12.Value.Data)
	}

	// Check F7
	f7 := record.Get(7)
	if f7 == nil {
		t.Fatal("Expected F7")
	}
	if val, ok := f7.Value.AsBool(); !ok || !val {
		t.Errorf("Expected F7=true, got %v", f7.Value.Data)
	}
}

func TestParseQuotedString(t *testing.T) {
	record, err := Parse(`F20="Hello World"`)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	f20 := record.Get(20)
	if f20 == nil {
		t.Fatal("Expected F20")
	}

	if val, ok := f20.Value.AsString(); !ok || val != "Hello World" {
		t.Errorf("Expected 'Hello World', got '%v'", f20.Value.Data)
	}
}

func TestParseEscapes(t *testing.T) {
	record, err := Parse(`F20="line1\nline2\ttab"`)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	f20 := record.Get(20)
	expected := "line1\nline2\ttab"
	if val, _ := f20.Value.AsString(); val != expected {
		t.Errorf("Expected %q, got %q", expected, val)
	}
}

func TestParseFloat(t *testing.T) {
	record, err := Parse("F40=3.14")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	f40 := record.Get(40)
	if val, ok := f40.Value.AsFloat(); !ok || val != 3.14 {
		t.Errorf("Expected 3.14, got %v", f40.Value.Data)
	}
}

func TestParseArray(t *testing.T) {
	record, err := Parse(`F23=["admin","dev"]`)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	f23 := record.Get(23)
	arr, ok := f23.Value.AsArray()
	if !ok {
		t.Fatal("Expected array")
	}

	if len(arr) != 2 || arr[0] != "admin" || arr[1] != "dev" {
		t.Errorf("Expected [admin,dev], got %v", arr)
	}
}

func TestParseNested(t *testing.T) {
	record, err := Parse("F70={F12=42;F7=1}")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	f70 := record.Get(70)
	nested, ok := f70.Value.AsNested()
	if !ok {
		t.Fatal("Expected nested record")
	}

	if nested.Len() != 2 {
		t.Errorf("Expected 2 fields in nested, got %d", nested.Len())
	}
}

func TestParseMultiline(t *testing.T) {
	input := `F7=1
F12=14532
F20=Alice`

	record, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if record.Len() != 3 {
		t.Errorf("Expected 3 fields, got %d", record.Len())
	}
}

func TestParseTypeHint(t *testing.T) {
	record, err := Parse("F12:i=14532")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	f12 := record.Get(12)
	if f12.TypeHint == nil || *f12.TypeHint != "i" {
		t.Error("Expected type hint 'i'")
	}
}

func TestEncodeSimple(t *testing.T) {
	record := core.NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		Build()

	encoded := Encode(record)
	expected := "F7=1\nF12=14532"
	if encoded != expected {
		t.Errorf("Expected %q, got %q", expected, encoded)
	}
}

func TestEncodeInline(t *testing.T) {
	record := core.NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		Build()

	encoded := EncodeInline(record)
	expected := "F7=1;F12=14532"
	if encoded != expected {
		t.Errorf("Expected %q, got %q", expected, encoded)
	}
}

func TestRoundTrip(t *testing.T) {
	original := `F7=1;F12=14532;F20="Alice"`

	record, err := Parse(original)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	encoded := EncodeInline(record)

	// Parse again
	record2, err := Parse(encoded)
	if err != nil {
		t.Fatalf("Second parse failed: %v", err)
	}

	if record.Len() != record2.Len() {
		t.Errorf("Field count mismatch: %d vs %d", record.Len(), record2.Len())
	}
}
