// Package envelope - TLV Binary codec (matches binary_codec.rs)
package envelope

import (
	"encoding/binary"
	"io"
)

// TLV type codes for envelope metadata
const (
	TlvTimestamp byte = 0x10
	TlvSource    byte = 0x11
	TlvTraceID   byte = 0x12
	TlvSequence  byte = 0x13
	TlvLabels    byte = 0x14 // Reserved
)

// TlvEncoder encodes envelope metadata to TLV binary format
type TlvEncoder struct{}

// NewTlvEncoder creates a new TLV encoder
func NewTlvEncoder() *TlvEncoder {
	return &TlvEncoder{}
}

// EncodeEnvelope encodes Envelope to TLV binary format
// Entries are written in canonical order: Source, TraceID
func (e *TlvEncoder) EncodeEnvelope(env *Envelope) ([]byte, error) {
	if env == nil {
		return []byte{}, nil
	}

	buf := make([]byte, 0, 256)

	// Canonical order: source, trace_id, span_id
	if env.Source != "" {
		buf = e.writeString(buf, TlvSource, env.Source)
	}

	if env.TraceID != "" {
		buf = e.writeString(buf, TlvTraceID, env.TraceID)
	}

	return buf, nil
}

// EncodeMetadata encodes ExtendedMetadata to TLV binary format
func (e *TlvEncoder) EncodeMetadata(meta *ExtendedMetadata) ([]byte, error) {
	if meta == nil {
		return []byte{}, nil
	}

	buf := make([]byte, 0, 256)

	// Canonical order: timestamp, source, trace_id
	if ts, ok := meta.Get(MetaTimestamp); ok && ts != "" {
		buf = e.writeString(buf, TlvTimestamp, ts)
	}

	if source, ok := meta.Get(MetaSource); ok && source != "" {
		buf = e.writeString(buf, TlvSource, source)
	}

	if traceID, ok := meta.Get(MetaTraceID); ok && traceID != "" {
		buf = e.writeString(buf, TlvTraceID, traceID)
	}

	return buf, nil
}

func (e *TlvEncoder) writeString(buf []byte, tlvType byte, value string) []byte {
	data := []byte(value)
	length := uint16(len(data))

	buf = append(buf, tlvType)
	buf = append(buf, byte(length>>8), byte(length&0xFF)) // Big-endian length
	buf = append(buf, data...)
	return buf
}

func (e *TlvEncoder) writeU64(buf []byte, tlvType byte, value uint64) []byte {
	buf = append(buf, tlvType)
	buf = append(buf, 0, 8) // Length = 8 bytes (big-endian)

	valBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(valBytes, value)
	buf = append(buf, valBytes...)
	return buf
}

// TlvDecoder decodes TLV binary format to envelope metadata
type TlvDecoder struct{}

// NewTlvDecoder creates a new TLV decoder
func NewTlvDecoder() *TlvDecoder {
	return &TlvDecoder{}
}

// DecodeToMetadata decodes TLV binary data to ExtendedMetadata
func (d *TlvDecoder) DecodeToMetadata(data []byte) (*ExtendedMetadata, error) {
	meta := NewExtendedMetadata()
	pos := 0
	var lastType byte = 0

	for pos < len(data) {
		if pos+3 > len(data) {
			return meta, NewUnexpectedEofError(pos)
		}

		tlvType := data[pos]
		length := binary.BigEndian.Uint16(data[pos+1 : pos+3])
		pos += 3

		// Check canonical ordering
		if tlvType <= lastType && lastType != 0 {
			return meta, NewNonCanonicalOrderError(tlvType, lastType)
		}
		lastType = tlvType

		if pos+int(length) > len(data) {
			return meta, NewUnexpectedEofError(pos)
		}

		value := string(data[pos : pos+int(length)])
		pos += int(length)

		switch tlvType {
		case TlvTimestamp:
			meta.Set(MetaTimestamp, value)
		case TlvSource:
			meta.Set(MetaSource, value)
		case TlvTraceID:
			meta.Set(MetaTraceID, value)
		case TlvSequence:
			// Skip sequence for now
		default:
			// Unknown type - skip gracefully
		}
	}

	return meta, nil
}

// DecodeToEnvelope decodes TLV binary data to Envelope
func (d *TlvDecoder) DecodeToEnvelope(data []byte) (*Envelope, error) {
	meta, err := d.DecodeToMetadata(data)
	if err != nil {
		return nil, err
	}

	env := &Envelope{}
	if source, ok := meta.Get(MetaSource); ok {
		env.Source = source
	}
	if traceID, ok := meta.Get(MetaTraceID); ok {
		env.TraceID = traceID
	}

	return env, nil
}

// TlvStreamEncoder writes TLV entries to a stream
type TlvStreamEncoder struct {
	writer io.Writer
}

// NewTlvStreamEncoder creates a stream encoder
func NewTlvStreamEncoder(w io.Writer) *TlvStreamEncoder {
	return &TlvStreamEncoder{writer: w}
}

// WriteString writes a string TLV entry
func (e *TlvStreamEncoder) WriteString(tlvType byte, value string) error {
	data := []byte(value)
	length := uint16(len(data))

	if _, err := e.writer.Write([]byte{tlvType}); err != nil {
		return err
	}

	lengthBytes := []byte{byte(length >> 8), byte(length & 0xFF)}
	if _, err := e.writer.Write(lengthBytes); err != nil {
		return err
	}

	if _, err := e.writer.Write(data); err != nil {
		return err
	}

	return nil
}

// WriteU64 writes a u64 TLV entry
func (e *TlvStreamEncoder) WriteU64(tlvType byte, value uint64) error {
	if _, err := e.writer.Write([]byte{tlvType}); err != nil {
		return err
	}

	if _, err := e.writer.Write([]byte{0, 8}); err != nil {
		return err
	}

	valBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(valBytes, value)
	if _, err := e.writer.Write(valBytes); err != nil {
		return err
	}

	return nil
}

// TlvEntry represents a single TLV entry
type TlvEntry struct {
	Type   byte
	Length uint16
	Value  []byte
}

// TlvStreamDecoder reads TLV entries from a stream
type TlvStreamDecoder struct {
	reader io.Reader
}

// NewTlvStreamDecoder creates a stream decoder
func NewTlvStreamDecoder(r io.Reader) *TlvStreamDecoder {
	return &TlvStreamDecoder{reader: r}
}

// ReadNext reads the next TLV entry
func (d *TlvStreamDecoder) ReadNext() (*TlvEntry, error) {
	typeBuf := make([]byte, 1)
	if _, err := io.ReadFull(d.reader, typeBuf); err != nil {
		return nil, err
	}

	lenBuf := make([]byte, 2)
	if _, err := io.ReadFull(d.reader, lenBuf); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint16(lenBuf)

	value := make([]byte, length)
	if _, err := io.ReadFull(d.reader, value); err != nil {
		return nil, err
	}

	return &TlvEntry{
		Type:   typeBuf[0],
		Length: length,
		Value:  value,
	}, nil
}
