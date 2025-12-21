// Package transport provides transport bindings for HTTP, Kafka, gRPC.
//
// This package corresponds to lnmp-transport in Rust.
package transport

import (
	"encoding/base64"
	"errors"
	"strings"

	"github.com/lnmplang/lnmp-sdk-go/codec"
	"github.com/lnmplang/lnmp-sdk-go/core"
	"github.com/lnmplang/lnmp-sdk-go/envelope"
)

// Common errors
var (
	ErrMissingHeader      = errors.New("missing required header")
	ErrInvalidHeaderValue = errors.New("invalid header value")
	ErrMissingBody        = errors.New("missing request body")
)

// Standard LNMP HTTP headers
const (
	HeaderContentType = "Content-Type"
	HeaderSource      = "X-LNMP-Source"
	HeaderTraceID     = "X-LNMP-Trace-ID"
	HeaderSpanID      = "X-LNMP-Span-ID"
	HeaderCreatedAt   = "X-LNMP-Created-At"
	HeaderVersion     = "X-LNMP-Version"
	HeaderEncoding    = "X-LNMP-Encoding"
	HeaderLabelPrefix = "X-LNMP-Label-"

	// W3C Trace Context
	HeaderTraceParent = "traceparent"
	HeaderTraceState  = "tracestate"

	// Content types
	ContentTypeLNMP       = "application/x-lnmp"
	ContentTypeLNMPBinary = "application/x-lnmp+binary"
	ContentTypeJSON       = "application/json"
)

// HTTPRequest represents an HTTP request with LNMP data
type HTTPRequest struct {
	Method  string
	Path    string
	Headers map[string]string
	Body    []byte
}

// HTTPResponse represents an HTTP response with LNMP data
type HTTPResponse struct {
	StatusCode int
	Headers    map[string]string
	Body       []byte
}

// ToHTTPRequest converts an envelope and record to HTTP request
func ToHTTPRequest(env *envelope.Envelope, record *core.Record, path string) *HTTPRequest {
	req := &HTTPRequest{
		Method:  "POST",
		Path:    path,
		Headers: make(map[string]string),
	}

	// Set headers from envelope
	if env != nil {
		for k, v := range env.ToHeaders() {
			req.Headers[k] = v
		}
	}

	// Encode body
	if record != nil {
		req.Body = []byte(codec.Encode(record))
		req.Headers[HeaderContentType] = ContentTypeLNMP
		req.Headers[HeaderEncoding] = "text"
	}

	return req
}

// FromHTTPRequest parses an HTTP request into envelope and record
func FromHTTPRequest(req *HTTPRequest) (*envelope.Envelope, *core.Record, error) {
	if req == nil {
		return nil, nil, ErrMissingBody
	}

	// Parse headers into envelope
	env := envelope.FromHeaders(req.Headers)

	// Parse body
	var record *core.Record
	if len(req.Body) > 0 {
		contentType := req.Headers[HeaderContentType]
		if strings.Contains(contentType, "binary") {
			// Binary decoding would go here
			return env, nil, nil
		}

		// Text decoding
		r, err := codec.Parse(string(req.Body))
		if err != nil {
			return env, nil, err
		}
		record = r
	}

	return env, record, nil
}

// ToHTTPResponse converts an envelope and record to HTTP response
func ToHTTPResponse(env *envelope.Envelope, record *core.Record, statusCode int) *HTTPResponse {
	resp := &HTTPResponse{
		StatusCode: statusCode,
		Headers:    make(map[string]string),
	}

	// Set headers from envelope
	if env != nil {
		for k, v := range env.ToHeaders() {
			resp.Headers[k] = v
		}
	}

	// Encode body
	if record != nil {
		resp.Body = []byte(codec.Encode(record))
		resp.Headers[HeaderContentType] = ContentTypeLNMP
	}

	return resp
}

// KafkaMessage represents a Kafka message with LNMP data
type KafkaMessage struct {
	Topic     string
	Key       []byte
	Value     []byte
	Headers   map[string]string
	Partition int32
	Offset    int64
}

// ToKafkaMessage converts envelope and record to Kafka message
func ToKafkaMessage(env *envelope.Envelope, record *core.Record, topic string) *KafkaMessage {
	msg := &KafkaMessage{
		Topic:   topic,
		Headers: make(map[string]string),
	}

	// Set headers from envelope
	if env != nil {
		for k, v := range env.ToHeaders() {
			msg.Headers[k] = v
		}
		// Use trace ID as key for consistent partitioning
		if env.TraceID != "" {
			msg.Key = []byte(env.TraceID)
		}
	}

	// Encode body
	if record != nil {
		msg.Value = []byte(codec.Encode(record))
	}

	return msg
}

// FromKafkaMessage parses a Kafka message into envelope and record
func FromKafkaMessage(msg *KafkaMessage) (*envelope.Envelope, *core.Record, error) {
	if msg == nil {
		return nil, nil, ErrMissingBody
	}

	// Parse headers into envelope
	env := envelope.FromHeaders(msg.Headers)

	// Parse value
	var record *core.Record
	if len(msg.Value) > 0 {
		r, err := codec.Parse(string(msg.Value))
		if err != nil {
			return env, nil, err
		}
		record = r
	}

	return env, record, nil
}

// GRPCMetadata represents gRPC metadata with LNMP data
type GRPCMetadata struct {
	Keys   []string
	Values []string
}

// ToGRPCMetadata converts envelope to gRPC metadata
func ToGRPCMetadata(env *envelope.Envelope) *GRPCMetadata {
	md := &GRPCMetadata{
		Keys:   make([]string, 0),
		Values: make([]string, 0),
	}

	if env == nil {
		return md
	}

	headers := env.ToHeaders()
	for k, v := range headers {
		// gRPC binary headers need -bin suffix and base64 encoding
		md.Keys = append(md.Keys, strings.ToLower(k))
		md.Values = append(md.Values, v)
	}

	return md
}

// FromGRPCMetadata parses gRPC metadata into envelope
func FromGRPCMetadata(md *GRPCMetadata) *envelope.Envelope {
	if md == nil || len(md.Keys) == 0 {
		return envelope.Wrap(nil)
	}

	headers := make(map[string]string)
	for i, k := range md.Keys {
		if i < len(md.Values) {
			headers[k] = md.Values[i]
		}
	}

	return envelope.FromHeaders(headers)
}

// EncodeBinaryForTransport encodes record as base64 binary for transport
func EncodeBinaryForTransport(record *core.Record) (string, error) {
	if record == nil {
		return "", nil
	}

	// For now, encode as text and base64
	// TODO: Implement proper binary encoding
	text := codec.Encode(record)
	return base64.StdEncoding.EncodeToString([]byte(text)), nil
}

// DecodeBinaryFromTransport decodes base64 binary from transport
func DecodeBinaryFromTransport(encoded string) (*core.Record, error) {
	if encoded == "" {
		return nil, nil
	}

	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}

	return codec.Parse(string(decoded))
}
