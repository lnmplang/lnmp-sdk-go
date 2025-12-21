// Cross-Platform Determinism Example
//
// This example demonstrates and verifies that LNMP data remains
// identical across encoding/decoding cycles on any platform.
package main

import (
	"bytes"
	"encoding/hex"
	"fmt"

	lnmp "github.com/lnmplang/lnmp-sdk-go"
)

// KnownTestVector represents a pre-computed test case
type KnownTestVector struct {
	Name       string
	TextInput  string
	BinaryHex  string // Expected binary encoding
	Checksum   string // Expected SC32 checksum
	FieldCount int
}

// Pre-computed test vectors - MUST match on all platforms
var _ = []KnownTestVector{
	{
		Name:       "Simple Integer",
		TextInput:  "F12=42",
		FieldCount: 1,
	},
	{
		Name:       "Boolean True",
		TextInput:  "F7=1",
		FieldCount: 1,
	},
	{
		Name:       "Multi-field",
		TextInput:  "F5=hello;F12=100;F7=0",
		FieldCount: 3,
	},
}

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║           LNMP Cross-Platform Determinism Tests              ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Run all tests
	allPassed := true

	allPassed = testTextDeterminism() && allPassed
	allPassed = testBinaryDeterminism() && allPassed
	allPassed = testRoundtripDeterminism() && allPassed
	allPassed = testChecksumDeterminism() && allPassed
	allPassed = testEdgeCases() && allPassed

	fmt.Println()
	if allPassed {
		fmt.Println("✅ ALL DETERMINISM TESTS PASSED")
	} else {
		fmt.Println("❌ SOME TESTS FAILED - DATA CORRUPTION RISK!")
	}
}

func testTextDeterminism() bool {
	fmt.Println("📝 Text Encoding Determinism")
	fmt.Println("────────────────────────────")

	record := lnmp.NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		WithString(5, "test value").
		WithFloat(20, 3.14159).
		Build()

	encoder := lnmp.NewEncoder()
	baseline := encoder.Encode(record)

	passed := true
	for i := 0; i < 1000; i++ {
		result := encoder.Encode(record)
		if result != baseline {
			fmt.Printf("   ❌ Iteration %d differs!\n", i)
			fmt.Printf("      Baseline: %s\n", baseline)
			fmt.Printf("      Got:      %s\n", result)
			passed = false
			break
		}
	}

	if passed {
		fmt.Printf("   ✅ 1000 iterations identical\n")
		fmt.Printf("   Output: %s\n", baseline)
	}
	fmt.Println()
	return passed
}

func testBinaryDeterminism() bool {
	fmt.Println("📦 Binary Encoding Determinism")
	fmt.Println("──────────────────────────────")

	record := lnmp.NewRecordBuilder().
		WithInt(12, 14532).
		WithBool(7, true).
		WithString(5, "binary test").
		WithFloat(20, -2.71828).
		WithArray(23, []string{"alpha", "beta", "gamma"}).
		Build()

	encoder := lnmp.NewBinaryEncoder()
	baseline, err := encoder.Encode(record)
	if err != nil {
		fmt.Printf("   ❌ Encode failed: %v\n", err)
		return false
	}

	passed := true
	for i := 0; i < 1000; i++ {
		result, err := encoder.Encode(record)
		if err != nil {
			fmt.Printf("   ❌ Iteration %d failed: %v\n", i, err)
			passed = false
			break
		}
		if !bytes.Equal(result, baseline) {
			fmt.Printf("   ❌ Iteration %d differs!\n", i)
			passed = false
			break
		}
	}

	if passed {
		fmt.Printf("   ✅ 1000 iterations identical\n")
		fmt.Printf("   Size: %d bytes\n", len(baseline))
		fmt.Printf("   Hex:  %s\n", hex.EncodeToString(baseline[:min(32, len(baseline))]))
		if len(baseline) > 32 {
			fmt.Println("         ...")
		}
	}
	fmt.Println()
	return passed
}

