// Package lnmp is the meta package that re-exports all LNMP SDK modules.
//
// This package provides a convenient single import for all LNMP functionality,
// similar to `use lnmp::prelude::*` in Rust.
//
// Example:
//
//	import "github.com/lnmplang/lnmp-sdk-go"
//
//	func main() {
//	    // Parse LNMP text
//	    record, _ := lnmp.Parse("F12=14532;F7=1")
//
//	    // Encode back to text
//	    text := lnmp.Encode(record)
//
//	    // Use FID constants
//	    fmt.Println(lnmp.FidNames[lnmp.FidUserId])
//	}
package lnmp

import (
	"github.com/lnmplang/lnmp-sdk-go/codec"
	"github.com/lnmplang/lnmp-sdk-go/core"
	"github.com/lnmplang/lnmp-sdk-go/embedding"
	"github.com/lnmplang/lnmp-sdk-go/envelope"
	"github.com/lnmplang/lnmp-sdk-go/llb"
	"github.com/lnmplang/lnmp-sdk-go/net"
	"github.com/lnmplang/lnmp-sdk-go/quant"
	"github.com/lnmplang/lnmp-sdk-go/sanitize"
	"github.com/lnmplang/lnmp-sdk-go/sfe"
	"github.com/lnmplang/lnmp-sdk-go/spatial"
)

// Version returns the SDK version
func Version() string {
	return "0.5.16"
}

// ProtocolVersion returns the supported LNMP protocol version
func ProtocolVersion() string {
	return "0.5"
}

// ============================================================================
// Re-exports from core
// ============================================================================

type (
	// Value types
	ValueType = core.ValueType
	Value     = core.Value
	Field     = core.Field
	Record    = core.Record
	Fid       = core.Fid

	// Builders
	RecordBuilder = core.RecordBuilder
)

// Type constants
const (
	TypeNull       = core.TypeNull
	TypeBool       = core.TypeBool
	TypeInt        = core.TypeInt
	TypeFloat      = core.TypeFloat
	TypeString     = core.TypeString
	TypeArray      = core.TypeArray
	TypeNested     = core.TypeNested
	TypeBytes      = core.TypeBytes
	TypeIntArray   = core.TypeIntArray
	TypeFloatArray = core.TypeFloatArray
	TypeBoolArray  = core.TypeBoolArray
)

// Value constructors
var (
	NewNullValue       = core.NewNullValue
	NewBoolValue       = core.NewBoolValue
	NewIntValue        = core.NewIntValue
	NewFloatValue      = core.NewFloatValue
	NewStringValue     = core.NewStringValue
	NewArrayValue      = core.NewArrayValue
	NewNestedValue     = core.NewNestedValue
	NewIntArrayValue   = core.NewIntArrayValue
	NewFloatArrayValue = core.NewFloatArrayValue
	NewBoolArrayValue  = core.NewBoolArrayValue
)

// Record/Field constructors
var (
	NewRecord        = core.NewRecord
	NewField         = core.NewField
	NewRecordBuilder = core.NewRecordBuilder
)

// FID constants - re-export commonly used ones
const (
	FidVersion     = core.FidVersion
	FidTimestamp   = core.FidTimestamp
	FidIsActive    = core.FidIsActive
	FidPriority    = core.FidPriority
	FidUserId      = core.FidUserId
	FidName        = core.FidName
	FidEmbedding   = core.FidEmbedding
	FidPosition    = core.FidPosition
	FidTemperature = core.FidTemperature
	FidConfidence  = core.FidConfidence
	FidModelId     = core.FidModelId
	FidMessageKind = core.FidMessageKind
)

// FID names map
var FidNames = core.FidNames

// ============================================================================
// Re-exports from codec
// ============================================================================

type (
	Parser        = codec.Parser
	Encoder       = codec.Encoder
	EncoderConfig = codec.EncoderConfig
)

var (
	Parse                = codec.Parse
	Encode               = codec.Encode
	EncodeInline         = codec.EncodeInline
	NewParser            = codec.NewParser
	NewEncoder           = codec.NewEncoder
	NewEncoderWithConfig = codec.NewEncoderWithConfig
	DefaultEncoderConfig = codec.DefaultEncoderConfig

	// Binary codec
	NewBinaryEncoder       = codec.NewBinaryEncoder
	NewBinaryDecoder       = codec.NewBinaryDecoder
	EncodeRecordToBinary   = codec.EncodeRecordToBinary
	DecodeRecordFromBinary = codec.DecodeRecordFromBinary
)

// ============================================================================
// Re-exports from envelope
// ============================================================================

