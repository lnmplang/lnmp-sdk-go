// Package net provides network behavior and routing for LNMP messages.
//
// This package corresponds to lnmp-net in Rust.
package net

import (
	"time"

	"github.com/lnmplang/lnmp-sdk-go/core"
	"github.com/lnmplang/lnmp-sdk-go/envelope"
)

// RoutingDecision represents the routing decision for a message
type RoutingDecision string

const (
	SendToLLM      RoutingDecision = "SendToLLM"
	ProcessLocally RoutingDecision = "ProcessLocally"
	Drop           RoutingDecision = "Drop"
	Forward        RoutingDecision = "Forward"
)

// MessageKind represents the type of message
type MessageKind string

const (
	KindEvent    MessageKind = "Event"
	KindCommand  MessageKind = "Command"
	KindQuery    MessageKind = "Query"
	KindResponse MessageKind = "Response"
	KindAlert    MessageKind = "Alert"
)

// RiskLevel represents the risk level of a message
type RiskLevel string

const (
	RiskLow      RiskLevel = "Low"
	RiskMedium   RiskLevel = "Medium"
	RiskHigh     RiskLevel = "High"
	RiskCritical RiskLevel = "Critical"
)

// Message represents a network message
type Message struct {
	ID       string             `json:"id,omitempty"`
	Envelope *envelope.Envelope `json:"envelope"`
	Kind     MessageKind        `json:"kind"`
	Priority uint8              `json:"priority"` // 0-255
	TTLMs    int64              `json:"ttl_ms"`
}

// ContextProfile represents context scoring (SFE)
type ContextProfile struct {
	FreshnessScore  float64   `json:"freshness_score"`
	ImportanceScore float64   `json:"importance_score"`
	ConfidenceScore float64   `json:"confidence_score"`
	RiskLevel       RiskLevel `json:"risk_level"`
	CompositeScore  float64   `json:"composite_score"`
}

// Importance calculates the importance score for a Message
func Importance(msg *Message) float64 {
	if msg == nil || msg.Envelope == nil {
		return 0.0
	}

	score := float64(msg.Priority) / 255.0

	switch msg.Kind {
	case KindCommand:
		score *= 1.2
	case KindQuery:
		score *= 1.1
	case KindAlert:
		score *= 1.3
	case KindEvent:
		score *= 1.0
	case KindResponse:
		score *= 0.9
	}

	if msg.TTLMs > 0 {
		freshnessBoost := float64(msg.TTLMs) / 10000.0
		if freshnessBoost > 0.2 {
			freshnessBoost = 0.2
		}
		score += freshnessBoost
	}

	if score > 1.0 {
		score = 1.0
	}
	if score < 0.0 {
		score = 0.0
	}

	return score
}

// Decide makes a routing decision based on the message and threshold
func Decide(msg *Message, threshold float64) RoutingDecision {
	if msg == nil {
		return Drop
	}

	importance := Importance(msg)

	// Check TTL expiration
	if msg.TTLMs > 0 && msg.Envelope != nil {
		age := time.Now().UnixMilli() - msg.Envelope.CreatedAt
		if age > msg.TTLMs {
			return Drop
		}
	}

	if importance >= threshold {
		return SendToLLM
	}

	if importance >= threshold*0.5 {
		return ProcessLocally
	}

	return Drop
}

// ShouldSendToLLM checks if message should be sent to LLM
func ShouldSendToLLM(msg *Message, threshold float64) bool {
	return Decide(msg, threshold) == SendToLLM
}

// ScoreContext calculates a ContextProfile for an envelope
func ScoreContext(env *envelope.Envelope) *ContextProfile {
	if env == nil {
		return &ContextProfile{RiskLevel: RiskLow}
	}

	profile := &ContextProfile{RiskLevel: RiskLow}

	// Freshness based on age
	if env.CreatedAt > 0 {
		ageMs := time.Now().UnixMilli() - env.CreatedAt
		decayFactor := float64(ageMs) / 60000.0
		profile.FreshnessScore = 1.0 - decayFactor
		if profile.FreshnessScore < 0.0 {
			profile.FreshnessScore = 0.0
		}
	} else {
		profile.FreshnessScore = 0.5
	}

	// Importance based on record content
	if env.Record != nil {
		fieldCount := len(env.Record.Fields)
		profile.ImportanceScore = float64(fieldCount) / 20.0
		if profile.ImportanceScore > 1.0 {
			profile.ImportanceScore = 1.0
		}

		// Check for high-priority FIDs
		for _, field := range env.Record.Fields {
			switch field.FID {
			case core.FidPriority:
				if val, ok := field.Value.AsInt(); ok && val > 200 {
					profile.ImportanceScore += 0.3
					if profile.ImportanceScore > 1.0 {
						profile.ImportanceScore = 1.0
					}
				}
			case core.FidConfidence:
				if val, ok := field.Value.AsFloat(); ok {
					profile.ConfidenceScore = val
				}
			}
		}
	}

	// Default confidence
	if profile.ConfidenceScore == 0 {
		profile.ConfidenceScore = 0.7
	}

	// Composite score
	profile.CompositeScore = profile.FreshnessScore*0.3 +
		profile.ImportanceScore*0.4 +
		profile.ConfidenceScore*0.3

	// Risk level
	switch {
	case profile.CompositeScore >= 0.8:
		profile.RiskLevel = RiskCritical
	case profile.CompositeScore >= 0.6:
		profile.RiskLevel = RiskHigh
	case profile.CompositeScore >= 0.4:
		profile.RiskLevel = RiskMedium
	default:
		profile.RiskLevel = RiskLow
	}

	return profile
}
