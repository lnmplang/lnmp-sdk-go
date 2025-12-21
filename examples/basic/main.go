package main

import (
	"fmt"

	lnmp "github.com/lnmplang/lnmp-sdk-go"
)

func main() {
	fmt.Println("=== LNMP Go SDK Example ===")
	fmt.Printf("SDK Version: %s\n", lnmp.Version())
	fmt.Printf("Protocol Version: %s\n\n", lnmp.ProtocolVersion())

	// 1. Parse LNMP text format
	fmt.Println("1. Parsing LNMP Text:")
	record, err := lnmp.Parse(`F12=14532;F7=1;F20="Alice"`)
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
		return
	}
	fmt.Printf("   Parsed %d fields\n", record.Len())
	for _, field := range record.Fields {
		fmt.Printf("   F%d (%s) = %v\n",
			field.FID,
			lnmp.FidNames[field.FID],
			field.Value.Data)
	}

	// 2. Build a Record using RecordBuilder
	fmt.Println("\n2. Building a Record:")
	newRecord := lnmp.NewRecordBuilder().
		WithInt(lnmp.FidUserId, 99001).
		WithBool(lnmp.FidIsActive, true).
		WithString(lnmp.FidName, "Bob").
		WithArray(23, []string{"admin", "dev"}).
		Build()
	fmt.Printf("   Built record with %d fields\n", newRecord.Len())

	// 3. Encode to LNMP text
	fmt.Println("\n3. Encoding to Text:")
	encoded := lnmp.Encode(newRecord)
	fmt.Printf("   Canonical:\n%s\n", encoded)
	inline := lnmp.EncodeInline(newRecord)
	fmt.Printf("   Inline: %s\n", inline)

	// 4. Wrap in envelope
	fmt.Println("\n4. Creating Envelope:")
	env := lnmp.Wrap(record,
		lnmp.WithSource("example-app"),
		lnmp.WithTraceID("trace-abc-123"),
		lnmp.WithLabels(map[string]string{"env": "dev"}),
	)
	fmt.Printf("   Source: %s\n", env.Source)
	fmt.Printf("   TraceID: %s\n", env.TraceID)

	// 5. HTTP Headers
	fmt.Println("\n5. HTTP Header Conversion:")
	headers := env.ToHeaders()
	for k, v := range headers {
		fmt.Printf("   %s: %s\n", k, v)
	}

	// 6. Network routing
	fmt.Println("\n6. Network Routing:")
	msg := &lnmp.Message{
		Envelope: env,
		Kind:     lnmp.KindCommand,
		Priority: 200,
		TTLMs:    5000,
	}
	importance := lnmp.Importance(msg)
	decision := lnmp.Decide(msg, 0.7)
	fmt.Printf("   Importance: %.3f\n", importance)
	fmt.Printf("   Decision: %s\n", decision)

	// 7. Context Scoring (SFE)
	fmt.Println("\n7. Context Scoring:")
	profile := lnmp.ScoreContext(env)
	fmt.Printf("   Freshness: %.3f\n", profile.FreshnessScore)
	fmt.Printf("   Composite: %.3f\n", profile.CompositeScore)
	fmt.Printf("   Risk: %s\n", profile.RiskLevel)

	// 8. Embedding operations
	fmt.Println("\n8. Embedding Operations:")
	vec1 := []float64{0.1, 0.2, 0.3, 0.4, 0.5}
	vec2 := []float64{0.1, 0.25, 0.3, 0.45, 0.5}
	similarity := lnmp.CosineSimilarity(vec1, vec2)
	fmt.Printf("   Cosine Similarity: %.4f\n", similarity)

	delta := lnmp.ComputeDelta(vec1, vec2)
	fmt.Printf("   Delta: %d changes, %.0f%% compression\n",
		delta.ChangeCount, delta.Compression*100)

	// 9. Quantization
	fmt.Println("\n9. Quantization:")
	qvec := lnmp.Quantize(vec1, lnmp.QuantInt8)
	fmt.Printf("   Quantized to %d bytes (Int8)\n", len(qvec.Data))
	restored := lnmp.Dequantize(qvec)
	fmt.Printf("   Restored %d dimensions\n", len(restored))

	// 10. Nested records
	fmt.Println("\n10. Nested Records:")
	nested, _ := lnmp.Parse("F70={F12=1;F20=inner}")
	if nested.Has(70) {
		val := nested.GetValue(70)
		if inner, ok := val.AsNested(); ok {
			fmt.Printf("   Nested record has %d fields\n", inner.Len())
		}
	}

	fmt.Println("\n=== Example Complete ===")
}
