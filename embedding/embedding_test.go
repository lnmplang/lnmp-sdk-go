package embedding

import (
	"testing"
)

func TestEncoderDecoderRoundTrip(t *testing.T) {
	original := NewVector([]float64{0.1, 0.2, 0.3, 0.4, 0.5})

	precisions := []int{16, 32, 64}

	for _, precision := range precisions {
		t.Run(string(rune('0'+precision/10))+string(rune('0'+precision%10)), func(t *testing.T) {
			enc := &Encoder{Precision: precision}
			dec := &Decoder{Precision: precision}

			data, err := enc.Encode(original)
			if err != nil {
				t.Fatalf("Encode failed: %v", err)
			}

			restored, err := dec.Decode(data)
			if err != nil {
				t.Fatalf("Decode failed: %v", err)
			}

			if restored.Dimension != original.Dimension {
				t.Errorf("Dimension = %d, want %d", restored.Dimension, original.Dimension)
			}

			// Check values
			for i := 0; i < len(original.Data); i++ {
				diff := original.Data[i] - restored.Data[i]
				if diff < 0 {
					diff = -diff
				}
				maxDiff := 0.01
				if precision == 16 {
					maxDiff = 0.001
				}
				if diff > maxDiff {
					t.Errorf("Value %d: diff=%f exceeds tolerance", i, diff)
				}
			}
		})
	}
}

func TestDeltaEncoder(t *testing.T) {
	base := []float64{0.1, 0.2, 0.3, 0.4, 0.5}
	current := []float64{0.1, 0.25, 0.3, 0.45, 0.5}

	enc := NewDeltaEncoder(nil)
	delta := enc.Encode(base, current)

	if delta == nil {
		t.Fatal("Delta is nil")
	}

	t.Logf("Delta: %d changes out of %d values (%.1f%% compression)",
		delta.ChangeCount, len(base), delta.Compression*100)

	// Apply delta
	restored := enc.Decode(base, delta)

	for i, want := range current {
		diff := restored[i] - want
		if diff < 0 {
			diff = -diff
		}
		if diff > 0.0001 {
			t.Errorf("Value %d: restored=%f, want=%f", i, restored[i], want)
		}
	}
}

func TestVectorDelta(t *testing.T) {
	base := NewVector([]float64{1.0, 2.0, 3.0})
	updated := NewVector([]float64{1.0, 2.5, 3.0})

	delta := VectorDelta(base, updated)
	if delta == nil {
		t.Fatal("Delta is nil")
	}

	if delta.ChangeCount != 1 {
		t.Errorf("ChangeCount = %d, want 1", delta.ChangeCount)
	}

	restored := ApplyVectorDelta(base, delta)
	if restored == nil {
		t.Fatal("Restored is nil")
	}

	for i := 0; i < len(updated.Data); i++ {
		if restored.Data[i] != updated.Data[i] {
			t.Errorf("Value %d: restored=%f, want=%f", i, restored.Data[i], updated.Data[i])
		}
	}
}

func TestVectorView(t *testing.T) {
	vec := NewVector([]float64{1.0, 2.0, 3.0, 4.0, 5.0})
	view := NewVectorView(vec)

	if view.Dimension() != 5 {
		t.Errorf("Dimension = %d, want 5", view.Dimension())
	}

	// Test slice
	sliced := view.SlicedView(1, 4)
	if sliced.Len() != 3 {
		t.Errorf("Sliced len = %d, want 3", sliced.Len())
	}

	// Test values
	if sliced.Get(0) != 2.0 {
		t.Errorf("Sliced[0] = %f, want 2.0", sliced.Get(0))
	}

	// Test sum
	sum := sliced.Sum()
	if sum != 9.0 {
		t.Errorf("Sum = %f, want 9.0", sum)
	}

	// Test mean
	mean := sliced.Mean()
	if mean != 3.0 {
		t.Errorf("Mean = %f, want 3.0", mean)
	}
}

func TestCosineSimilarity(t *testing.T) {
	a := []float64{1.0, 0.0, 0.0}
	b := []float64{1.0, 0.0, 0.0}
	c := []float64{0.0, 1.0, 0.0}
	d := []float64{-1.0, 0.0, 0.0}

	// Same vectors
	sim := CosineSimilarity(a, b)
	if sim < 0.999 {
		t.Errorf("Same vectors: sim=%f, want ~1.0", sim)
	}

	// Orthogonal
	sim = CosineSimilarity(a, c)
	if sim > 0.001 || sim < -0.001 {
		t.Errorf("Orthogonal: sim=%f, want ~0.0", sim)
	}

	// Opposite
	sim = CosineSimilarity(a, d)
	if sim > -0.999 {
		t.Errorf("Opposite: sim=%f, want ~-1.0", sim)
	}
}
