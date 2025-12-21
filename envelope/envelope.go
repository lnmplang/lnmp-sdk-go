// Package envelope provides metadata wrapper for LNMP records.
//
// This package corresponds to lnmp-envelope in Rust.
package envelope

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

// Envelope wraps a Record with operational metadata
type Envelope struct {
	Record    *core.Record      `json:"record"`
	Source    string            `json:"source,omitempty"`
	TraceID   string            `json:"trace_id,omitempty"`
	SpanID    string            `json:"span_id,omitempty"`
	CreatedAt int64             `json:"created_at,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
	Version   string            `json:"version,omitempty"`
}

// Option configures an Envelope
type Option func(*Envelope)

// WithSource sets the source identifier
func WithSource(source string) Option {
	return func(e *Envelope) { e.Source = source }
}

// WithTraceID sets the trace ID
func WithTraceID(traceID string) Option {
	return func(e *Envelope) { e.TraceID = traceID }
}

// WithSpanID sets the span ID
func WithSpanID(spanID string) Option {
	return func(e *Envelope) { e.SpanID = spanID }
}

// WithLabels sets the labels
func WithLabels(labels map[string]string) Option {
	return func(e *Envelope) { e.Labels = labels }
}

// WithVersion sets the protocol version
func WithVersion(version string) Option {
	return func(e *Envelope) { e.Version = version }
}

// Wrap creates an Envelope around a Record
func Wrap(record *core.Record, opts ...Option) *Envelope {
	env := &Envelope{
		Record:    record,
		CreatedAt: time.Now().UnixMilli(),
		Version:   "0.5",
		Labels:    make(map[string]string),
	}
	for _, opt := range opts {
		opt(env)
	}
	return env
}

// ToHeaders converts envelope metadata to HTTP headers
func (e *Envelope) ToHeaders() map[string]string {
	headers := make(map[string]string)

	if e.Source != "" {
		headers["X-LNMP-Source"] = e.Source
	}
	if e.TraceID != "" {
		headers["X-LNMP-Trace-ID"] = e.TraceID
		headers["traceparent"] = e.TraceID // W3C Trace Context
	}
	if e.SpanID != "" {
		headers["X-LNMP-Span-ID"] = e.SpanID
	}
	if e.CreatedAt > 0 {
		headers["X-LNMP-Created-At"] = strconv.FormatInt(e.CreatedAt, 10)
	}
	if e.Version != "" {
		headers["X-LNMP-Version"] = e.Version
	}

	// Labels
	for k, v := range e.Labels {
		headers[fmt.Sprintf("X-LNMP-Label-%s", k)] = v
	}

	headers["Content-Type"] = "application/x-lnmp"
	return headers
}

// FromHeaders creates an Envelope from HTTP headers
func FromHeaders(headers map[string]string) *Envelope {
	env := &Envelope{
		Labels: make(map[string]string),
	}

	for k, v := range headers {
		switch k {
		case "X-LNMP-Source":
			env.Source = v
		case "X-LNMP-Trace-ID":
			env.TraceID = v
		case "X-LNMP-Span-ID":
			env.SpanID = v
		case "X-LNMP-Created-At":
			if ts, err := strconv.ParseInt(v, 10, 64); err == nil {
				env.CreatedAt = ts
			}
		case "X-LNMP-Version":
			env.Version = v
		default:
			if strings.HasPrefix(k, "X-LNMP-Label-") {
				labelKey := strings.TrimPrefix(k, "X-LNMP-Label-")
				env.Labels[labelKey] = v
			}
		}
	}

	return env
}

// Builder provides a fluent API for building envelopes
type Builder struct {
	env *Envelope
}

// NewBuilder creates a new envelope builder
func NewBuilder(record *core.Record) *Builder {
	return &Builder{
		env: &Envelope{
			Record:    record,
			CreatedAt: time.Now().UnixMilli(),
			Version:   "0.5",
			Labels:    make(map[string]string),
		},
	}
}

// Source sets the source
func (b *Builder) Source(s string) *Builder {
	b.env.Source = s
	return b
}

// TraceID sets the trace ID
func (b *Builder) TraceID(id string) *Builder {
	b.env.TraceID = id
	return b
}

// SpanID sets the span ID
func (b *Builder) SpanID(id string) *Builder {
	b.env.SpanID = id
	return b
}

// Labels sets the labels
func (b *Builder) Labels(labels map[string]string) *Builder {
	b.env.Labels = labels
	return b
}

// Label adds a single label
func (b *Builder) Label(key, value string) *Builder {
	b.env.Labels[key] = value
	return b
}

// Build returns the constructed envelope
func (b *Builder) Build() *Envelope {
	return b.env
}
