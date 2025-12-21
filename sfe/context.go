// Package sfe provides Semantic Fidelity Engine for LLM context prioritization.
//
// This package corresponds to lnmp-sfe in Rust.
package sfe

import (
	"math"
	"sort"
	"time"

	"github.com/lnmplang/lnmp-sdk-go/core"
	"github.com/lnmplang/lnmp-sdk-go/envelope"
)

// RiskLevel represents risk assessment
type RiskLevel string

const (
	RiskLow      RiskLevel = "Low"
	RiskMedium   RiskLevel = "Medium"
	RiskHigh     RiskLevel = "High"
	RiskCritical RiskLevel = "Critical"
)

// Value returns numeric risk value (0-3)
func (r RiskLevel) Value() int {
	switch r {
	case RiskLow:
		return 0
	case RiskMedium:
		return 1
	case RiskHigh:
		return 2
	case RiskCritical:
		return 3
	default:
		return 0
	}
}

// Penalty returns risk penalty factor for scoring
func (r RiskLevel) Penalty() float64 {
	switch r {
	case RiskLow:
		return 1.0
	case RiskMedium:
		return 0.8
	case RiskHigh:
		return 0.5
	case RiskCritical:
		return 0.1
	default:
		return 1.0
	}
}

// ContextProfile contains LLM decision metrics for a record
type ContextProfile struct {
	// FreshnessScore: 0.0 = stale, 1.0 = fresh
	FreshnessScore float64 `json:"freshness_score"`

	// Importance: 0 = lowest, 255 = critical
	Importance uint8 `json:"importance"`

	// Risk assessment level
	RiskLevel RiskLevel `json:"risk_level"`

	// Confidence in data: 0.0 = none, 1.0 = full
	Confidence float64 `json:"confidence"`

	// LLM hints (key-value metadata)
	LLMHints map[string]string `json:"llm_hints,omitempty"`
}

// NewContextProfile creates a profile with default values
func NewContextProfile() *ContextProfile {
	return &ContextProfile{
		FreshnessScore: 0.5,
		Importance:     128,
		RiskLevel:      RiskLow,
		Confidence:     0.5,
		LLMHints:       make(map[string]string),
	}
}

// AddHint adds an LLM hint
func (p *ContextProfile) AddHint(key, value string) {
	if p.LLMHints == nil {
		p.LLMHints = make(map[string]string)
	}
	p.LLMHints[key] = value
}

// CompositeScore returns weighted composite score (0.0-1.0)
// Default weights: Freshness 30%, Importance 40%, Confidence 30%
func (p *ContextProfile) CompositeScore() float64 {
	return p.CompositeScoreWeighted(&ScoringWeights{
		FreshnessWeight:  0.3,
		ImportanceWeight: 0.4,
		ConfidenceWeight: 0.3,
	})
}

