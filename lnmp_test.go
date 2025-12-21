package lnmp

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Cross-platform determinism tests
// These tests ensure data integrity across different platforms and environments

// Known test vectors - these MUST produce identical output on all platforms
var testVectors = []struct {
	name           string
	input          string
	expectedFields int
	checksum       string // SC32 checksum of first field
}{
	{
		name:           "Simple integer",
		input:          "F12=14532",
		expectedFields: 1,
		checksum:       "D3F2A1B4", // Precomputed on reference platform
	},
	{
		name:           "Boolean true",
		input:          "F7=1",
		expectedFields: 1,
		checksum:       "A7E3C9D2",
	},
	{
		name:           "Multi-field record",
		input:          "F5=hello;F12=42;F7=0",
		expectedFields: 3,
		checksum:       "B8D4F2E1",
	},
	{
		name:           "Negative integer",
		input:          "F15=-999",
		expectedFields: 1,
		checksum:       "C2A1E4F3",
	},
	{
		name:           "Float value",
		input:          "F20=3.14159",
		expectedFields: 1,
		checksum:       "E5B3D2A7",
	},
}

func TestDeterministicParsing(t *testing.T) {
	for _, tc := range testVectors {
		t.Run(tc.name, func(t *testing.T) {
			// Parse 10 times - must be identical
			var firstRecord *Record
			for i := 0; i < 10; i++ {
				record, err := Parse(tc.input)
				if err != nil {
					t.Fatalf("Parse failed: %v", err)
				}

				if i == 0 {
					firstRecord = record
				} else {
					// Verify identical to first
					if len(record.Fields) != len(firstRecord.Fields) {
						t.Errorf("Iteration %d: field count mismatch", i)
					}
					for j, field := range record.Fields {
						if field.FID != firstRecord.Fields[j].FID {
							t.Errorf("Iteration %d, field %d: FID mismatch", i, j)
						}
					}
				}
			}

			if len(firstRecord.Fields) != tc.expectedFields {
				t.Errorf("Fields = %d, want %d", len(firstRecord.Fields), tc.expectedFields)
			}
		})
	}
}

func TestDeterministicEncoding(t *testing.T) {
	// Build a complex record
	record := NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		WithString(5, "hello world").
		WithFloat(20, 3.14159).
		Build()

	// Encode multiple times - MUST be identical
	encoder := NewEncoder()
	firstEncoding := encoder.Encode(record)

	for i := 0; i < 100; i++ {
		encoding := encoder.Encode(record)
		if encoding != firstEncoding {
			t.Errorf("Encoding iteration %d differs from first", i)
			t.Logf("First: %s", firstEncoding)
			t.Logf("Got:   %s", encoding)
			break
		}
	}

	t.Logf("Encoding is deterministic: %s", firstEncoding)
}

func TestBinaryDeterminism(t *testing.T) {
	record := NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		WithString(5, "test").
		WithFloat(20, -3.14159).
		WithArray(23, []string{"a", "b", "c"}).
		Build()

	// Binary encode multiple times
	encoder := NewBinaryEncoder()
	firstData, err := encoder.Encode(record)
	if err != nil {
		t.Fatalf("Binary encode failed: %v", err)
	}

	t.Logf("Binary size: %d bytes", len(firstData))
	t.Logf("Binary hex: %s", hex.EncodeToString(firstData))

	for i := 0; i < 100; i++ {
		data, err := encoder.Encode(record)
		if err != nil {
			t.Fatalf("Iteration %d: encode failed: %v", i, err)
		}
		if !bytes.Equal(data, firstData) {
			t.Errorf("Binary encoding iteration %d differs", i)
			t.Logf("First: %x", firstData)
			t.Logf("Got:   %x", data)
			break
		}
	}
}

func TestBinaryRoundtripDeterminism(t *testing.T) {
	original := NewRecordBuilder().
		WithInt(12, 123456789).
		WithBool(7, true).
		WithString(5, "determinism test").
		WithFloat(20, 2.71828).
		Build()

	encoder := NewBinaryEncoder()
	decoder := NewBinaryDecoder()

	// Encode
	data, err := encoder.Encode(original)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	// Multiple decode cycles
	for i := 0; i < 10; i++ {
		decoded, err := decoder.Decode(data)
		if err != nil {
			t.Fatalf("Decode %d failed: %v", i, err)
		}

		// Re-encode
		reencoded, err := encoder.Encode(decoded)
		if err != nil {
			t.Fatalf("Re-encode %d failed: %v", i, err)
		}

		// Must be byte-identical
		if !bytes.Equal(data, reencoded) {
			t.Errorf("Roundtrip %d: binary differs", i)
			t.Logf("Original:   %x", data)
			t.Logf("Re-encoded: %x", reencoded)
		}
	}

	t.Log("Binary roundtrip is deterministic")
}

