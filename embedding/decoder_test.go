// Package embedding - Tests for decoder
package embedding

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestBinaryDecoder(t *testing.T) {
	t.Run("DecodeF32", func(t *testing.T) {
		// Build test data: dim=2, type=F32, similarity=0
		data := make([]byte, 4+8) // header + 2 float32
		binary.LittleEndian.PutUint16(data[0:2], 2)
		data[2] = byte(TypeF32)
		data[3] = 0

		// Write floats
		binary.LittleEndian.PutUint32(data[4:8], 0x3F800000)  // 1.0
		binary.LittleEndian.PutUint32(data[8:12], 0x40000000) // 2.0

		decoder := NewBinaryDecoder()
		vec, err := decoder.Decode(data)
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}

		if vec.Dim != 2 {
			t.Errorf("expected dim 2, got %d", vec.Dim)
		}
		if vec.Type != TypeF32 {
			t.Errorf("expected TypeF32, got %v", vec.Type)
		}
	})

	t.Run("DecodeToFloat64", func(t *testing.T) {
		data := make([]byte, 4+8)
		binary.LittleEndian.PutUint16(data[0:2], 2)
		data[2] = byte(TypeF32)
		data[3] = 0
		binary.LittleEndian.PutUint32(data[4:8], 0x3F800000)
		binary.LittleEndian.PutUint32(data[8:12], 0x40000000)

		decoder := NewBinaryDecoder()
		floats, err := decoder.DecodeToFloat64(data)
		if err != nil {
			t.Fatalf("DecodeToFloat64 failed: %v", err)
		}

		if len(floats) != 2 {
			t.Errorf("expected 2 floats, got %d", len(floats))
		}
	})

	t.Run("InvalidDataTooShort", func(t *testing.T) {
		decoder := NewBinaryDecoder()
		_, err := decoder.Decode([]byte{0x00, 0x01})
		if err == nil {
			t.Error("expected error for short data")
		}
	})

	t.Run("InvalidDtype", func(t *testing.T) {
		data := make([]byte, 4)
		binary.LittleEndian.PutUint16(data[0:2], 2)
		data[2] = 0xFF // Invalid dtype
		data[3] = 0

		decoder := NewBinaryDecoder()
		_, err := decoder.Decode(data)
		if err == nil {
			t.Error("expected error for invalid dtype")
		}
	})
}

func TestEmbeddingType(t *testing.T) {
	t.Run("String", func(t *testing.T) {
		if TypeF32.String() != "F32" {
			t.Error("TypeF32 string mismatch")
		}
		if TypeF16.String() != "F16" {
			t.Error("TypeF16 string mismatch")
		}
		if TypeI8.String() != "I8" {
			t.Error("TypeI8 string mismatch")
		}
	})

	t.Run("BytesPerElement", func(t *testing.T) {
		if TypeF32.BytesPerElement() != 4 {
			t.Error("F32 should be 4 bytes")
		}
		if TypeF16.BytesPerElement() != 2 {
			t.Error("F16 should be 2 bytes")
		}
		if TypeI8.BytesPerElement() != 1 {
			t.Error("I8 should be 1 byte")
		}
	})
}

func TestStreamBinaryDecoder(t *testing.T) {
	t.Run("ReadNext", func(t *testing.T) {
		// Build two vectors
		buf := new(bytes.Buffer)

		// Vector 1: dim=2, type=I8
		binary.Write(buf, binary.LittleEndian, uint16(2))
		buf.WriteByte(byte(TypeI8))
		buf.WriteByte(0)
		buf.Write([]byte{127, 64})

		// Vector 2: dim=3, type=U8
		binary.Write(buf, binary.LittleEndian, uint16(3))
		buf.WriteByte(byte(TypeU8))
		buf.WriteByte(0)
		buf.Write([]byte{255, 128, 0})

		decoder := NewStreamBinaryDecoder(buf)

		vec1, err := decoder.ReadNext()
		if err != nil {
			t.Fatalf("ReadNext 1 failed: %v", err)
		}
		if vec1.Dim != 2 || vec1.Type != TypeI8 {
			t.Error("vec1 mismatch")
		}

		vec2, err := decoder.ReadNext()
		if err != nil {
			t.Fatalf("ReadNext 2 failed: %v", err)
		}
		if vec2.Dim != 3 || vec2.Type != TypeU8 {
			t.Error("vec2 mismatch")
		}
	})
}

func TestDecodedVector(t *testing.T) {
	t.Run("Structure", func(t *testing.T) {
		vec := &DecodedVector{
			Dim:        128,
			Type:       TypeF16,
			Similarity: 1,
			Data:       make([]byte, 256),
		}

		if vec.Dim != 128 {
			t.Error("Dim mismatch")
		}
		if vec.Type != TypeF16 {
			t.Error("Type mismatch")
		}
	})
}