// CompositeScoreWeighted returns score with custom weights
func (p *ContextProfile) CompositeScoreWeighted(w *ScoringWeights) float64 {
	importanceNormalized := float64(p.Importance) / 255.0

	score := w.FreshnessWeight*p.FreshnessScore +
		w.ImportanceWeight*importanceNormalized +
		w.ConfidenceWeight*p.Confidence

	// Apply risk penalty
	score *= p.RiskLevel.Penalty()

	// Clamp to 0-1
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

// ScoringWeights for composite calculation
type ScoringWeights struct {
	FreshnessWeight  float64
	ImportanceWeight float64
	ConfidenceWeight float64
}

// DefaultWeights returns default scoring weights
func DefaultWeights() *ScoringWeights {
	return &ScoringWeights{
		FreshnessWeight:  0.3,
		ImportanceWeight: 0.4,
		ConfidenceWeight: 0.3,
	}
}

// Normalize weights to sum to 1.0
func (w *ScoringWeights) Normalize() {
	sum := w.FreshnessWeight + w.ImportanceWeight + w.ConfidenceWeight
	if sum > 0 {
		w.FreshnessWeight /= sum
		w.ImportanceWeight /= sum
		w.ConfidenceWeight /= sum
	}
}

// ScorerConfig configures context scoring
type ScorerConfig struct {
	// FreshnessDecayHours controls decay rate (default: 24.0)
	FreshnessDecayHours float64

	// DefaultImportance if not specified (default: 128)
	DefaultImportance uint8

	// DefaultRisk if not specified (default: Low)
	DefaultRisk RiskLevel

	// DefaultConfidence if not specified (default: 0.5)
	DefaultConfidence float64

	// TrustedSources get +0.2 confidence boost
	TrustedSources []string

	// SuspiciousSources get High risk
	SuspiciousSources []string
}

// DefaultScorerConfig returns default configuration
func DefaultScorerConfig() *ScorerConfig {
	return &ScorerConfig{
		FreshnessDecayHours: 24.0,
		DefaultImportance:   128,
		DefaultRisk:         RiskLow,
		DefaultConfidence:   0.5,
		TrustedSources:      []string{},
		SuspiciousSources:   []string{},
	}
}

// ContextScorer evaluates records and envelopes for LLM prioritization
type ContextScorer struct {
	config *ScorerConfig
}

// NewContextScorer creates a scorer with default config
func NewContextScorer() *ContextScorer {
	return &ContextScorer{config: DefaultScorerConfig()}
}

// NewContextScorerWithConfig creates a scorer with custom config
func NewContextScorerWithConfig(config *ScorerConfig) *ContextScorer {
	return &ContextScorer{config: config}
}

// ScoreEnvelope scores an envelope based on metadata
func (s *ContextScorer) ScoreEnvelope(env *envelope.Envelope) *ContextProfile {
	return s.ScoreEnvelopeAt(env, time.Now().UnixMilli())
}

// ScoreEnvelopeAt scores envelope at specific timestamp
func (s *ContextScorer) ScoreEnvelopeAt(env *envelope.Envelope, nowMs int64) *ContextProfile {
	profile := NewContextProfile()

	// Freshness from timestamp
	if env.CreatedAt > 0 {
		ageMs := nowMs - env.CreatedAt
		ageHours := float64(ageMs) / 3_600_000.0
		// Exponential decay: e^(-t/τ)
		profile.FreshnessScore = math.Exp(-ageHours / s.config.FreshnessDecayHours)
	}

	// Confidence and risk from source
	if env.Source != "" {
		profile.Confidence = s.computeConfidence(env.Source)
		profile.RiskLevel = s.computeRisk(env.Source)
	} else {
		profile.Confidence = s.config.DefaultConfidence
		profile.RiskLevel = s.config.DefaultRisk
	}

	profile.Importance = s.config.DefaultImportance
	return profile
}

// ScoreRecord scores a record based on content
func (s *ContextScorer) ScoreRecord(record *core.Record) *ContextProfile {
	profile := NewContextProfile()

	// Importance from field count
	if record != nil {
		fieldCount := len(record.Fields)
		importance := fieldCount * 10
		if importance > 255 {
			importance = 255
		}
		profile.Importance = uint8(importance)
		profile.AddHint("field_count", string(rune('0'+fieldCount)))

		// Check for high-priority FIDs
		for _, field := range record.Fields {
			if field.FID == core.FidPriority {
				if val, ok := field.Value.AsInt(); ok && val > 200 {
					profile.Importance = 255
				}
			}
		}
	}

	return profile
}

// ScoreCombined scores envelope + record
func (s *ContextScorer) ScoreCombined(env *envelope.Envelope, record *core.Record) *ContextProfile {
	profile := s.ScoreEnvelope(env)
	recordProfile := s.ScoreRecord(record)

	// Merge importance from record
	profile.Importance = recordProfile.Importance

	// Merge hints
	for k, v := range recordProfile.LLMHints {
		profile.AddHint(k, v)
	}

	return profile
}

func (s *ContextScorer) computeConfidence(source string) float64 {
	confidence := s.config.DefaultConfidence

	// Boost for trusted sources
	for _, trusted := range s.config.TrustedSources {
		if containsString(source, trusted) {
			confidence = min(confidence+0.2, 1.0)
			break
		}
	}

	return confidence
}

func (s *ContextScorer) computeRisk(source string) RiskLevel {
	// Check suspicious sources
	for _, suspicious := range s.config.SuspiciousSources {
		if containsString(source, suspicious) {
			return RiskHigh
		}
	}
	return s.config.DefaultRisk
}

// ContextPrioritizer provides filtering and ranking utilities
type ContextPrioritizer struct{}

// RankedContext contains envelope, profile, and score
type RankedContext struct {
	Envelope *envelope.Envelope
	Profile  *ContextProfile
	Score    float64
}

// FilterByThreshold filters contexts by minimum composite score
func FilterByThreshold(contexts []*RankedContext, threshold float64) []*RankedContext {
	result := make([]*RankedContext, 0)
	for _, ctx := range contexts {
		if ctx.Profile.CompositeScore() >= threshold {
			result = append(result, ctx)
		}
	}
	return result
}

// FilterByFreshness filters by minimum freshness
func FilterByFreshness(contexts []*RankedContext, minFreshness float64) []*RankedContext {
	result := make([]*RankedContext, 0)
	for _, ctx := range contexts {
		if ctx.Profile.FreshnessScore >= minFreshness {
			result = append(result, ctx)
		}
	}
	return result
}

// FilterByRisk filters by maximum risk level
func FilterByRisk(contexts []*RankedContext, maxRisk RiskLevel) []*RankedContext {
	result := make([]*RankedContext, 0)
	maxValue := maxRisk.Value()
	for _, ctx := range contexts {
		if ctx.Profile.RiskLevel.Value() <= maxValue {
			result = append(result, ctx)
		}
	}
	return result
}

// RankForLLM ranks contexts by composite score (descending)
func RankForLLM(contexts []*RankedContext, weights *ScoringWeights) []*RankedContext {
	// Calculate scores
	for _, ctx := range contexts {
		ctx.Score = ctx.Profile.CompositeScoreWeighted(weights)
	}

	// Sort descending
	sort.Slice(contexts, func(i, j int) bool {
		return contexts[i].Score > contexts[j].Score
	})

	return contexts
}

// SelectTopK selects top K contexts
func SelectTopK(contexts []*RankedContext, k int, weights *ScoringWeights) []*RankedContext {
	ranked := RankForLLM(contexts, weights)
	if k > len(ranked) {
		k = len(ranked)
	}
	return ranked[:k]
}

// ContextStats contains aggregate statistics
type ContextStats struct {
	Count         int     `json:"count"`
	AvgFreshness  float64 `json:"avg_freshness"`
	AvgImportance uint8   `json:"avg_importance"`
	AvgConfidence float64 `json:"avg_confidence"`
	RiskLow       int     `json:"risk_low"`
	RiskMedium    int     `json:"risk_medium"`
	RiskHigh      int     `json:"risk_high"`
	RiskCritical  int     `json:"risk_critical"`
}

// ComputeStats calculates statistics for contexts
func ComputeStats(contexts []*RankedContext) *ContextStats {
	if len(contexts) == 0 {
		return &ContextStats{}
	}

	var totalFreshness float64
	var totalImportance int
	var totalConfidence float64
	stats := &ContextStats{Count: len(contexts)}

	for _, ctx := range contexts {
		totalFreshness += ctx.Profile.FreshnessScore
		totalImportance += int(ctx.Profile.Importance)
		totalConfidence += ctx.Profile.Confidence

		switch ctx.Profile.RiskLevel {
		case RiskLow:
			stats.RiskLow++
		case RiskMedium:
			stats.RiskMedium++
		case RiskHigh:
			stats.RiskHigh++
		case RiskCritical:
			stats.RiskCritical++
		}
	}

	count := float64(len(contexts))
	stats.AvgFreshness = totalFreshness / count
	stats.AvgImportance = uint8(totalImportance / len(contexts))
	stats.AvgConfidence = totalConfidence / count

	return stats
}

// Helper functions
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
