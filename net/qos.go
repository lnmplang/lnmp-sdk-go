// Package net - QoS (Quality of Service) handling
package net

import (
	"time"
)

// QoSLevel represents quality of service levels
type QoSLevel int

const (
	// QoSBestEffort - no guarantees
	QoSBestEffort QoSLevel = iota
	// QoSAtMostOnce - deliver at most once
	QoSAtMostOnce
	// QoSAtLeastOnce - deliver at least once
	QoSAtLeastOnce
	// QoSExactlyOnce - deliver exactly once
	QoSExactlyOnce
)

// String returns QoS level name
func (q QoSLevel) String() string {
	switch q {
	case QoSBestEffort:
		return "BestEffort"
	case QoSAtMostOnce:
		return "AtMostOnce"
	case QoSAtLeastOnce:
		return "AtLeastOnce"
	case QoSExactlyOnce:
		return "ExactlyOnce"
	default:
		return "Unknown"
	}
}

// QoSConfig contains QoS configuration
type QoSConfig struct {
	// Level is the QoS level
	Level QoSLevel
	// MaxRetries for at-least-once delivery
	MaxRetries int
	// RetryDelay between retries
	RetryDelay time.Duration
	// Timeout for message delivery
	Timeout time.Duration
	// AckRequired if acknowledgment is needed
	AckRequired bool
}

// DefaultQoSConfig returns default QoS configuration
func DefaultQoSConfig() *QoSConfig {
	return &QoSConfig{
		Level:       QoSAtMostOnce,
		MaxRetries:  3,
		RetryDelay:  time.Second,
		Timeout:     30 * time.Second,
		AckRequired: false,
	}
}

// QoSHandler manages QoS for messages
type QoSHandler struct {
	config  *QoSConfig
	pending map[string]*pendingMessage
	acked   map[string]bool
}

type pendingMessage struct {
	message     *Message
	retries     int
	lastAttempt time.Time
	delivered   bool
}

// NewQoSHandler creates a new QoS handler
func NewQoSHandler(config *QoSConfig) *QoSHandler {
	if config == nil {
		config = DefaultQoSConfig()
	}
	return &QoSHandler{
		config:  config,
		pending: make(map[string]*pendingMessage),
		acked:   make(map[string]bool),
	}
}

// Process handles a message according to QoS level
func (h *QoSHandler) Process(msg *Message) error {
	switch h.config.Level {
	case QoSBestEffort:
		return h.processBestEffort(msg)
	case QoSAtMostOnce:
		return h.processAtMostOnce(msg)
	case QoSAtLeastOnce:
		return h.processAtLeastOnce(msg)
	case QoSExactlyOnce:
		return h.processExactlyOnce(msg)
	default:
		return h.processBestEffort(msg)
	}
}

func (h *QoSHandler) processBestEffort(msg *Message) error {
	// Just deliver, no guarantees
	return nil
}

func (h *QoSHandler) processAtMostOnce(msg *Message) error {
	// Deliver once, no retry
	return nil
}

func (h *QoSHandler) processAtLeastOnce(msg *Message) error {
	// Track pending, retry until ack
	id := msg.ID
	h.pending[id] = &pendingMessage{
		message:     msg,
		retries:     0,
		lastAttempt: time.Now(),
	}
	return nil
}

func (h *QoSHandler) processExactlyOnce(msg *Message) error {
	// Deduplicate + at-least-once
	id := msg.ID
	if h.acked[id] {
		return nil // Already delivered
	}
	return h.processAtLeastOnce(msg)
}

// Ack acknowledges message delivery
func (h *QoSHandler) Ack(messageID string) {
	h.acked[messageID] = true
	delete(h.pending, messageID)
}

// GetPendingCount returns number of pending messages
func (h *QoSHandler) GetPendingCount() int {
	return len(h.pending)
}

// GetRetryable returns messages ready for retry
func (h *QoSHandler) GetRetryable() []*Message {
	now := time.Now()
	var result []*Message

	for _, pm := range h.pending {
		if now.Sub(pm.lastAttempt) > h.config.RetryDelay && pm.retries < h.config.MaxRetries {
			pm.retries++
			pm.lastAttempt = now
			result = append(result, pm.message)
		}
	}

	return result
}

// PurgeExpired removes expired pending messages
func (h *QoSHandler) PurgeExpired() int {
	now := time.Now()
	count := 0

	for id, pm := range h.pending {
		if now.Sub(pm.lastAttempt) > h.config.Timeout {
			delete(h.pending, id)
			count++
		}
	}

	return count
}
