package sfe

import (
	"testing"
	"time"

	"github.com/lnmplang/lnmp-sdk-go/core"
	"github.com/lnmplang/lnmp-sdk-go/envelope"
)

func TestContextProfileDefault(t *testing.T) {
	profile := NewContextProfile()

	if profile.FreshnessScore != 0.5 {
		t.Errorf("Expected freshness 0.5, got %f", profile.FreshnessScore)
	}
	if profile.Importance != 128 {
		t.Errorf("Expected importance 128, got %d", profile.Importance)
	}
	if profile.RiskLevel != RiskLow {
		t.Errorf("Expected risk Low, got %s", profile.RiskLevel)
	}
	if profile.Confidence != 0.5 {
		t.Errorf("Expected confidence 0.5, got %f", profile.Confidence)
	}
}

func TestCompositeScoreDefaultWeights(t *testing.T) {
	profile := &ContextProfile{
		FreshnessScore: 0.8,
		Importance:     200, // ~0.78 normalized
		RiskLevel:      RiskLow,
		Confidence:     0.9,
	}

	score := profile.CompositeScore()
	// 0.3*0.8 + 0.4*0.78 + 0.3*0.9 = 0.24 + 0.312 + 0.27 = 0.822
	expected := 0.822
	if score < expected-0.02 || score > expected+0.02 {
		t.Errorf("Expected ~%f, got %f", expected, score)
	}
}

func TestCompositeScoreWithRiskPenalty(t *testing.T) {
	profile := &ContextProfile{
		FreshnessScore: 1.0,
		Importance:     255,
		RiskLevel:      RiskHigh, // 0.5 penalty
		Confidence:     1.0,
	}

	score := profile.CompositeScore()
	// (1.0) * 0.5 = 0.5
	expected := 0.5
	if score < expected-0.01 || score > expected+0.01 {
		t.Errorf("Expected ~%f, got %f", expected, score)
	}
}

func TestRiskLevelPenalty(t *testing.T) {
	tests := []struct {
		risk    RiskLevel
		penalty float64
	}{
		{RiskLow, 1.0},
		{RiskMedium, 0.8},
		{RiskHigh, 0.5},
		{RiskCritical, 0.1},
	}

	for _, test := range tests {
		if test.risk.Penalty() != test.penalty {
			t.Errorf("%s penalty = %f, expected %f", test.risk, test.risk.Penalty(), test.penalty)
		}
	}
}

func TestScorerFreshnessDecay(t *testing.T) {
	scorer := NewContextScorer()
	now := time.Now().UnixMilli()

	record := core.NewRecordBuilder().WithInt(12, 42).Build()

	// Fresh record
	env := envelope.Wrap(record, envelope.WithSource("test"))
	env.CreatedAt = now
	profile := scorer.ScoreEnvelopeAt(env, now)
	if profile.FreshnessScore < 0.99 {
		t.Errorf("Fresh record should have ~1.0 freshness, got %f", profile.FreshnessScore)
	}

	// 1 hour old
	env.CreatedAt = now - 3_600_000
	profile = scorer.ScoreEnvelopeAt(env, now)
	if profile.FreshnessScore < 0.95 {
		t.Errorf("1h old record should have >0.95 freshness, got %f", profile.FreshnessScore)
	}

	// 24 hours old (decay constant)
	env.CreatedAt = now - 86_400_000
	profile = scorer.ScoreEnvelopeAt(env, now)
	// e^(-1) ≈ 0.368
	expected := 0.368
	if profile.FreshnessScore < expected-0.02 || profile.FreshnessScore > expected+0.02 {
		t.Errorf("24h old record should have ~%f freshness, got %f", expected, profile.FreshnessScore)
	}
}

func TestScorerTrustedSource(t *testing.T) {
	config := DefaultScorerConfig()
	config.TrustedSources = []string{"auth-service"}
	scorer := NewContextScorerWithConfig(config)

	record := core.NewRecord()
	env := envelope.Wrap(record, envelope.WithSource("auth-service"))

	profile := scorer.ScoreEnvelope(env)
	// Trusted source gets +0.2 boost
	expected := 0.7
	if profile.Confidence < expected-0.01 {
		t.Errorf("Trusted source should have ~%f confidence, got %f", expected, profile.Confidence)
	}
}

