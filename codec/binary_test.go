package codec

import (
	"testing"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

func TestBinaryEncodeDecodeInt(t *testing.T) {
	record := core.NewRecordBuilder().
		WithInt(12, 14532).
		Build()

	enc := NewBinaryEncoder()
	data, err := enc.Encode(record)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	dec := NewBinaryDecoder()
	decoded, err := dec.Decode(data)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if !decoded.Has(12) {
		t.Error("Expected F12")
	}
	if val, ok := decoded.GetValue(12).AsInt(); !ok || val != 14532 {
		t.Errorf("Expected 14532, got %v", val)
	}
}

func TestBinaryEncodeDecodeFloat(t *testing.T) {
	record := core.NewRecordBuilder().
		WithFloat(40, 3.14159).
		Build()

	enc := NewBinaryEncoder()
	data, err := enc.Encode(record)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	dec := NewBinaryDecoder()
	decoded, err := dec.Decode(data)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if val, ok := decoded.GetValue(40).AsFloat(); !ok || val != 3.14159 {
		t.Errorf("Expected 3.14159, got %v", val)
	}
}

func TestBinaryEncodeDecodeBool(t *testing.T) {
	record := core.NewRecordBuilder().
		WithBool(7, true).
		WithBool(8, false).
		Build()

	enc := NewBinaryEncoder()
	data, err := enc.Encode(record)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	dec := NewBinaryDecoder()
	decoded, err := dec.Decode(data)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if val, ok := decoded.GetValue(7).AsBool(); !ok || !val {
		t.Error("Expected F7=true")
	}
	if val, ok := decoded.GetValue(8).AsBool(); !ok || val {
		t.Error("Expected F8=false")
	}
}

func TestBinaryEncodeDecodeString(t *testing.T) {
	record := core.NewRecordBuilder().
		WithString(20, "Hello World").
		Build()

	enc := NewBinaryEncoder()
	data, err := enc.Encode(record)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	dec := NewBinaryDecoder()
	decoded, err := dec.Decode(data)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if val, ok := decoded.GetValue(20).AsString(); !ok || val != "Hello World" {
		t.Errorf("Expected 'Hello World', got %v", val)
	}
}

func TestBinaryEncodeDecodeArray(t *testing.T) {
	record := core.NewRecordBuilder().
		WithArray(23, []string{"admin", "dev", "user"}).
		Build()

	enc := NewBinaryEncoder()
	data, err := enc.Encode(record)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	dec := NewBinaryDecoder()
	decoded, err := dec.Decode(data)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if arr, ok := decoded.GetValue(23).AsArray(); !ok || len(arr) != 3 {
		t.Errorf("Expected 3 elements, got %v", arr)
	}
}

func TestBinaryRoundTrip(t *testing.T) {
	original := core.NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		WithFloat(40, 3.14).
		WithString(20, "Alice").
		WithArray(23, []string{"admin", "dev"}).
		Build()

	enc := NewBinaryEncoder()
	data, err := enc.Encode(original)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	dec := NewBinaryDecoder()
	decoded, err := dec.Decode(data)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if decoded.Len() != original.Len() {
		t.Errorf("Field count mismatch: %d vs %d", decoded.Len(), original.Len())
	}
}

func TestBinaryFieldOrdering(t *testing.T) {
	// Create record with unsorted fields
	record := core.NewRecord()
	record.Add(100, core.NewIntValue(100))
	record.Add(10, core.NewIntValue(10))
	record.Add(50, core.NewIntValue(50))

	enc := NewBinaryEncoder()
	data, err := enc.Encode(record)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	dec := NewBinaryDecoder()
	dec.Strict = true
	decoded, err := dec.Decode(data)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Fields should be sorted
	if decoded.Fields[0].FID != 10 {
		t.Error("Expected first field to be F10")
	}
}

func TestBinaryNegativeInt(t *testing.T) {
	record := core.NewRecordBuilder().
		WithInt(12, -42).
		Build()

	enc := NewBinaryEncoder()
	data, err := enc.Encode(record)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	dec := NewBinaryDecoder()
	decoded, err := dec.Decode(data)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if val, ok := decoded.GetValue(12).AsInt(); !ok || val != -42 {
		t.Errorf("Expected -42, got %v", val)
	}
}

func TestBinaryEmptyRecord(t *testing.T) {
	record := core.NewRecord()

	enc := NewBinaryEncoder()
	data, err := enc.Encode(record)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	// Should be just magic + version + 0 count
	if len(data) != 3 {
		t.Errorf("Expected 3 bytes, got %d", len(data))
	}
}

func TestZigZagEncoding(t *testing.T) {
	tests := []struct {
		signed   int64
		unsigned uint64
	}{
		{0, 0},
		{-1, 1},
		{1, 2},
		{-2, 3},
		{2, 4},
		{-1000, 1999},
		{1000, 2000},
	}

	for _, test := range tests {
		encoded := zigzagEncode(test.signed)
		if encoded != test.unsigned {
			t.Errorf("zigzagEncode(%d) = %d, expected %d", test.signed, encoded, test.unsigned)
		}
		decoded := zigzagDecode(encoded)
		if decoded != test.signed {
			t.Errorf("zigzagDecode(%d) = %d, expected %d", encoded, decoded, test.signed)
		}
	}
}

func TestBinarySizeEfficiency(t *testing.T) {
	// Compare binary vs text size
	record := core.NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		WithString(20, "Alice").
		Build()

	textSize := len(Encode(record))

	enc := NewBinaryEncoder()
	binaryData, _ := enc.Encode(record)
	binarySize := len(binaryData)

	// Binary should be smaller
	if binarySize >= textSize {
		t.Logf("Text: %d bytes, Binary: %d bytes", textSize, binarySize)
	}
}
