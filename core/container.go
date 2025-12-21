// Package core - LNMP container file format header
//
// The .lnmp container format wraps LNMP payloads with metadata.

package core

import (
	"encoding/binary"
	"errors"
)

// Container constants
var (
	// LnmpMagic is "LNMP" ASCII magic number
	LnmpMagic = [4]byte{'L', 'N', 'M', 'P'}

	// Container version
	ContainerVersion1 byte = 1

	// Header size: magic(4) + version(1) + mode(1) + flags(2) + metadata_len(4)
	HeaderSize = 12
)

// Container flags
const (
	FlagChecksumRequired uint16 = 0x0001
	FlagCompressed       uint16 = 0x0002
	FlagEncrypted        uint16 = 0x0004
	FlagQSig             uint16 = 0x0008
	FlagQKex             uint16 = 0x0010
	FlagExtMetaBlock     uint16 = 0x8000
)

// FileMode represents container payload type
type FileMode byte

const (
	ModeText        FileMode = 0x01
	ModeBinary      FileMode = 0x02
	ModeStream      FileMode = 0x03
	ModeDelta       FileMode = 0x04
	ModeQuantumSafe FileMode = 0x05
	ModeEmbedding   FileMode = 0x06
	ModeSpatial     FileMode = 0x07
)

// String returns mode name
func (m FileMode) String() string {
	switch m {
	case ModeText:
		return "text"
	case ModeBinary:
		return "binary"
	case ModeStream:
		return "stream"
	case ModeDelta:
		return "delta"
	case ModeQuantumSafe:
		return "quantum-safe"
	case ModeEmbedding:
		return "embedding"
	case ModeSpatial:
		return "spatial"
	default:
		return "unknown"
	}
}

// ContainerHeader represents .lnmp file header
type ContainerHeader struct {
	Version     byte
	Mode        FileMode
	Flags       uint16
	MetadataLen uint32
}

// NewContainerHeader creates header with defaults
func NewContainerHeader(mode FileMode) *ContainerHeader {
	return &ContainerHeader{
		Version:     ContainerVersion1,
		Mode:        mode,
		Flags:       0,
		MetadataLen: 0,
	}
}

// Container errors
var (
	ErrTruncatedHeader    = errors.New("LNMP header is truncated")
	ErrInvalidMagicNumber = errors.New("LNMP magic does not match")
	ErrUnsupportedVersion = errors.New("LNMP version not supported")
	ErrUnknownMode        = errors.New("LNMP mode not recognized")
)

// ParseHeader parses bytes into container header
func ParseHeader(data []byte) (*ContainerHeader, error) {
	if len(data) < HeaderSize {
		return nil, ErrTruncatedHeader
	}

	// Check magic
	if data[0] != 'L' || data[1] != 'N' || data[2] != 'M' || data[3] != 'P' {
		return nil, ErrInvalidMagicNumber
	}

	// Check version
	version := data[4]
	if version != ContainerVersion1 {
		return nil, ErrUnsupportedVersion
	}

	// Parse mode
	mode := FileMode(data[5])
	if mode < ModeText || mode > ModeSpatial {
		return nil, ErrUnknownMode
	}

	// Parse flags (big-endian)
	flags := binary.BigEndian.Uint16(data[6:8])

	// Parse metadata length (big-endian)
	metadataLen := binary.BigEndian.Uint32(data[8:12])

	return &ContainerHeader{
		Version:     version,
		Mode:        mode,
		Flags:       flags,
		MetadataLen: metadataLen,
	}, nil
}

// Encode serializes header to bytes
func (h *ContainerHeader) Encode() []byte {
	buf := make([]byte, HeaderSize)
	copy(buf[0:4], LnmpMagic[:])
	buf[4] = h.Version
	buf[5] = byte(h.Mode)
	binary.BigEndian.PutUint16(buf[6:8], h.Flags)
	binary.BigEndian.PutUint32(buf[8:12], h.MetadataLen)
	return buf
}

// HasFlag checks if flag is set
func (h *ContainerHeader) HasFlag(flag uint16) bool {
	return h.Flags&flag != 0
}

// SetFlag sets a flag
func (h *ContainerHeader) SetFlag(flag uint16) {
	h.Flags |= flag
}
