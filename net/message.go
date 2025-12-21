// Package net - Message utilities (matches message.rs)
package net

import (
	"github.com/lnmplang/lnmp-sdk-go/envelope"
)

// MessageBuilder builds network messages
type MessageBuilder struct {
	msg *Message
}

// NewMessageBuilder creates message builder
func NewMessageBuilder() *MessageBuilder {
	return &MessageBuilder{
		msg: &Message{
			Kind:     KindEvent,
			Priority: 0,
			TTLMs:    0,
		},
	}
}

// WithKind sets message kind
func (b *MessageBuilder) WithKind(k MessageKind) *MessageBuilder {
	b.msg.Kind = k
	return b
}

// WithPriority sets priority
func (b *MessageBuilder) WithPriority(p uint8) *MessageBuilder {
	b.msg.Priority = p
	return b
}

// WithTTL sets TTL in milliseconds
func (b *MessageBuilder) WithTTL(ttl int64) *MessageBuilder {
	b.msg.TTLMs = ttl
	return b
}

// WithEnvelope attaches envelope
func (b *MessageBuilder) WithEnvelope(e *envelope.Envelope) *MessageBuilder {
	b.msg.Envelope = e
	return b
}

// Build returns the message
func (b *MessageBuilder) Build() *Message {
	return b.msg
}

// MessageKindInfo provides metadata about message kinds
type MessageKindInfo struct {
	Name        string
	Description string
	Priority    int
}

// GetKindInfo returns info about a message kind
func GetKindInfo(k MessageKind) *MessageKindInfo {
	switch k {
	case KindEvent:
		return &MessageKindInfo{
			Name:        "Event",
			Description: "Standard state change notification",
			Priority:    0,
		}
	case KindCommand:
		return &MessageKindInfo{
			Name:        "Command",
			Description: "Action request requiring execution",
			Priority:    1,
		}
	case KindQuery:
		return &MessageKindInfo{
			Name:        "Query",
			Description: "Information request",
			Priority:    0,
		}
	case KindResponse:
		return &MessageKindInfo{
			Name:        "Response",
			Description: "Response to query or command",
			Priority:    0,
		}
	case KindAlert:
		return &MessageKindInfo{
			Name:        "Alert",
			Description: "High-priority notification",
			Priority:    2,
		}
	default:
		return &MessageKindInfo{
			Name:        "Unknown",
			Description: "Unknown message kind",
			Priority:    0,
		}
	}
}

// MessageFilter filters messages
type MessageFilter struct {
	Kinds       []MessageKind
	MinPriority uint8
}

// NewMessageFilter creates filter
func NewMessageFilter() *MessageFilter {
	return &MessageFilter{}
}

// WithKinds sets allowed kinds
func (f *MessageFilter) WithKinds(kinds ...MessageKind) *MessageFilter {
	f.Kinds = kinds
	return f
}

// WithMinPriority sets minimum priority
func (f *MessageFilter) WithMinPriority(p uint8) *MessageFilter {
	f.MinPriority = p
	return f
}

// Filter returns matching messages
func (f *MessageFilter) Filter(messages []*Message) []*Message {
	var result []*Message
	for _, msg := range messages {
		if f.matches(msg) {
			result = append(result, msg)
		}
	}
	return result
}

func (f *MessageFilter) matches(msg *Message) bool {
	// Check kind
	if len(f.Kinds) > 0 {
		found := false
		for _, k := range f.Kinds {
			if msg.Kind == k {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check priority
	if msg.Priority < f.MinPriority {
		return false
	}

	return true
}

// MessageStats computes message statistics
type MessageStats struct {
	Total       int
	ByKind      map[MessageKind]int
	AvgPriority float64
}

// ComputeMessageStats computes statistics for messages
func ComputeMessageStats(messages []*Message) *MessageStats {
	stats := &MessageStats{
		Total:  len(messages),
		ByKind: make(map[MessageKind]int),
	}

	if len(messages) == 0 {
		return stats
	}

	var totalPriority int
	for _, msg := range messages {
		stats.ByKind[msg.Kind]++
		totalPriority += int(msg.Priority)
	}
	stats.AvgPriority = float64(totalPriority) / float64(len(messages))

	return stats
}
