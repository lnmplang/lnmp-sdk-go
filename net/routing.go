// Package net - Extended content routing
package net

import (
	"github.com/lnmplang/lnmp-sdk-go/core"
	"github.com/lnmplang/lnmp-sdk-go/envelope"
)

// ContentRouter routes messages based on content analysis
type ContentRouter struct {
	config *RouterConfig
}

// RouterConfig configures content routing
type RouterConfig struct {
	LLMThreshold  float64
	DropThreshold float64
	MaxBatchSize  int
}

// DefaultRouterConfig returns default configuration
func DefaultRouterConfig() *RouterConfig {
	return &RouterConfig{
		LLMThreshold:  0.7,
		DropThreshold: 0.1,
		MaxBatchSize:  100,
	}
}

// NewContentRouter creates a router
func NewContentRouter(config *RouterConfig) *ContentRouter {
	if config == nil {
		config = DefaultRouterConfig()
	}
	return &ContentRouter{config: config}
}

// RoutingResult contains routing decision details
type RoutingResult struct {
	Decision RoutingDecision
	Score    float64
	Reason   string
}

// RouteMessage routes a message
func (r *ContentRouter) RouteMessage(msg *Message) *RoutingResult {
	result := &RoutingResult{
		Decision: ProcessLocally,
		Score:    0.5,
	}

	if msg == nil {
		result.Decision = Drop
		result.Reason = "Nil message"
		return result
	}

	score := Importance(msg)
	result.Score = score

	if score >= r.config.LLMThreshold {
		result.Decision = SendToLLM
		result.Reason = "High importance"
	} else if score < r.config.DropThreshold {
		result.Decision = Drop
		result.Reason = "Below threshold"
	} else {
		result.Decision = ProcessLocally
		result.Reason = "Medium importance"
	}

	return result
}

// RouteEnvelope routes based on envelope
func (r *ContentRouter) RouteEnvelope(env *envelope.Envelope) *RoutingResult {
	if env == nil {
		return &RoutingResult{Decision: Drop, Score: 0, Reason: "Nil envelope"}
	}

	profile := ScoreContext(env)
	result := &RoutingResult{
		Score: profile.CompositeScore,
	}

	if profile.CompositeScore >= r.config.LLMThreshold {
		result.Decision = SendToLLM
		result.Reason = "High composite score"
	} else if profile.CompositeScore < r.config.DropThreshold {
		result.Decision = Drop
		result.Reason = "Low composite score"
	} else {
		result.Decision = ProcessLocally
		result.Reason = "Medium score"
	}

	return result
}

// RecordImportance calculates importance from record fields
func RecordImportance(record *core.Record) float64 {
	if record == nil || len(record.Fields) == 0 {
		return 0.0
	}

	score := 0.0
	fieldCount := float64(len(record.Fields))

	// Base score from field count
	score = fieldCount / 50.0
	if score > 0.5 {
		score = 0.5
	}

	// Check priority fields
	for _, field := range record.Fields {
		switch field.FID {
		case core.FidPriority:
			if val, ok := field.Value.AsInt(); ok {
				score += float64(val) / 255.0 * 0.3
			}
		case core.FidConfidence:
			if val, ok := field.Value.AsFloat(); ok {
				score += val * 0.2
			}
		}
	}

	if score > 1.0 {
		score = 1.0
	}

	return score
}

// BatchRouter for batch routing
type BatchRouter struct {
	router  *ContentRouter
	results []*RoutingResult
}

// NewBatchRouter creates batch router
func NewBatchRouter(config *RouterConfig) *BatchRouter {
	return &BatchRouter{
		router:  NewContentRouter(config),
		results: make([]*RoutingResult, 0),
	}
}

// AddMessage adds a message to batch
func (br *BatchRouter) AddMessage(msg *Message) *RoutingResult {
	result := br.router.RouteMessage(msg)
	br.results = append(br.results, result)
	return result
}

// Flush returns and clears batch
func (br *BatchRouter) Flush() []*RoutingResult {
	results := br.results
	br.results = make([]*RoutingResult, 0)
	return results
}

// Size returns queue size
func (br *BatchRouter) Size() int {
	return len(br.results)
}
