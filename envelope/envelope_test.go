// Package envelope - Tests for envelope functionality
package envelope

import (
	"testing"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

func TestEnvelope(t *testing.T) {
	t.Run("NewEnvelope", func(t *testing.T) {
		record := core.NewRecord()
		env := Wrap(record, WithSource("test-service"))

		if env.Source != "test-service" {
			t.Errorf("expected source 'test-service', got '%s'", env.Source)
		}
		if env.CreatedAt == 0 {
			t.Error("CreatedAt should be set")
		}
	})

	t.Run("ToHeaders", func(t *testing.T) {
		record := core.NewRecord()
		env := Wrap(record,
			WithSource("my-service"),
			WithTraceID("trace-123"))

		headers := env.ToHeaders()
		if headers["X-LNMP-Source"] != "my-service" {
			t.Errorf("expected X-LNMP-Source 'my-service', got '%s'", headers["X-LNMP-Source"])
		}
		if headers["X-LNMP-Trace-ID"] != "trace-123" {
			t.Errorf("expected X-LNMP-Trace-ID 'trace-123', got '%s'", headers["X-LNMP-Trace-ID"])
		}
	})

	t.Run("WithOptions", func(t *testing.T) {
		record := core.NewRecord()
		env := Wrap(record,
			WithSource("api-gateway"),
			WithTraceID("trace-abc"),
			WithSpanID("span-xyz"),
			WithVersion("0.5"))

		if env.Source != "api-gateway" {
			t.Errorf("expected source 'api-gateway', got '%s'", env.Source)
		}
		if env.TraceID != "trace-abc" {
			t.Errorf("expected traceID 'trace-abc', got '%s'", env.TraceID)
		}
		if env.SpanID != "span-xyz" {
			t.Errorf("expected spanID 'span-xyz', got '%s'", env.SpanID)
		}
		if env.Version != "0.5" {
			t.Errorf("expected version '0.5', got '%s'", env.Version)
		}
	})

	t.Run("WithLabels", func(t *testing.T) {
		record := core.NewRecord()
		labels := map[string]string{
			"env":    "production",
			"region": "us-west-2",
		}
		env := Wrap(record, WithLabels(labels))

		if env.Labels["env"] != "production" {
			t.Error("label 'env' not set correctly")
		}
		if env.Labels["region"] != "us-west-2" {
			t.Error("label 'region' not set correctly")
		}
	})
}

func TestEnvelopeBinaryCodec(t *testing.T) {
	t.Run("EncodeDecode", func(t *testing.T) {
		record := core.NewRecord()
		original := Wrap(record,
			WithSource("binary-test"),
			WithTraceID("trace-bin"))

		codec := &EnvelopeBinaryCodec{}
		encoded := codec.Encode(original)

		if len(encoded) == 0 {
			t.Error("encoded data should not be empty")
		}

		decoded, err := codec.Decode(encoded)
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}

		if decoded.Source != original.Source {
			t.Errorf("source mismatch: %s vs %s", decoded.Source, original.Source)
		}
		if decoded.TraceID != original.TraceID {
			t.Errorf("traceID mismatch: %s vs %s", decoded.TraceID, original.TraceID)
		}
	})

	t.Run("EmptyEnvelope", func(t *testing.T) {
		record := core.NewRecord()
		original := Wrap(record)

		codec := &EnvelopeBinaryCodec{}
		encoded := codec.Encode(original)

		decoded, err := codec.Decode(encoded)
		if err != nil {
			t.Fatalf("Decode failed: %v", err)
		}

		if decoded.Source != "" {
			t.Error("expected empty source")
		}
	})
}

func TestEnvelopeError(t *testing.T) {
	t.Run("InvalidTlvType", func(t *testing.T) {
		err := NewInvalidTlvTypeError(0xFF)
		if err.Type != ErrInvalidTlvType {
			t.Errorf("expected ErrInvalidTlvType")
		}
		if err.Error() == "" {
			t.Error("error message should not be empty")
		}
	})

	t.Run("UnexpectedEof", func(t *testing.T) {
		err := NewUnexpectedEofError(42)
		if err.Type != ErrUnexpectedEof {
			t.Errorf("expected ErrUnexpectedEof")
		}
		if err.Offset != 42 {
			t.Errorf("expected offset 42, got %d", err.Offset)
		}
	})

	t.Run("MalformedHeader", func(t *testing.T) {
		err := NewMalformedHeaderError("missing source")
		if err.Type != ErrMalformedHeader {
			t.Errorf("expected ErrMalformedHeader")
		}
	})

	t.Run("StringTooLong", func(t *testing.T) {
		err := NewStringTooLongError("source", 256)
		if err.Type != ErrStringTooLong {
			t.Errorf("expected ErrStringTooLong")
		}
	})

	t.Run("DuplicateTlv", func(t *testing.T) {
		err := NewDuplicateTlvError(0x01)
		if err.Type != ErrDuplicateTlvEntry {
			t.Errorf("expected ErrDuplicateTlvEntry")
		}
	})

	t.Run("NonCanonicalOrder", func(t *testing.T) {
		err := NewNonCanonicalOrderError(0x01, 0x02)
		if err.Type != ErrNonCanonicalOrder {
			t.Errorf("expected ErrNonCanonicalOrder")
		}
	})
}

func TestWrap(t *testing.T) {
	t.Run("WrapSetsDefaults", func(t *testing.T) {
		record := core.NewRecord()
		env := Wrap(record)

		if env.Record == nil {
			t.Error("Record should not be nil")
		}
		if env.Version != "0.5" {
			t.Errorf("expected version 0.5, got %s", env.Version)
		}
		if env.Labels == nil {
			t.Error("Labels should be initialized")
		}
	})
}
