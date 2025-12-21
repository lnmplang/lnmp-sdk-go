package core

import (
	"testing"
)

func TestComputeInt(t *testing.T) {
	value := NewIntValue(14532)
	checksum := Compute(12, "i", &value)

	// Should be deterministic
	checksum2 := Compute(12, "i", &value)
	if checksum != checksum2 {
		t.Error("Checksum should be deterministic")
	}

	// Should be non-zero
	if checksum == 0 {
		t.Error("Checksum should be non-zero")
	}
}

func TestComputeDifferentFID(t *testing.T) {
	value := NewIntValue(14532)
	checksum1 := Compute(12, "i", &value)
	checksum2 := Compute(13, "i", &value)

	if checksum1 == checksum2 {
		t.Error("Different FIDs should produce different checksums")
	}
}

func TestComputeDifferentTypeHint(t *testing.T) {
	value := NewIntValue(14532)
	checksum1 := Compute(12, "i", &value)
	checksum2 := Compute(12, "f", &value)

	if checksum1 == checksum2 {
		t.Error("Different type hints should produce different checksums")
	}
}

func TestComputeDifferentValue(t *testing.T) {
	value1 := NewIntValue(14532)
	value2 := NewIntValue(14533)
	checksum1 := Compute(12, "i", &value1)
	checksum2 := Compute(12, "i", &value2)

	if checksum1 == checksum2 {
		t.Error("Different values should produce different checksums")
	}
}

func TestValidate(t *testing.T) {
	value := NewIntValue(14532)
	checksum := Compute(12, "i", &value)

	if !Validate(12, "i", &value, checksum) {
		t.Error("Valid checksum should pass validation")
	}

	if Validate(12, "i", &value, checksum+1) {
		t.Error("Invalid checksum should fail validation")
	}
}

func TestFormatChecksum(t *testing.T) {
	tests := []struct {
		checksum uint32
		expected string
	}{
		{0x36AAE667, "36AAE667"},
		{0x00000001, "00000001"},
		{0xFFFFFFFF, "FFFFFFFF"},
	}

	for _, test := range tests {
		result := FormatChecksum(test.checksum)
		if result != test.expected {
			t.Errorf("FormatChecksum(%X) = %s, expected %s", test.checksum, result, test.expected)
		}
		if len(result) != 8 {
			t.Errorf("Formatted checksum should be 8 chars, got %d", len(result))
		}
	}
}

func TestParseChecksum(t *testing.T) {
	tests := []struct {
		input    string
		expected uint32
		valid    bool
	}{
		{"36AAE667", 0x36AAE667, true},
		{"0x36AAE667", 0x36AAE667, true},
		{"00000001", 0x00000001, true},
		{"FFFFFFFF", 0xFFFFFFFF, true},
		{"ffffffff", 0xFFFFFFFF, true},
		{"invalid", 0, false},
		{"", 0, false},
		{"123", 0, false},      // Too short
		{"GGGGGGGG", 0, false}, // Invalid hex
	}

	for _, test := range tests {
		result, ok := ParseChecksum(test.input)
		if ok != test.valid {
			t.Errorf("ParseChecksum(%s) valid = %v, expected %v", test.input, ok, test.valid)
		}
		if ok && result != test.expected {
			t.Errorf("ParseChecksum(%s) = %X, expected %X", test.input, result, test.expected)
		}
	}
}

func TestFormatParseRoundTrip(t *testing.T) {
	original := uint32(0x36AAE667)
	formatted := FormatChecksum(original)
	parsed, ok := ParseChecksum(formatted)

	if !ok {
		t.Error("Should parse formatted checksum")
	}
	if parsed != original {
		t.Errorf("Round-trip failed: %X != %X", parsed, original)
	}
}

func TestSerializeBool(t *testing.T) {
	trueVal := NewBoolValue(true)
	falseVal := NewBoolValue(false)

	if serializeValue(&trueVal) != "1" {
		t.Error("True should serialize as '1'")
	}
	if serializeValue(&falseVal) != "0" {
		t.Error("False should serialize as '0'")
	}
}

func TestSerializeFloat(t *testing.T) {
	tests := []struct {
		value    float64
		expected string
	}{
		{3.14, "3.14"},
		{3.0, "3"},
		{0.0, "0"},
		{-5.0, "-5"},
		{0.5, "0.5"},
	}

	for _, test := range tests {
		val := NewFloatValue(test.value)
		result := serializeValue(&val)
		if result != test.expected {
			t.Errorf("serializeValue(%f) = %s, expected %s", test.value, result, test.expected)
		}
	}
}

func TestSerializeStringArray(t *testing.T) {
	val := NewArrayValue([]string{"admin", "developer", "user"})
	result := serializeValue(&val)
	expected := "admin,developer,user"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestSerializeNestedRecord(t *testing.T) {
	record := NewRecordBuilder().
		WithInt(12, 1).
		WithBool(7, true).
		Build()

	val := NewNestedValue(record)
	result := serializeValue(&val)

	// Fields should be sorted (7 before 12)
	expected := "{7:b:1;12:i:1}"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestComputeNestedRecord(t *testing.T) {
	record := NewRecordBuilder().
		WithInt(12, 1).
		Build()

	val := NewNestedValue(record)
	checksum1 := Compute(50, "r", &val)
	checksum2 := Compute(50, "r", &val)

	if checksum1 != checksum2 {
		t.Error("Nested record checksum should be deterministic")
	}
}

func TestInferTypeHint(t *testing.T) {
	tests := []struct {
		value    Value
		expected string
	}{
		{NewIntValue(42), "i"},
		{NewFloatValue(3.14), "f"},
		{NewBoolValue(true), "b"},
		{NewStringValue("test"), "s"},
		{NewArrayValue([]string{"a"}), "sa"},
	}

	for _, test := range tests {
		result := inferTypeHint(&test.value)
		if result != test.expected {
			t.Errorf("inferTypeHint(%v) = %s, expected %s", test.value.Type, result, test.expected)
		}
	}
}

func TestTypeHintValidates(t *testing.T) {
	intVal := NewIntValue(42)
	floatVal := NewFloatValue(3.14)
	boolVal := NewBoolValue(true)
	strVal := NewStringValue("test")

	if !TypeHintInt.Validates(&intVal) {
		t.Error("TypeHintInt should validate int")
	}
	if !TypeHintFloat.Validates(&floatVal) {
		t.Error("TypeHintFloat should validate float")
	}
	if !TypeHintBool.Validates(&boolVal) {
		t.Error("TypeHintBool should validate bool")
	}
	if !TypeHintString.Validates(&strVal) {
		t.Error("TypeHintString should validate string")
	}

	// Cross-type should fail
	if TypeHintInt.Validates(&strVal) {
		t.Error("TypeHintInt should not validate string")
	}
}