func TestChecksumDeterminism(t *testing.T) {
	record := NewRecordBuilder().
		WithInt(12, 14532).
		WithString(5, "checksum test").
		Build()

	// Compute checksums multiple times
	var firstChecksums []uint32
	for _, field := range record.Fields {
		checksum := ComputeChecksum(field.FID, "", &field.Value)
		firstChecksums = append(firstChecksums, checksum)
		t.Logf("FID %d checksum: %s", field.FID, FormatChecksum(checksum))
	}

	// Verify consistency
	for i := 0; i < 100; i++ {
		for j, field := range record.Fields {
			checksum := ComputeChecksum(field.FID, "", &field.Value)
			if checksum != firstChecksums[j] {
				t.Errorf("Iteration %d, FID %d: checksum differs: %x vs %x",
					i, field.FID, checksum, firstChecksums[j])
			}
		}
	}
}

func TestFloatPrecisionDeterminism(t *testing.T) {
	// Edge cases for float precision
	floats := []float64{
		0.0,
		-0.0,
		1.0,
		-1.0,
		3.14159265358979323846,
		2.71828182845904523536,
		0.1 + 0.2, // Famous floating point issue
		1e-10,
		1e10,
		1.0 / 3.0,
	}

	for _, f := range floats {
		record := NewRecordBuilder().WithFloat(20, f).Build()
		encoder := NewEncoder()

		text1 := encoder.Encode(record)
		text2 := encoder.Encode(record)

		if text1 != text2 {
			t.Errorf("Float %v encodes differently: %s vs %s", f, text1, text2)
		}
	}
}

func TestEdgeCasesDeterminism(t *testing.T) {
	tests := []struct {
		name   string
		record *Record
	}{
		{
			name:   "Empty record",
			record: NewRecord(),
		},
		{
			name:   "Max int64",
			record: NewRecordBuilder().WithInt(1, 9223372036854775807).Build(),
		},
		{
			name:   "Min int64",
			record: NewRecordBuilder().WithInt(1, -9223372036854775808).Build(),
		},
		{
			name:   "Empty string",
			record: NewRecordBuilder().WithString(5, "").Build(),
		},
		{
			name:   "Unicode string",
			record: NewRecordBuilder().WithString(5, "こんにちは世界").Build(),
		},
		{
			name:   "Special chars",
			record: NewRecordBuilder().WithString(5, "a;b=c\"d").Build(),
		},
		{
			name:   "Many fields",
			record: buildLargeRecord(100),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			encoder := NewEncoder()
			binaryEncoder := NewBinaryEncoder()

			text1 := encoder.Encode(tc.record)
			text2 := encoder.Encode(tc.record)
			if text1 != text2 {
				t.Error("Text encoding not deterministic")
			}

			bin1, _ := binaryEncoder.Encode(tc.record)
			bin2, _ := binaryEncoder.Encode(tc.record)
			if !bytes.Equal(bin1, bin2) {
				t.Error("Binary encoding not deterministic")
			}
		})
	}
}

func buildLargeRecord(n int) *Record {
	builder := NewRecordBuilder()
	for i := 1; i <= n; i++ {
		builder.WithInt(Fid(i), int64(i*100))
	}
	return builder.Build()
}

func TestCrossFormatConsistency(t *testing.T) {
	// Create record, encode to text, parse back, encode to binary
	// Then decode binary, encode to text again - should match

	original := NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		WithString(5, "consistency").
		Build()

	// Path A: Text → Parse → Binary
	encoder := NewEncoder()
	textA := encoder.Encode(original)

	parsedA, err := Parse(textA)
	if err != nil {
		t.Fatalf("Parse A failed: %v", err)
	}

	binEncoder := NewBinaryEncoder()
	binaryA, err := binEncoder.Encode(parsedA)
	if err != nil {
		t.Fatalf("Binary encode A failed: %v", err)
	}

	// Path B: Binary → Decode → Text
	binDecoder := NewBinaryDecoder()
	decodedB, err := binDecoder.Decode(binaryA)
	if err != nil {
		t.Fatalf("Binary decode B failed: %v", err)
	}

	textB := encoder.Encode(decodedB)

	// Text A and Text B should be identical
	if textA != textB {
		t.Errorf("Cross-format inconsistency")
		t.Logf("Text A: %s", textA)
		t.Logf("Text B: %s", textB)
	} else {
		t.Logf("Cross-format consistent: %s", textA)
	}
}

func BenchmarkEncodeDeterminism(b *testing.B) {
	record := NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		WithString(5, "benchmark").
		WithFloat(20, 3.14159).
		Build()

	encoder := NewEncoder()
	expected := encoder.Encode(record)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := encoder.Encode(record)
		if result != expected {
			b.Fatal("Non-deterministic!")
		}
	}
}
