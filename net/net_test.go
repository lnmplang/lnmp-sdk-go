package net

import (
	"testing"

	"github.com/lnmplang/lnmp-sdk-go/envelope"
)

func TestMessageBuilder(t *testing.T) {
	t.Run("NewMessageBuilder", func(t *testing.T) {
		builder := NewMessageBuilder()
		if builder == nil {
			t.Fatal("NewMessageBuilder returned nil")
		}
	})

	t.Run("BuildMessage", func(t *testing.T) {
		msg := NewMessageBuilder().
			WithKind(KindCommand).
			WithPriority(100).
			WithTTL(5000).
			Build()

		if msg.Kind != KindCommand {
			t.Errorf("expected KindCommand, got %v", msg.Kind)
		}
		if msg.Priority != 100 {
			t.Errorf("expected priority 100, got %d", msg.Priority)
		}
		if msg.TTLMs != 5000 {
			t.Errorf("expected TTL 5000, got %d", msg.TTLMs)
		}
	})

	t.Run("WithEnvelope", func(t *testing.T) {
		env := &envelope.Envelope{Source: "test"}
		msg := NewMessageBuilder().
			WithEnvelope(env).
			Build()

		if msg.Envelope == nil {
			t.Error("envelope should be set")
		}
		if msg.Envelope.Source != "test" {
			t.Errorf("expected source 'test', got '%s'", msg.Envelope.Source)
		}
	})
}

func TestGetKindInfo(t *testing.T) {
	tests := []struct {
		kind     MessageKind
		name     string
		priority int
	}{
		{KindEvent, "Event", 0},
		{KindCommand, "Command", 1},
		{KindQuery, "Query", 0},
		{KindResponse, "Response", 0},
		{KindAlert, "Alert", 2},
	}

	for _, tt := range tests {
		info := GetKindInfo(tt.kind)
		if info.Name != tt.name {
			t.Errorf("kind %v: expected name '%s', got '%s'", tt.kind, tt.name, info.Name)
		}
		if info.Priority != tt.priority {
			t.Errorf("kind %v: expected priority %d, got %d", tt.kind, tt.priority, info.Priority)
		}
	}
}

func TestMessageFilter(t *testing.T) {
	messages := []*Message{
		{Kind: KindEvent, Priority: 10},
		{Kind: KindCommand, Priority: 50},
		{Kind: KindAlert, Priority: 100},
		{Kind: KindQuery, Priority: 5},
	}

	t.Run("FilterByKind", func(t *testing.T) {
		filter := NewMessageFilter().
			WithKinds(KindEvent, KindQuery)

		result := filter.Filter(messages)
		if len(result) != 2 {
			t.Errorf("expected 2 results, got %d", len(result))
		}
	})

	t.Run("FilterByPriority", func(t *testing.T) {
		filter := NewMessageFilter().
			WithMinPriority(50)

		result := filter.Filter(messages)
		if len(result) != 2 {
			t.Errorf("expected 2 results, got %d", len(result))
		}
	})

	t.Run("CombinedFilter", func(t *testing.T) {
		filter := NewMessageFilter().
			WithKinds(KindAlert, KindCommand).
			WithMinPriority(50)

		result := filter.Filter(messages)
		if len(result) != 2 {
			t.Errorf("expected 2 results, got %d", len(result))
		}
	})
}

func TestComputeMessageStats(t *testing.T) {
	messages := []*Message{
		{Kind: KindEvent, Priority: 10},
		{Kind: KindEvent, Priority: 20},
		{Kind: KindCommand, Priority: 50},
		{Kind: KindAlert, Priority: 100},
	}

	stats := ComputeMessageStats(messages)

	if stats.Total != 4 {
		t.Errorf("expected total 4, got %d", stats.Total)
	}
	if stats.ByKind[KindEvent] != 2 {
		t.Errorf("expected 2 events, got %d", stats.ByKind[KindEvent])
	}
	if stats.ByKind[KindCommand] != 1 {
		t.Errorf("expected 1 command, got %d", stats.ByKind[KindCommand])
	}

	expectedAvg := float64(10+20+50+100) / 4.0
	if stats.AvgPriority != expectedAvg {
		t.Errorf("expected avg priority %f, got %f", expectedAvg, stats.AvgPriority)
	}
}

func TestNetErrors(t *testing.T) {
	t.Run("NewInvalidMessageError", func(t *testing.T) {
		err := NewInvalidMessageError("bad format")
		if err.Type != ErrInvalidMessage {
			t.Errorf("expected ErrInvalidMessage, got %v", err.Type)
		}
	})

	t.Run("NewTimeoutError", func(t *testing.T) {
		err := NewTimeoutError(5000)
		if err.Type != ErrTimeout {
			t.Errorf("expected ErrTimeout, got %v", err.Type)
		}
	})

	t.Run("NewRateLimitError", func(t *testing.T) {
		err := NewRateLimitError(100)
		if err.Type != ErrRateLimited {
			t.Errorf("expected ErrRateLimited, got %v", err.Type)
		}
	})

	t.Run("NewPayloadTooLargeError", func(t *testing.T) {
		err := NewPayloadTooLargeError(50000, 10000)
		if err.Type != ErrPayloadTooLarge {
			t.Errorf("expected ErrPayloadTooLarge, got %v", err.Type)
		}
	})
}

func TestRoutingDecisions(t *testing.T) {
	t.Run("ImportanceCalculation", func(t *testing.T) {
		msg := &Message{
			Kind:     KindCommand,
			Priority: 200,
			Envelope: &envelope.Envelope{},
		}

		importance := Importance(msg)
		if importance <= 0 {
			t.Error("importance should be positive for valid message")
		}
	})

	t.Run("ImportanceNilEnvelope", func(t *testing.T) {
		msg := &Message{Kind: KindEvent}
		importance := Importance(msg)
		if importance != 0 {
			t.Error("nil envelope should return 0 importance")
		}
	})
}
