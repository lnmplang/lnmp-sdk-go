// Package sfe - Tests for scoring
package sfe

import (
	"testing"
)

func TestScorer(t *testing.T) {
	t.Run("NewScorer", func(t *testing.T) {
		s := NewScorer()
		if s == nil {
			t.Fatal("NewScorer returned nil")
		}
	})

	t.Run("SetWeight", func(t *testing.T) {
		s := NewScorer()
		s.SetWeight("important_field", 0.9)

		score := s.Score("important_field")
		if score != 0.9 {
			t.Errorf("expected 0.9, got %f", score)
		}
	})

	t.Run("DefaultWeight", func(t *testing.T) {
		s := NewScorer()
		s.SetDefaultWeight(0.3)

		score := s.Score("unknown_field")
		if score != 0.3 {
			t.Errorf("expected 0.3, got %f", score)
		}
	})

	t.Run("ClampWeight", func(t *testing.T) {
		s := NewScorer()
		s.SetWeight("too_high", 1.5)
		s.SetWeight("too_low", -0.5)

		if s.Score("too_high") != 1.0 {
			t.Error("weight should be clamped to 1.0")
		}
		if s.Score("too_low") != 0.0 {
			t.Error("weight should be clamped to 0.0")
		}
	})

	t.Run("ScoreAll", func(t *testing.T) {
		s := NewScorer()
		s.SetWeight("a", 0.8)
		s.SetWeight("b", 0.6)

		scores := s.ScoreAll([]string{"a", "b", "c"})
		if len(scores) != 3 {
			t.Errorf("expected 3 scores, got %d", len(scores))
		}
		if scores[0].Score != 0.8 {
			t.Error("score a should be 0.8")
		}
	})

	t.Run("RankFields", func(t *testing.T) {
		s := NewScorer()
		s.SetWeight("low", 0.2)
		s.SetWeight("high", 0.9)
		s.SetWeight("medium", 0.5)

		ranked := s.RankFields([]string{"low", "high", "medium"})
		if ranked[0].FieldName != "high" {
			t.Error("highest score should be first")
		}
		if ranked[2].FieldName != "low" {
			t.Error("lowest score should be last")
		}
	})

	t.Run("FilterAboveThreshold", func(t *testing.T) {
		s := NewScorer()
		s.SetWeight("a", 0.9)
		s.SetWeight("b", 0.3)
		s.SetWeight("c", 0.7)

		filtered := s.FilterAboveThreshold([]string{"a", "b", "c"}, 0.5)
		if len(filtered) != 2 {
			t.Errorf("expected 2 results, got %d", len(filtered))
		}
	})
}

func TestCompositeScorer(t *testing.T) {
	t.Run("DefaultConfig", func(t *testing.T) {
		cfg := DefaultScoreConfig()
		if cfg.ContextWeight+cfg.ImportanceWeight+cfg.FrequencyWeight+cfg.RecencyWeight != 1.0 {
			t.Error("weights should sum to 1.0")
		}
	})

	t.Run("NewCompositeScorer", func(t *testing.T) {
		cs := NewCompositeScorer(nil)
		if cs == nil {
			t.Fatal("NewCompositeScorer returned nil")
		}
	})

	t.Run("ComputeScore", func(t *testing.T) {
		cs := NewCompositeScorer(nil)
		cs.SetContextScore("field1", 0.8)
		cs.SetImportance("field1", 0.9)
		cs.RecordUsage("field1")

		score := cs.ComputeScore("field1")
		if score <= 0 {
			t.Error("score should be positive")
		}
	})

	t.Run("RecordUsage", func(t *testing.T) {
		cs := NewCompositeScorer(nil)
		cs.RecordUsage("field1")
		cs.RecordUsage("field1")
		cs.RecordUsage("field2")

		score1 := cs.ComputeScore("field1")
		score2 := cs.ComputeScore("field2")

		if score1 <= score2 {
			t.Error("field1 should have higher score due to more usage")
		}
	})

	t.Run("RankAll", func(t *testing.T) {
		cs := NewCompositeScorer(nil)
		cs.SetContextScore("low", 0.2)
		cs.SetContextScore("high", 0.9)
		cs.SetImportance("high", 0.8)

		ranked := cs.RankAll()
		if len(ranked) != 2 {
			t.Errorf("expected 2 results, got %d", len(ranked))
		}
		if ranked[0].FieldName != "high" {
			t.Error("high should be first")
		}
	})
}

func TestFieldScore(t *testing.T) {
	t.Run("FieldScore", func(t *testing.T) {
		fs := FieldScore{
			FieldName:  "test",
			Score:      0.75,
			Confidence: 0.95,
			Reason:     "high importance",
		}

		if fs.FieldName != "test" {
			t.Error("FieldName mismatch")
		}
		if fs.Score != 0.75 {
			t.Error("Score mismatch")
		}
	})
}
