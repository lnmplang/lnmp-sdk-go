// Quantization Demo
//
// Demonstrates vector quantization with FP16 and Int4 schemes,
// showing compression ratios and quality metrics.
package main

import (
	"fmt"
	"math"

	"github.com/lnmplang/lnmp-sdk-go/quant"
)

func main() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║            LNMP Quantization Demo                          ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Create a sample embedding vector (128-dim)
	dim := 128
	embedding := make([]float32, dim)
	for i := 0; i < dim; i++ {
		embedding[i] = float32(math.Sin(float64(i)*0.1) * 0.5)
	}

	fmt.Printf("📊 Original Embedding: %d dimensions\n", dim)
	fmt.Printf("   Size: %d bytes (float32)\n", dim*4)
	fmt.Printf("   Sample: [%.4f, %.4f, %.4f, ...]\n", embedding[0], embedding[1], embedding[2])
	fmt.Println()

	// FP16 Quantization
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("📦 FP16 Quantization (Half Precision)")
	fmt.Println("═══════════════════════════════════════")

	qvFP16, err := quant.QuantizeFP16(embedding)
	if err != nil {
		fmt.Printf("❌ FP16 quantization failed: %v\n", err)
		return
	}

	metricsFP16 := quant.ComputeQuantizationMetrics(embedding, qvFP16)
	fmt.Printf("   Compressed Size: %d bytes\n", len(qvFP16.Data))
	fmt.Printf("   Compression Ratio: %.2fx\n", metricsFP16.CompressionRatio)
	fmt.Printf("   Loss Ratio: %.4f (%.2f%%)\n", metricsFP16.LossRatio, metricsFP16.LossRatio*100)

	// Dequantize and verify
	decoder := quant.NewQuantDecoder()
	dequantFP16, _ := decoder.Decode(qvFP16)
	mseFP16 := computeMSE(embedding, dequantFP16)
	fmt.Printf("   MSE: %.8f\n", mseFP16)
	fmt.Println()

	// Int4 Quantization
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("📦 Int4 Quantization (4-bit Integer)")
	fmt.Println("═══════════════════════════════════════")

	qvInt4, err := quant.QuantizeInt4(embedding)
	if err != nil {
		fmt.Printf("❌ Int4 quantization failed: %v\n", err)
		return
	}

	metricsInt4 := quant.ComputeQuantizationMetrics(embedding, qvInt4)
	fmt.Printf("   Compressed Size: %d bytes\n", len(qvInt4.Data))
	fmt.Printf("   Compression Ratio: %.2fx\n", metricsInt4.CompressionRatio)
	fmt.Printf("   Loss Ratio: %.4f (%.2f%%)\n", metricsInt4.LossRatio, metricsInt4.LossRatio*100)

	dequantInt4, _ := decoder.Decode(qvInt4)
	mseInt4 := computeMSE(embedding, dequantInt4)
	fmt.Printf("   MSE: %.8f\n", mseInt4)
	fmt.Println()

	// Comparison
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("📈 Comparison Summary")
	fmt.Println("═══════════════════════════════════════")
	fmt.Printf("   %-10s | %-8s | %-12s | %-10s\n", "Scheme", "Size", "Compression", "MSE")
	fmt.Println("   " + "-----------+----------+--------------+-----------")
	fmt.Printf("   %-10s | %4d B   | %6.2fx       | %.2e\n", "Original", dim*4, 1.0, 0.0)
	fmt.Printf("   %-10s | %4d B   | %6.2fx       | %.2e\n", "FP16", len(qvFP16.Data), metricsFP16.CompressionRatio, mseFP16)
	fmt.Printf("   %-10s | %4d B   | %6.2fx       | %.2e\n", "Int4", len(qvInt4.Data), metricsInt4.CompressionRatio, mseInt4)
	fmt.Println()

	// Use case recommendation
	fmt.Println("💡 Recommendations:")
	fmt.Println("   • FP16: Best for high-precision similarity search")
	fmt.Println("   • Int4: Best for bandwidth-constrained scenarios")
}

func computeMSE(original, dequant []float32) float32 {
	if len(original) != len(dequant) {
		return -1
	}
	var sum float64
	for i := range original {
		diff := float64(original[i] - dequant[i])
		sum += diff * diff
	}
	return float32(sum / float64(len(original)))
}
