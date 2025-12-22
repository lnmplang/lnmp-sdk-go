// Binary Roundtrip Example
//
// Demonstrates encoding LNMP records to binary format and decoding back,
// verifying data integrity across the roundtrip.
package main

import (
	"bytes"
	"encoding/hex"
	"fmt"

	lnmp "github.com/lnmplang/lnmp-sdk-go"
)

func main() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║          LNMP Binary Roundtrip Example                     ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Create a record with various data types
	record := lnmp.NewRecordBuilder().
		WithInt(1, 12345).                                      // entity_id
		WithString(5, "Hello, LNMP!").                          // user_message
		WithBool(7, true).                                      // is_complete
		WithFloat(20, 0.95).                                    // score
		WithArray(23, []string{"binary", "roundtrip", "test"}). // tags
		Build()

	fmt.Println("📦 Original Record:")
	for _, f := range record.Fields {
		fmt.Printf("   F%d = %v\n", f.FID, f.Value)
	}

	// Encode to binary
	encoder := lnmp.NewBinaryEncoder()
	binaryData, err := encoder.Encode(record)
	if err != nil {
		fmt.Printf("❌ Encode failed: %v\n", err)
		return
	}

	fmt.Println("\n🔢 Binary Representation:")
	fmt.Printf("   Size: %d bytes\n", len(binaryData))
	fmt.Printf("   Hex:  %s...\n", hex.EncodeToString(binaryData[:min(32, len(binaryData))]))

	// Decode from binary
	decoder := lnmp.NewBinaryDecoder()
	decoded, err := decoder.Decode(binaryData)
	if err != nil {
		fmt.Printf("❌ Decode failed: %v\n", err)
		return
	}

	fmt.Println("\n📤 Decoded Record:")
	for _, f := range decoded.Fields {
		fmt.Printf("   F%d = %v\n", f.FID, f.Value)
	}

	// Verify roundtrip
	fmt.Println("\n🔄 Roundtrip Verification:")
	encAgain, _ := encoder.Encode(decoded)
	if bytes.Equal(binaryData, encAgain) {
		fmt.Println("   ✅ Binary data matches - roundtrip successful!")
	} else {
		fmt.Println("   ❌ Binary data differs - roundtrip failed!")
	}

	// Compare text encoding
	textEncoder := lnmp.NewEncoder()
	original := textEncoder.Encode(record)
	roundtrip := textEncoder.Encode(decoded)

	if original == roundtrip {
		fmt.Println("   ✅ Text encoding matches - data preserved!")
	} else {
		fmt.Println("   ❌ Text encoding differs - data corruption!")
	}

	// Multiple roundtrips
	fmt.Println("\n🔁 Multiple Roundtrip Test:")
	data := binaryData
	for i := 0; i < 10; i++ {
		dec, _ := decoder.Decode(data)
		data, _ = encoder.Encode(dec)
	}
	if bytes.Equal(data, binaryData) {
		fmt.Println("   ✅ 10 roundtrips - data stable!")
	} else {
		fmt.Println("   ❌ Data changed after roundtrips!")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