func TestScorerSuspiciousSource(t *testing.T) {
	config := DefaultScorerConfig()
	config.SuspiciousSources = []string{"malicious"}
	scorer := NewContextScorerWithConfig(config)

	record := core.NewRecord()
	env := envelope.Wrap(record, envelope.WithSource("malicious-actor"))

	profile := scorer.ScoreEnvelope(env)
	if profile.RiskLevel != RiskHigh {
		t.Errorf("Suspicious source should be High risk, got %s", profile.RiskLevel)
	}
}

func TestScoreRecord(t *testing.T) {
	scorer := NewContextScorer()

	record := core.NewRecordBuilder().
		WithInt(12, 100).
		WithBool(7, true).
		WithString(20, "test").
		Build()

	profile := scorer.ScoreRecord(record)
	// 3 fields * 10 = 30 importance
	if profile.Importance != 30 {
		t.Errorf("Expected importance 30, got %d", profile.Importance)
	}
}

func TestFilterByThreshold(t *testing.T) {
	contexts := []*RankedContext{
		{Profile: &ContextProfile{FreshnessScore: 0.9, Importance: 200, Confidence: 0.9, RiskLevel: RiskLow}},
		{Profile: &ContextProfile{FreshnessScore: 0.3, Importance: 50, Confidence: 0.3, RiskLevel: RiskLow}},
		{Profile: &ContextProfile{FreshnessScore: 0.7, Importance: 150, Confidence: 0.7, RiskLevel: RiskLow}},
	}

	filtered := FilterByThreshold(contexts, 0.5)
	if len(filtered) != 2 {
		t.Errorf("Expected 2 contexts above threshold, got %d", len(filtered))
	}
}

func TestRankForLLM(t *testing.T) {
	contexts := []*RankedContext{
		{Profile: &ContextProfile{FreshnessScore: 0.5, Importance: 100, Confidence: 0.5, RiskLevel: RiskLow}},
		{Profile: &ContextProfile{FreshnessScore: 0.9, Importance: 200, Confidence: 0.9, RiskLevel: RiskLow}},
		{Profile: &ContextProfile{FreshnessScore: 0.3, Importance: 50, Confidence: 0.3, RiskLevel: RiskLow}},
	}

	ranked := RankForLLM(contexts, DefaultWeights())

	// First should have highest score
	if ranked[0].Score < ranked[1].Score {
		t.Error("Ranking should be descending by score")
	}
	if ranked[1].Score < ranked[2].Score {
		t.Error("Ranking should be descending by score")
	}
}

func TestSelectTopK(t *testing.T) {
	contexts := []*RankedContext{
		{Profile: &ContextProfile{FreshnessScore: 0.5, Importance: 100, Confidence: 0.5, RiskLevel: RiskLow}},
		{Profile: &ContextProfile{FreshnessScore: 0.9, Importance: 200, Confidence: 0.9, RiskLevel: RiskLow}},
		{Profile: &ContextProfile{FreshnessScore: 0.3, Importance: 50, Confidence: 0.3, RiskLevel: RiskLow}},
	}

	top2 := SelectTopK(contexts, 2, DefaultWeights())
	if len(top2) != 2 {
		t.Errorf("Expected 2 contexts, got %d", len(top2))
	}
}

func TestComputeStats(t *testing.T) {
	contexts := []*RankedContext{
		{Profile: &ContextProfile{FreshnessScore: 0.8, Importance: 100, Confidence: 0.6, RiskLevel: RiskLow}},
		{Profile: &ContextProfile{FreshnessScore: 0.6, Importance: 200, Confidence: 0.8, RiskLevel: RiskMedium}},
	}

	stats := ComputeStats(contexts)
	if stats.Count != 2 {
		t.Errorf("Expected count 2, got %d", stats.Count)
	}
	if stats.RiskLow != 1 {
		t.Errorf("Expected 1 low risk, got %d", stats.RiskLow)
	}
	if stats.RiskMedium != 1 {
		t.Errorf("Expected 1 medium risk, got %d", stats.RiskMedium)
	}
}