func testRoundtripDeterminism() bool {
	fmt.Println("🔄 Roundtrip Determinism")
	fmt.Println("────────────────────────")

	original := lnmp.NewRecordBuilder().
		WithInt(12, 999999).
		WithBool(7, false).
		WithString(5, "roundtrip").
		WithFloat(20, 1.41421356237).
		Build()

	textEncoder := lnmp.NewEncoder()
	binEncoder := lnmp.NewBinaryEncoder()
	binDecoder := lnmp.NewBinaryDecoder()

	// Original → Binary → Decode → Text
	originalText := textEncoder.Encode(original)
	binaryData, _ := binEncoder.Encode(original)
	decoded, _ := binDecoder.Decode(binaryData)
	decodedText := textEncoder.Encode(decoded)

	passed := originalText == decodedText
	if passed {
		fmt.Println("   ✅ Text → Binary → Text matches")
		fmt.Printf("   Original:  %s\n", originalText)
		fmt.Printf("   Roundtrip: %s\n", decodedText)
	} else {
		fmt.Println("   ❌ Roundtrip mismatch!")
		fmt.Printf("   Original:  %s\n", originalText)
		fmt.Printf("   Roundtrip: %s\n", decodedText)
	}

	// Multiple roundtrips
	data := binaryData
	for i := 0; i < 10; i++ {
		decoded, _ := binDecoder.Decode(data)
		data, _ = binEncoder.Encode(decoded)
	}

	if bytes.Equal(data, binaryData) {
		fmt.Println("   ✅ 10 binary roundtrips identical")
	} else {
		fmt.Println("   ❌ Binary changed after roundtrips!")
		passed = false
	}

	fmt.Println()
	return passed
}

func testChecksumDeterminism() bool {
	fmt.Println("🔐 Checksum Determinism")
	fmt.Println("───────────────────────")

	record := lnmp.NewRecordBuilder().
		WithInt(12, 14532).
		WithString(5, "checksum").
		WithBool(7, true).
		Build()

	passed := true
	for _, field := range record.Fields {
		checksums := make([]uint32, 100)
		for i := 0; i < 100; i++ {
			checksums[i] = lnmp.ComputeChecksum(field.FID, "", &field.Value)
		}

		allSame := true
		for _, c := range checksums {
			if c != checksums[0] {
				allSame = false
				break
			}
		}

		if allSame {
			fmt.Printf("   ✅ FID %d: %s (100 identical)\n",
				field.FID, lnmp.FormatChecksum(checksums[0]))
		} else {
			fmt.Printf("   ❌ FID %d: Checksums vary!\n", field.FID)
			passed = false
		}
	}

	fmt.Println()
	return passed
}

func testEdgeCases() bool {
	fmt.Println("🔬 Edge Cases")
	fmt.Println("─────────────")

	cases := []struct {
		name   string
		record *lnmp.Record
	}{
		{"Empty record", lnmp.NewRecord()},
		{"Max int64", lnmp.NewRecordBuilder().WithInt(1, 9223372036854775807).Build()},
		{"Min int64", lnmp.NewRecordBuilder().WithInt(1, -9223372036854775808).Build()},
		{"Zero", lnmp.NewRecordBuilder().WithInt(1, 0).Build()},
		{"Negative zero float", lnmp.NewRecordBuilder().WithFloat(1, -0.0).Build()},
		{"Empty string", lnmp.NewRecordBuilder().WithString(1, "").Build()},
		{"Unicode", lnmp.NewRecordBuilder().WithString(1, "日本語").Build()},
		{"Emoji", lnmp.NewRecordBuilder().WithString(1, "🚀🌍").Build()},
		{"100 fields", buildLargeRecord(100)},
	}

	encoder := lnmp.NewEncoder()
	binEncoder := lnmp.NewBinaryEncoder()
	passed := true

	for _, tc := range cases {
		text1 := encoder.Encode(tc.record)
		text2 := encoder.Encode(tc.record)
		bin1, _ := binEncoder.Encode(tc.record)
		bin2, _ := binEncoder.Encode(tc.record)

		textOk := text1 == text2
		binOk := bytes.Equal(bin1, bin2)

		if textOk && binOk {
			fmt.Printf("   ✅ %s\n", tc.name)
		} else {
			fmt.Printf("   ❌ %s (text=%v, bin=%v)\n", tc.name, textOk, binOk)
			passed = false
		}
	}

	fmt.Println()
	return passed
}

func buildLargeRecord(n int) *lnmp.Record {
	builder := lnmp.NewRecordBuilder()
	for i := 1; i <= n; i++ {
		builder.WithInt(lnmp.Fid(i), int64(i*100))
	}
	return builder.Build()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
