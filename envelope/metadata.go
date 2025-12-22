// Package envelope - Extended metadata for envelopes
package envelope

import (
	"encoding/binary"
	"errors"
	"time"
)

// MetadataKey represents standard metadata keys
type MetadataKey string

const (
	MetaTraceID     MetadataKey = "trace_id"
	MetaSpanID      MetadataKey = "span_id"
	MetaContentType MetadataKey = "content_type"
	MetaEncoding    MetadataKey = "encoding"
	MetaSource      MetadataKey = "source"
	MetaTarget      MetadataKey = "target"
	MetaTimestamp   MetadataKey = "timestamp"
	MetaVersion     MetadataKey = "version"
	MetaChecksum    MetadataKey = "checksum"
)

// ExtendedMetadata provides rich metadata handling
type ExtendedMetadata struct {
	data map[MetadataKey]string
}

// NewExtendedMetadata creates empty metadata
func NewExtendedMetadata() *ExtendedMetadata {
	return &ExtendedMetadata{
		data: make(map[MetadataKey]string),
	}
}

// Set sets a metadata value
func (m *ExtendedMetadata) Set(key MetadataKey, value string) {
	m.data[key] = value
}

// Get returns a metadata value
func (m *ExtendedMetadata) Get(key MetadataKey) (string, bool) {
	v, ok := m.data[key]
	return v, ok
}

// Delete removes a metadata key
func (m *ExtendedMetadata) Delete(key MetadataKey) {
	delete(m.data, key)
}

// ToMap returns all metadata as string map
func (m *ExtendedMetadata) ToMap() map[string]string {
	result := make(map[string]string)
	for k, v := range m.data {
		result[string(k)] = v
	}
	return result
}

// FromMap loads metadata from string map
func (m *ExtendedMetadata) FromMap(data map[string]string) {
	for k, v := range data {
		m.data[MetadataKey(k)] = v
	}
}

// EncodeBinary encodes metadata to binary format
func (m *ExtendedMetadata) EncodeBinary() []byte {
	if len(m.data) == 0 {
		return []byte{0}
	}

	// Simple format: count + (keylen + key + vallen + val)*
	result := make([]byte, 0, 256)
	result = append(result, byte(len(m.data)))

	for k, v := range m.data {
		key := string(k)
		result = append(result, byte(len(key)))
		result = append(result, []byte(key)...)
		result = append(result, byte(len(v)))
		result = append(result, []byte(v)...)
	}

	return result
}

// DecodeBinaryMetadata decodes metadata from binary format
func DecodeBinaryMetadata(data []byte) (*ExtendedMetadata, error) {
	if len(data) == 0 {
		return NewExtendedMetadata(), nil
	}

	m := NewExtendedMetadata()
	count := int(data[0])
	pos := 1

	for i := 0; i < count && pos < len(data); i++ {
		keyLen := int(data[pos])
		pos++
		if pos+keyLen > len(data) {
			break
		}
		key := string(data[pos : pos+keyLen])
		pos += keyLen

		if pos >= len(data) {
			break
		}
		valLen := int(data[pos])
		pos++
		if pos+valLen > len(data) {
			break
		}
		val := string(data[pos : pos+valLen])
		pos += valLen

		m.data[MetadataKey(key)] = val
	}

	return m, nil
}

// EnvelopeBinaryCodec handles binary envelope encoding
type EnvelopeBinaryCodec struct {
	Version byte
}

// ErrTruncatedEnvelope indicates data too short
var ErrTruncatedEnvelope = errors.New("truncated envelope data")

// NewEnvelopeBinaryCodec creates codec
func NewEnvelopeBinaryCodec() *EnvelopeBinaryCodec {
	return &EnvelopeBinaryCodec{Version: 0x05}
}

// Encode encodes envelope to binary
func (c *EnvelopeBinaryCodec) Encode(env *Envelope) []byte {
	buf := make([]byte, 0, 128)

	// Version
	buf = append(buf, c.Version)

	// Timestamp (8 bytes)
	ts := make([]byte, 8)
	binary.LittleEndian.PutUint64(ts, uint64(env.CreatedAt))
	buf = append(buf, ts...)

	// Source length + data
	source := env.Source
	buf = append(buf, byte(len(source)))
	buf = append(buf, []byte(source)...)

	// TraceID length + data
	traceID := env.TraceID
	buf = append(buf, byte(len(traceID)))
	buf = append(buf, []byte(traceID)...)

	// SpanID length + data
	spanID := env.SpanID
	buf = append(buf, byte(len(spanID)))
	buf = append(buf, []byte(spanID)...)

	return buf
}

// Decode decodes envelope from binary
func (c *EnvelopeBinaryCodec) Decode(data []byte) (*Envelope, error) {
	if len(data) < 10 {
		return nil, ErrTruncatedEnvelope
	}

	env := &Envelope{}
	pos := 0

	// Version
	_ = data[pos]
	pos++

	// Timestamp
	env.CreatedAt = int64(binary.LittleEndian.Uint64(data[pos:]))
	pos += 8

	// Source
	if pos >= len(data) {
		return env, nil
	}
	sourceLen := int(data[pos])
	pos++
	if pos+sourceLen > len(data) {
		return env, nil
	}
	env.Source = string(data[pos : pos+sourceLen])
	pos += sourceLen

	// TraceID
	if pos >= len(data) {
		return env, nil
	}
	traceLen := int(data[pos])
	pos++
	if pos+traceLen > len(data) {
		return env, nil
	}
	env.TraceID = string(data[pos : pos+traceLen])
	pos += traceLen

	// SpanID
	if pos < len(data) {
		spanLen := int(data[pos])
		pos++
		if pos+spanLen <= len(data) {
			env.SpanID = string(data[pos : pos+spanLen])
		}
	}

	return env, nil
}

// WithTimestamp adds current timestamp
func (env *Envelope) WithTimestamp() *Envelope {
	env.CreatedAt = time.Now().UnixMilli()
	return env
}
