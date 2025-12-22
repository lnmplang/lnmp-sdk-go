// Package envelope - Tests for binary codec
package envelope

import (
	"bytes"
	"testing"
)

func TestTlvEncoder(t *testing.T) {
	t.Run("EncodeEnvelope", func(t *testing.T) {
		env := &Envelope{
			Source:  "test-service",
			TraceID: "trace-123",
		}

		encoder := NewTlvEncoder()
		data, err := encoder.EncodeEnvelope(env)
		if err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		if len(data) == 0 {
			t.Error("encoded data should not be empty")
		}

		// Verify canonical order: Source (0x11) before TraceID (0x12)
		if data[0] != TlvSource {
			t.Errorf("expected Source first (0x11), got 0x%02x", data[0])
		}
	})

	t.Run("EncodeEmptyEnvelope", func(t *testing.T) {
		env := &Envelope{}

		encoder := NewTlvEncoder()
		data, err := encoder.EncodeEnvelope(env)
		if err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		if len(data) != 0 {
			t.Error("empty envelope should produce empty data")
		}
	})

	t.Run("EncodeNil", func(t *testing.T) {
		encoder := NewTlvEncoder()
		data, err := encoder.EncodeEnvelope(nil)
		if err != nil {
			t.Fatalf("Encode failed: %v", err)
		}

		if len(data) != 0 {
			t.Error("nil envelope should produce empty data")
		}
	})
}

func TestTlvDecoder(t *testing.T) {
	t.Run("DecodeEnvelope", func(t *testing.T) {
		// Encode first
		env := &Envelope{
			Source:  "roundtrip-test",
			TraceID: "abc-xyz",
		}

		encoder := NewTlvEncoder()
		data, _ := encoder.EncodeEnvelope(env)

		// Decode
		decoder := NewTlvDecoder()
		decoded, err := decoder.DecodeToEnvelope(data)
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}

		if decoded.Source != env.Source {
			t.Errorf("source mismatch: %s vs %s", decoded.Source, env.Source)
		}
		if decoded.TraceID != env.TraceID {
			t.Errorf("traceID mismatch: %s vs %s", decoded.TraceID, env.TraceID)
		}
	})

	t.Run("DecodeToMetadata", func(t *testing.T) {
		meta := NewExtendedMetadata()
		meta.Set(MetaSource, "meta-test")
		meta.Set(MetaTraceID, "trace-456")

		encoder := NewTlvEncoder()
		data, _ := encoder.EncodeMetadata(meta)

		decoder := NewTlvDecoder()
		decoded, err := decoder.DecodeToMetadata(data)
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}

		if source, ok := decoded.Get(MetaSource); !ok || source != "meta-test" {
			t.Error("source not decoded correctly")
		}
	})

	t.Run("DecodeUnknownTypeSkipped", func(t *testing.T) {
		// Build data with unknown type AFTER source (canonical order: 0x11 < 0xFF)
		buf := []byte{
			TlvSource, 0x00, 0x04, 't', 'e', 's', 't', // Source first (0x11)
			0xFF, 0x00, 0x02, 'A', 'B', // Unknown type after (0xFF)
		}

		decoder := NewTlvDecoder()
		decoded, err := decoder.DecodeToMetadata(buf)
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}

		if source, ok := decoded.Get(MetaSource); !ok || source != "test" {
			t.Error("source should be decoded, unknown should be skipped")
		}
	})
}

func TestTlvStreamEncoder(t *testing.T) {
	t.Run("WriteString", func(t *testing.T) {
		buf := new(bytes.Buffer)
		encoder := NewTlvStreamEncoder(buf)

		err := encoder.WriteString(TlvSource, "hello")
		if err != nil {
			t.Fatalf("WriteString failed: %v", err)
		}

		data := buf.Bytes()
		if data[0] != TlvSource {
			t.Error("type mismatch")
		}
		// Length is big-endian
		length := int(data[1])<<8 | int(data[2])
		if length != 5 {
			t.Errorf("expected length 5, got %d", length)
		}
	})

	t.Run("WriteU64", func(t *testing.T) {
		buf := new(bytes.Buffer)
		encoder := NewTlvStreamEncoder(buf)

		err := encoder.WriteU64(TlvTimestamp, 1234567890)
		if err != nil {
			t.Fatalf("WriteU64 failed: %v", err)
		}

		data := buf.Bytes()
		if data[0] != TlvTimestamp {
			t.Error("type mismatch")
		}
		// Length should be 8
		length := int(data[1])<<8 | int(data[2])
		if length != 8 {
			t.Errorf("expected length 8, got %d", length)
		}
	})
}

func TestTlvStreamDecoder(t *testing.T) {
	t.Run("ReadNext", func(t *testing.T) {
		// Build TLV data
		buf := new(bytes.Buffer)
		buf.WriteByte(TlvSource)
		buf.Write([]byte{0x00, 0x04}) // Length 4
		buf.WriteString("test")

		decoder := NewTlvStreamDecoder(buf)
		entry, err := decoder.ReadNext()
		if err != nil {
			t.Fatalf("ReadNext failed: %v", err)
		}

		if entry.Type != TlvSource {
			t.Error("type mismatch")
		}
		if entry.Length != 4 {
			t.Errorf("expected length 4, got %d", entry.Length)
		}
		if string(entry.Value) != "test" {
			t.Error("value mismatch")
		}
	})
}

func TestTlvTypes(t *testing.T) {
	t.Run("TypeConstants", func(t *testing.T) {
		if TlvTimestamp != 0x10 {
			t.Error("TlvTimestamp should be 0x10")
		}
		if TlvSource != 0x11 {
			t.Error("TlvSource should be 0x11")
		}
		if TlvTraceID != 0x12 {
			t.Error("TlvTraceID should be 0x12")
		}
		if TlvSequence != 0x13 {
			t.Error("TlvSequence should be 0x13")
		}
	})
}
