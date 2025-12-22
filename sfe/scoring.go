// Package sfe - Semantic scoring (matches scoring logic in context.rs)
package sfe

import (
	"sort"
)

// FieldScore represents a scored field
type FieldScore struct {
	FieldName  string
	Score      float64
	Confidence float64
	Reason     string
}

// Scorer computes semantic scores for fields
type Scorer struct {
	weights  map[string]float64
	defaults float64
}

// NewScorer creates a new semantic scorer
func NewScorer() *Scorer {
	return &Scorer{
		weights:  make(map[string]float64),
		defaults: 0.5,
	}
}

// SetWeight sets importance weight for a field name
func (s *Scorer) SetWeight(fieldName string, weight float64) {
	if weight < 0 {
		weight = 0
	}
	if weight > 1 {
		weight = 1
	}
	s.weights[fieldName] = weight
}

// SetDefaultWeight sets default weight for unknown fields
func (s *Scorer) SetDefaultWeight(weight float64) {
	s.defaults = weight
}

// Score computes score for a single field
func (s *Scorer) Score(fieldName string) float64 {
	if w, ok := s.weights[fieldName]; ok {
		return w
	}
	return s.defaults
}

// ScoreAll computes scores for multiple fields
func (s *Scorer) ScoreAll(fieldNames []string) []FieldScore {
	results := make([]FieldScore, len(fieldNames))
	for i, name := range fieldNames {
		results[i] = FieldScore{
			FieldName:  name,
			Score:      s.Score(name),
			Confidence: 1.0,
		}
	}
	return results
}

// RankFields returns fields sorted by score (highest first)
func (s *Scorer) RankFields(fieldNames []string) []FieldScore {
	scores := s.ScoreAll(fieldNames)
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})
	return scores
}

// FilterAboveThreshold returns fields with score above threshold
func (s *Scorer) FilterAboveThreshold(fieldNames []string, threshold float64) []FieldScore {
	var results []FieldScore
	for _, name := range fieldNames {
		score := s.Score(name)
		if score >= threshold {
			results = append(results, FieldScore{
				FieldName:  name,
				Score:      score,
				Confidence: 1.0,
			})
		}
	}
	return results
}

// SemanticScoreConfig configures semantic scoring behavior
type SemanticScoreConfig struct {
	// ContextWeight weights context relevance (0-1)
	ContextWeight float64
	// ImportanceWeight weights field importance (0-1)
	ImportanceWeight float64
	// FrequencyWeight weights field frequency (0-1)
	FrequencyWeight float64
	// RecencyWeight weights recency in conversation (0-1)
	RecencyWeight float64
}

// DefaultScoreConfig returns default scoring config
func DefaultScoreConfig() *SemanticScoreConfig {
	return &SemanticScoreConfig{
		ContextWeight:    0.3,
		ImportanceWeight: 0.4,
		FrequencyWeight:  0.15,
		RecencyWeight:    0.15,
	}
}

// CompositeScorer combines multiple scoring factors
type CompositeScorer struct {
	config       *SemanticScoreConfig
	contextScore map[string]float64
	importance   *Scorer
	frequency    map[string]int
	recency      map[string]int
	maxRecency   int
}

// NewCompositeScorer creates a composite scorer
func NewCompositeScorer(config *SemanticScoreConfig) *CompositeScorer {
	if config == nil {
		config = DefaultScoreConfig()
	}
	return &CompositeScorer{
		config:       config,
		contextScore: make(map[string]float64),
		importance:   NewScorer(),
		frequency:    make(map[string]int),
		recency:      make(map[string]int),
		maxRecency:   0,
	}
}

// SetContextScore sets context relevance for a field
func (cs *CompositeScorer) SetContextScore(fieldName string, score float64) {
	cs.contextScore[fieldName] = score
}

// SetImportance sets field importance
func (cs *CompositeScorer) SetImportance(fieldName string, importance float64) {
	cs.importance.SetWeight(fieldName, importance)
}

// RecordUsage records field usage for frequency/recency
func (cs *CompositeScorer) RecordUsage(fieldName string) {
	cs.frequency[fieldName]++
	cs.maxRecency++
	cs.recency[fieldName] = cs.maxRecency
}

// ComputeScore computes composite score for a field
func (cs *CompositeScorer) ComputeScore(fieldName string) float64 {
	var score float64

	// Context relevance
	if ctx, ok := cs.contextScore[fieldName]; ok {
		score += cs.config.ContextWeight * ctx
	}

	// Importance
	score += cs.config.ImportanceWeight * cs.importance.Score(fieldName)

	// Frequency (normalized)
	maxFreq := 0
	for _, f := range cs.frequency {
		if f > maxFreq {
			maxFreq = f
		}
	}
	if maxFreq > 0 {
		freq := float64(cs.frequency[fieldName]) / float64(maxFreq)
		score += cs.config.FrequencyWeight * freq
	}

	// Recency (normalized)
	if cs.maxRecency > 0 {
		if r, ok := cs.recency[fieldName]; ok {
			recency := float64(r) / float64(cs.maxRecency)
			score += cs.config.RecencyWeight * recency
		}
	}

	return score
}

// RankAll ranks all known fields by composite score
func (cs *CompositeScorer) RankAll() []FieldScore {
	// Collect all field names
	fields := make(map[string]bool)
	for f := range cs.contextScore {
		fields[f] = true
	}
	for f := range cs.frequency {
		fields[f] = true
	}

	// Compute scores
	var results []FieldScore
	for f := range fields {
		results = append(results, FieldScore{
			FieldName:  f,
			Score:      cs.ComputeScore(f),
			Confidence: 1.0,
		})
	}

	// Sort descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}
