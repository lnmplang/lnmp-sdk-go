// Package net - Tests for QoS handler
package net

import (
	"testing"
	"time"
)

func TestQoSLevel(t *testing.T) {
	t.Run("String", func(t *testing.T) {
		if QoSBestEffort.String() != "BestEffort" {
			t.Error("BestEffort string mismatch")
		}
		if QoSAtMostOnce.String() != "AtMostOnce" {
			t.Error("AtMostOnce string mismatch")
		}
		if QoSAtLeastOnce.String() != "AtLeastOnce" {
			t.Error("AtLeastOnce string mismatch")
		}
		if QoSExactlyOnce.String() != "ExactlyOnce" {
			t.Error("ExactlyOnce string mismatch")
		}
	})
}

func TestQoSConfig(t *testing.T) {
	t.Run("DefaultConfig", func(t *testing.T) {
		cfg := DefaultQoSConfig()

		if cfg.Level != QoSAtMostOnce {
			t.Error("default level should be AtMostOnce")
		}
		if cfg.MaxRetries != 3 {
			t.Error("default retries should be 3")
		}
		if cfg.Timeout != 30*time.Second {
			t.Error("default timeout should be 30s")
		}
	})

	t.Run("CustomConfig", func(t *testing.T) {
		cfg := &QoSConfig{
			Level:       QoSExactlyOnce,
			MaxRetries:  5,
			RetryDelay:  2 * time.Second,
			Timeout:     60 * time.Second,
			AckRequired: true,
		}

		if cfg.Level != QoSExactlyOnce {
			t.Error("custom level mismatch")
		}
		if !cfg.AckRequired {
			t.Error("AckRequired should be true")
		}
	})
}

func TestQoSHandler(t *testing.T) {
	t.Run("NewHandler", func(t *testing.T) {
		handler := NewQoSHandler(nil)
		if handler == nil {
			t.Fatal("handler should not be nil")
		}
		if handler.config.Level != QoSAtMostOnce {
			t.Error("should use default config")
		}
	})

	t.Run("NewHandlerWithConfig", func(t *testing.T) {
		cfg := &QoSConfig{Level: QoSExactlyOnce}
		handler := NewQoSHandler(cfg)

		if handler.config.Level != QoSExactlyOnce {
			t.Error("should use provided config")
		}
	})

	t.Run("ProcessBestEffort", func(t *testing.T) {
		cfg := &QoSConfig{Level: QoSBestEffort}
		handler := NewQoSHandler(cfg)

		msg := &Message{ID: "test-msg"}
		err := handler.Process(msg)

		if err != nil {
			t.Errorf("BestEffort should not fail: %v", err)
		}
	})

	t.Run("ProcessAtLeastOnce", func(t *testing.T) {
		cfg := &QoSConfig{Level: QoSAtLeastOnce}
		handler := NewQoSHandler(cfg)

		msg := &Message{ID: "test-msg"}
		err := handler.Process(msg)

		if err != nil {
			t.Errorf("AtLeastOnce should not fail: %v", err)
		}

		if handler.GetPendingCount() != 1 {
			t.Error("message should be pending")
		}
	})

	t.Run("Ack", func(t *testing.T) {
		cfg := &QoSConfig{Level: QoSAtLeastOnce}
		handler := NewQoSHandler(cfg)

		msg := &Message{ID: "ack-test"}
		handler.Process(msg)

		if handler.GetPendingCount() != 1 {
			t.Error("should have 1 pending")
		}

		handler.Ack("ack-test")

		if handler.GetPendingCount() != 0 {
			t.Error("should have 0 pending after ack")
		}
	})

	t.Run("ExactlyOnceDedup", func(t *testing.T) {
		cfg := &QoSConfig{Level: QoSExactlyOnce}
		handler := NewQoSHandler(cfg)

		msg := &Message{ID: "dedup-test"}

		// First process
		handler.Process(msg)
		handler.Ack("dedup-test")

		// Second process should be deduplicated
		handler.Process(msg)

		// Should not be pending again
		if handler.GetPendingCount() != 0 {
			t.Error("duplicate should be skipped")
		}
	})

	t.Run("GetRetryable", func(t *testing.T) {
		cfg := &QoSConfig{
			Level:      QoSAtLeastOnce,
			RetryDelay: 1 * time.Millisecond,
			MaxRetries: 3,
		}
		handler := NewQoSHandler(cfg)

		msg := &Message{ID: "retry-test"}
		handler.Process(msg)

		time.Sleep(5 * time.Millisecond)

		retryable := handler.GetRetryable()
		if len(retryable) != 1 {
			t.Errorf("expected 1 retryable, got %d", len(retryable))
		}
	})

	t.Run("PurgeExpired", func(t *testing.T) {
		cfg := &QoSConfig{
			Level:   QoSAtLeastOnce,
			Timeout: 1 * time.Millisecond,
		}
		handler := NewQoSHandler(cfg)

		msg := &Message{ID: "expire-test"}
		handler.Process(msg)

		time.Sleep(5 * time.Millisecond)

		purged := handler.PurgeExpired()
		if purged != 1 {
			t.Errorf("expected 1 purged, got %d", purged)
		}

		if handler.GetPendingCount() != 0 {
			t.Error("pending should be 0 after purge")
		}
	})
}