type (
	Envelope        = envelope.Envelope
	EnvelopeOption  = envelope.Option
	EnvelopeBuilder = envelope.Builder
)

var (
	Wrap               = envelope.Wrap
	WithSource         = envelope.WithSource
	WithTraceID        = envelope.WithTraceID
	WithSpanID         = envelope.WithSpanID
	WithLabels         = envelope.WithLabels
	WithVersion        = envelope.WithVersion
	FromHeaders        = envelope.FromHeaders
	NewEnvelopeBuilder = envelope.NewBuilder
)

// ============================================================================
// Re-exports from net
// ============================================================================

type (
	RoutingDecision = net.RoutingDecision
	MessageKind     = net.MessageKind
	RiskLevel       = net.RiskLevel
	Message         = net.Message
	ContextProfile  = net.ContextProfile
)

const (
	SendToLLM      = net.SendToLLM
	ProcessLocally = net.ProcessLocally
	Drop           = net.Drop
	Forward        = net.Forward

	KindEvent    = net.KindEvent
	KindCommand  = net.KindCommand
	KindQuery    = net.KindQuery
	KindResponse = net.KindResponse
	KindAlert    = net.KindAlert

	RiskLow      = net.RiskLow
	RiskMedium   = net.RiskMedium
	RiskHigh     = net.RiskHigh
	RiskCritical = net.RiskCritical
)

var (
	Importance      = net.Importance
	Decide          = net.Decide
	ShouldSendToLLM = net.ShouldSendToLLM
	ScoreContext    = net.ScoreContext
)

// ============================================================================
// Re-exports from embedding
// ============================================================================

type (
	Vector         = embedding.Vector
	EmbeddingDelta = embedding.Delta
)

var (
	NewVector         = embedding.NewVector
	ComputeDelta      = embedding.ComputeDelta
	ApplyDelta        = embedding.ApplyDelta
	CosineSimilarity  = embedding.CosineSimilarity
	EuclideanDistance = embedding.EuclideanDistance
	DotProduct        = embedding.DotProduct
	Normalize         = embedding.Normalize
)

// ============================================================================
// Re-exports from quant
// ============================================================================

type (
	QuantScheme     = quant.Scheme
	QuantizedVector = quant.QuantizedVector
)

const (
	QuantFP16   = quant.SchemeFP16
	QuantInt8   = quant.SchemeInt8
	QuantInt4   = quant.SchemeInt4
	QuantBinary = quant.SchemeBinary
)

var (
	Quantize   = quant.Quantize
	Dequantize = quant.Dequantize
)

// ============================================================================
// Re-exports from core/checksum
// ============================================================================

var (
	ComputeChecksum  = core.Compute
	ValidateChecksum = core.Validate
	FormatChecksum   = core.FormatChecksum
	ParseChecksum    = core.ParseChecksum
)

// ============================================================================
// Re-exports from sfe
// ============================================================================

type (
	SfeContextProfile = sfe.ContextProfile
	SfeContextScorer  = sfe.ContextScorer
	SfeScorerConfig   = sfe.ScorerConfig
	SfeScoringWeights = sfe.ScoringWeights
)

var (
	NewContextScorer    = sfe.NewContextScorer
	NewContextProfile   = sfe.NewContextProfile
	DefaultScorerConfig = sfe.DefaultScorerConfig
)

// ============================================================================
// Re-exports from sanitize
// ============================================================================

var (
	Sanitize        = sanitize.Sanitize
	SanitizeDefault = sanitize.SanitizeDefault
)

// ============================================================================
// Re-exports from spatial
// ============================================================================

type (
	Position2D   = spatial.Position2D
	Position3D   = spatial.Position3D
	Rotation     = spatial.Rotation
	Velocity     = spatial.Velocity
	Quaternion   = spatial.Quaternion
	BoundingBox  = spatial.BoundingBox
	SpatialState = spatial.SpatialState
)

var (
	NewPosition3D = spatial.NewPosition3D
	NewRotation   = spatial.NewRotation
	NewVelocity   = spatial.NewVelocity
	NewQuaternion = spatial.NewQuaternion
)

// ============================================================================
// Re-exports from llb
// ============================================================================

type (
	ExplainEncoder     = llb.ExplainEncoder
	ShortFormEncoder   = llb.ShortFormEncoder
	PromptOptimizer    = llb.PromptOptimizer
	SemanticDictionary = llb.SemanticDictionary
)

var (
	NewExplainEncoderDefault   = llb.NewExplainEncoderDefault
	NewShortFormEncoderDefault = llb.NewShortFormEncoderDefault
	NewPromptOptimizerDefault  = llb.NewPromptOptimizerDefault
)
