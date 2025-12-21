package codec

import (
	"testing"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

func TestContainerBuilder(t *testing.T) {
	t.Run("NewContainerBuilder", func(t *testing.T) {
		builder := NewContainerBuilder(core.ModeText)
		if builder == nil {
			t.Fatal("NewContainerBuilder returned nil")
		}
		if builder.Header.Mode != core.ModeText {
			t.Errorf("expected mode Text, got %v", builder.Header.Mode)
		}
	})

	t.Run("WithFlags", func(t *testing.T) {
		builder := NewContainerBuilder(core.ModeBinary).
			WithFlags(core.FlagChecksumRequired)

		if builder.Header.Flags != core.FlagChecksumRequired {
			t.Errorf("expected checksum flag, got %v", builder.Header.Flags)
		}
	})

	t.Run("WithMetadata", func(t *testing.T) {
		meta := []byte{0x01, 0x02, 0x03}
		builder := NewContainerBuilder(core.ModeBinary).
			WithMetadata(meta)

		if builder.Header.MetadataLen != 3 {
			t.Errorf("expected metadata len 3, got %d", builder.Header.MetadataLen)
		}
	})

	t.Run("WrapPayload", func(t *testing.T) {
		builder := NewContainerBuilder(core.ModeText)
		payload := []byte("F7=1\nF12=100\n")

		result, err := builder.WrapPayload(payload)
		if err != nil {
			t.Fatalf("WrapPayload failed: %v", err)
		}

		// Header is 12 bytes
		if len(result) != 12+len(payload) {
			t.Errorf("expected %d bytes, got %d", 12+len(payload), len(result))
		}

		// Check magic
		if string(result[0:4]) != "LNMP" {
			t.Error("missing LNMP magic")
		}
	})

	t.Run("WithStreamMetadata", func(t *testing.T) {
		builder := NewContainerBuilder(core.ModeStream).
			WithStreamMetadata(&StreamMetadata{
				ChunkSize:    1024,
				ChecksumType: 1,
				Flags:        0,
			})

		if builder.Header.Mode != core.ModeStream {
			t.Error("expected stream mode")
		}
		if builder.StreamMeta == nil {
			t.Error("stream metadata not set")
		}
	})

	t.Run("WithDeltaMetadata", func(t *testing.T) {
		builder := NewContainerBuilder(core.ModeDelta).
			WithDeltaMetadata(&DeltaMetadata{
				BaseSnapshot: 12345,
				Algorithm:    0,
				Compression:  0,
			})

		if builder.Header.Mode != core.ModeDelta {
			t.Error("expected delta mode")
		}
		if builder.DeltaMeta == nil {
			t.Error("delta metadata not set")
		}
	})
}

func TestParseContainerFrame(t *testing.T) {
	t.Run("ValidTextContainer", func(t *testing.T) {
		builder := NewContainerBuilder(core.ModeText)
		payload := []byte("F7=1\n")
		data, err := builder.WrapPayload(payload)
		if err != nil {
			t.Fatalf("WrapPayload failed: %v", err)
		}

		frame, err := ParseContainerFrame(data)
		if err != nil {
			t.Fatalf("ParseContainerFrame failed: %v", err)
		}

		if frame.Header.Mode != core.ModeText {
			t.Errorf("expected text mode, got %v", frame.Header.Mode)
		}
		if string(frame.Payload) != "F7=1\n" {
			t.Errorf("payload mismatch: %q", frame.Payload)
		}
	})

	t.Run("TruncatedHeader", func(t *testing.T) {
		_, err := ParseContainerFrame([]byte("LNM"))
		if err == nil {
			t.Error("expected error for truncated header")
		}
	})

	t.Run("InvalidMagic", func(t *testing.T) {
		data := []byte("XYZQ\x01\x01\x00\x00\x00\x00\x00\x00")
		_, err := ParseContainerFrame(data)
		if err == nil {
			t.Error("expected error for invalid magic")
		}
	})
}

func TestStreamMetadata(t *testing.T) {
	t.Run("ParseStreamMetadata", func(t *testing.T) {
		// ChunkSize=1024 (0x00000400), ChecksumType=1, Flags=0
		data := []byte{0x00, 0x00, 0x04, 0x00, 0x01, 0x00}

		meta, err := ParseStreamMetadata(data)
		if err != nil {
			t.Fatalf("ParseStreamMetadata failed: %v", err)
		}

		if meta.ChunkSize != 1024 {
			t.Errorf("expected chunk size 1024, got %d", meta.ChunkSize)
		}
		if meta.ChecksumType != 1 {
			t.Errorf("expected checksum type 1, got %d", meta.ChecksumType)
		}
	})

	t.Run("ParseStreamMetadata_Truncated", func(t *testing.T) {
		_, err := ParseStreamMetadata([]byte{0x00, 0x00})
		if err == nil {
			t.Error("expected error for truncated metadata")
		}
	})
}

func TestDeltaMetadata(t *testing.T) {
	t.Run("ParseDeltaMetadata", func(t *testing.T) {
		// BaseSnapshot=12345, Algorithm=0, Compression=1
		data := []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x30, 0x39, 0x00, 0x01}

		meta, err := ParseDeltaMetadata(data)
		if err != nil {
			t.Fatalf("ParseDeltaMetadata failed: %v", err)
		}

		if meta.BaseSnapshot != 12345 {
			t.Errorf("expected base snapshot 12345, got %d", meta.BaseSnapshot)
		}
		if meta.Algorithm != 0 {
			t.Errorf("expected algorithm 0, got %d", meta.Algorithm)
		}
		if meta.Compression != 1 {
			t.Errorf("expected compression 1, got %d", meta.Compression)
		}
	})

	t.Run("ParseDeltaMetadata_Truncated", func(t *testing.T) {
		_, err := ParseDeltaMetadata([]byte{0x00, 0x00, 0x00})
		if err == nil {
			t.Error("expected error for truncated metadata")
		}
	})
}

func TestContainerBody(t *testing.T) {
	tests := []struct {
		mode     core.FileMode
		expected ContainerBody
	}{
		{core.ModeText, BodyText},
		{core.ModeBinary, BodyBinary},
		{core.ModeStream, BodyStream},
		{core.ModeDelta, BodyDelta},
		{core.ModeEmbedding, BodyEmbedding},
		{core.ModeSpatial, BodySpatial},
	}

	for _, tt := range tests {
		frame := &ContainerFrame{
			Header: &core.ContainerHeader{Mode: tt.mode},
		}
		if frame.Body() != tt.expected {
			t.Errorf("mode %v: expected body %v, got %v", tt.mode, tt.expected, frame.Body())
		}
	}
}
