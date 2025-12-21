// Package codec - Container parsing for .lnmp files (matches container.rs)
package codec

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

// ContainerFrame is a borrowed view over a .lnmp container
type ContainerFrame struct {
	Header   *core.ContainerHeader
	Metadata []byte
	Payload  []byte
}

// ContainerBuilder builds .lnmp containers
type ContainerBuilder struct {
	Header          *core.ContainerHeader
	Metadata        []byte
	StreamMeta      *StreamMetadata
	DeltaMeta       *DeltaMetadata
	ChecksumConfirm bool
}

// StreamMetadata for mode 0x03
type StreamMetadata struct {
	ChunkSize    uint32
	ChecksumType uint8
	Flags        uint8
}

// DeltaMetadata for mode 0x04
type DeltaMetadata struct {
	BaseSnapshot uint64
	Algorithm    uint8
	Compression  uint8
}

// ContainerBody typed view over payload
type ContainerBody int

const (
	BodyText ContainerBody = iota
	BodyBinary
	BodyStream
	BodyDelta
	BodyQuantumSafe
	BodyEmbedding
	BodySpatial
)

// ContainerFrameError for parsing errors
type ContainerFrameError struct {
	Type    string
	Message string
}

func (e *ContainerFrameError) Error() string {
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// NewContainerBuilder creates builder for given mode
func NewContainerBuilder(mode core.FileMode) *ContainerBuilder {
	return &ContainerBuilder{
		Header:          core.NewContainerHeader(mode),
		ChecksumConfirm: true,
	}
}

// WithFlags sets flags
func (b *ContainerBuilder) WithFlags(flags uint16) *ContainerBuilder {
	b.Header.Flags = flags
	return b
}

// WithMetadata sets metadata
func (b *ContainerBuilder) WithMetadata(metadata []byte) *ContainerBuilder {
	b.Metadata = metadata
	b.Header.MetadataLen = uint32(len(metadata))
	return b
}

// WithStreamMetadata sets stream metadata
func (b *ContainerBuilder) WithStreamMetadata(meta *StreamMetadata) *ContainerBuilder {
	b.Header.Mode = core.ModeStream
	b.StreamMeta = meta
	return b
}

// WithDeltaMetadata sets delta metadata
func (b *ContainerBuilder) WithDeltaMetadata(meta *DeltaMetadata) *ContainerBuilder {
	b.Header.Mode = core.ModeDelta
	b.DeltaMeta = meta
	return b
}

// WrapPayload wraps payload with header/metadata
func (b *ContainerBuilder) WrapPayload(payload []byte) ([]byte, error) {
	b.populateAutoMetadata()
	if err := b.validateMetadataRequirements(); err != nil {
		return nil, err
	}

	headerBytes := b.Header.Encode()
	result := make([]byte, 0, len(headerBytes)+len(b.Metadata)+len(payload))
	result = append(result, headerBytes...)
	result = append(result, b.Metadata...)
	result = append(result, payload...)
	return result, nil
}

// EncodeRecord encodes record and wraps in container
func (b *ContainerBuilder) EncodeRecord(record *core.Record) ([]byte, error) {
	var payload []byte
	var err error

	switch b.Header.Mode {
	case core.ModeText:
		encoder := NewEncoder()
		text := encoder.Encode(record)
		payload = []byte(text)
	case core.ModeBinary, core.ModeStream, core.ModeDelta:
		binEncoder := NewBinaryEncoder()
		payload, err = binEncoder.Encode(record)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported mode: %d", b.Header.Mode)
	}

	return b.WrapPayload(payload)
}

func (b *ContainerBuilder) populateAutoMetadata() {
	if b.StreamMeta != nil {
		buf := make([]byte, 6)
		binary.BigEndian.PutUint32(buf[0:4], b.StreamMeta.ChunkSize)
		buf[4] = b.StreamMeta.ChecksumType
		buf[5] = b.StreamMeta.Flags
		b.Metadata = buf
		b.Header.MetadataLen = 6
	} else if b.DeltaMeta != nil {
		buf := make([]byte, 10)
		binary.BigEndian.PutUint64(buf[0:8], b.DeltaMeta.BaseSnapshot)
		buf[8] = b.DeltaMeta.Algorithm
		buf[9] = b.DeltaMeta.Compression
		b.Metadata = buf
		b.Header.MetadataLen = 10
	}
}

func (b *ContainerBuilder) validateMetadataRequirements() error {
	metaLen := len(b.Metadata)
	switch b.Header.Mode {
	case core.ModeStream:
		if metaLen != 6 {
			return fmt.Errorf("stream mode requires 6 metadata bytes, got %d", metaLen)
		}
	case core.ModeDelta:
		if metaLen != 10 {
			return fmt.Errorf("delta mode requires 10 metadata bytes, got %d", metaLen)
		}
	}
	return nil
}

// ParseContainerFrame parses .lnmp container from bytes
func ParseContainerFrame(data []byte) (*ContainerFrame, error) {
	if len(data) < core.HeaderSize {
		return nil, errors.New("truncated header")
	}

	header, err := core.ParseHeader(data[:core.HeaderSize])
	if err != nil {
		return nil, err
	}

	metaLen := int(header.MetadataLen)
	available := len(data) - core.HeaderSize
	if available < metaLen {
		return nil, fmt.Errorf("truncated metadata: expected %d, available %d", metaLen, available)
	}

	metaStart := core.HeaderSize
	metaEnd := metaStart + metaLen

	// Validate metadata requirements
	if err := validateMetadataRequirements(header.Mode, metaLen); err != nil {
		return nil, err
	}

	return &ContainerFrame{
		Header:   header,
		Metadata: data[metaStart:metaEnd],
		Payload:  data[metaEnd:],
	}, nil
}

func validateMetadataRequirements(mode core.FileMode, metaLen int) error {
	switch mode {
	case core.ModeStream:
		if metaLen != 6 {
			return fmt.Errorf("stream mode requires 6 metadata bytes, got %d", metaLen)
		}
	case core.ModeDelta:
		if metaLen != 10 {
			return fmt.Errorf("delta mode requires 10 metadata bytes, got %d", metaLen)
		}
	}
	return nil
}

// Body returns typed view
func (f *ContainerFrame) Body() ContainerBody {
	switch f.Header.Mode {
	case core.ModeText:
		return BodyText
	case core.ModeBinary:
		return BodyBinary
	case core.ModeStream:
		return BodyStream
	case core.ModeDelta:
		return BodyDelta
	case core.ModeEmbedding:
		return BodyEmbedding
	case core.ModeSpatial:
		return BodySpatial
	default:
		return BodyBinary
	}
}

// DecodeRecord decodes payload to record
func (f *ContainerFrame) DecodeRecord() (*core.Record, error) {
	switch f.Header.Mode {
	case core.ModeText:
		return Parse(string(f.Payload))
	case core.ModeBinary, core.ModeStream, core.ModeDelta:
		decoder := NewBinaryDecoder()
		return decoder.Decode(f.Payload)
	default:
		return nil, fmt.Errorf("unsupported mode: %d", f.Header.Mode)
	}
}

// StreamMetadataFrom parses stream metadata
func (f *ContainerFrame) StreamMetadataFrom() (*StreamMetadata, error) {
	if f.Header.Mode != core.ModeStream {
		return nil, errors.New("not stream mode")
	}
	return ParseStreamMetadata(f.Metadata)
}

// DeltaMetadataFrom parses delta metadata
func (f *ContainerFrame) DeltaMetadataFrom() (*DeltaMetadata, error) {
	if f.Header.Mode != core.ModeDelta {
		return nil, errors.New("not delta mode")
	}
	return ParseDeltaMetadata(f.Metadata)
}

// ParseStreamMetadata parses stream metadata bytes
func ParseStreamMetadata(data []byte) (*StreamMetadata, error) {
	if len(data) < 6 {
		return nil, fmt.Errorf("truncated stream metadata: need 6 bytes, got %d", len(data))
	}
	return &StreamMetadata{
		ChunkSize:    binary.BigEndian.Uint32(data[0:4]),
		ChecksumType: data[4],
		Flags:        data[5],
	}, nil
}

// ParseDeltaMetadata parses delta metadata bytes
func ParseDeltaMetadata(data []byte) (*DeltaMetadata, error) {
	if len(data) < 10 {
		return nil, fmt.Errorf("truncated delta metadata: need 10 bytes, got %d", len(data))
	}
	return &DeltaMetadata{
		BaseSnapshot: binary.BigEndian.Uint64(data[0:8]),
		Algorithm:    data[8],
		Compression:  data[9],
	}, nil
}
