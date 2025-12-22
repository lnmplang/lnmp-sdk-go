// Envelope Usage Example
//
// Demonstrates using LNMP envelopes for wrapping records with metadata
// for distributed tracing and observability.
package main

import (
	"fmt"

	lnmp "github.com/lnmplang/lnmp-sdk-go"
	"github.com/lnmplang/lnmp-sdk-go/envelope"
)

func main() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║            LNMP Envelope Usage Example                     ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Create a simple record
	record := lnmp.NewRecordBuilder().
		WithInt(1, 42).                  // entity_id
		WithString(5, "Sensor reading"). // user_message
		WithFloat(20, 23.5).             // value
		Build()

	// Wrap record with envelope metadata
	env := envelope.Wrap(record,
		envelope.WithSource("sensor-gateway-01"),
		envelope.WithTraceID("550e8400-e29b-41d4-a716-446655440000"),
		envelope.WithSpanID("a3c5f9d2-1234-5678"),
		envelope.WithLabels(map[string]string{
			"env":    "production",
			"region": "us-west-2",
		}),
	)

	fmt.Println("📦 Envelope Created:")
	fmt.Printf("   Source:    %s\n", env.Source)
	fmt.Printf("   TraceID:   %s\n", env.TraceID)
	fmt.Printf("   SpanID:    %s\n", env.SpanID)
	fmt.Printf("   CreatedAt: %d\n", env.CreatedAt)
	fmt.Printf("   Version:   %s\n", env.Version)
	fmt.Println()

	// Convert to HTTP headers
	headers := env.ToHeaders()
	fmt.Println("🌐 HTTP Headers:")
	for k, v := range headers {
		fmt.Printf("   %s: %s\n", k, v)
	}
	fmt.Println()

	// Binary encode/decode envelope
	codec := envelope.NewEnvelopeBinaryCodec()
	binary := codec.Encode(env)
	fmt.Printf("🔢 Binary Size: %d bytes\n", len(binary))

	decoded, err := codec.Decode(binary)
	if err != nil {
		fmt.Printf("❌ Decode failed: %v\n", err)
		return
	}

	fmt.Println("\n✅ Binary Roundtrip Verification:")
	fmt.Printf("   Source match:  %v\n", decoded.Source == env.Source)
	fmt.Printf("   TraceID match: %v\n", decoded.TraceID == env.TraceID)
	fmt.Printf("   SpanID match:  %v\n", decoded.SpanID == env.SpanID)
}
