// Package spatial - Protocol constants (matches protocol.rs)
package spatial

// Protocol version
const (
	SpatialProtocolVersion = "0.5"
)

// Binary format tags
const (
	TagPosition3D   byte = 0x01
	TagRotation     byte = 0x02
	TagQuaternion   byte = 0x03
	TagVelocity     byte = 0x04
	TagBoundingBox  byte = 0x05
	TagTransform    byte = 0x06
	TagSpatialState byte = 0x07
)

// Precision modes
type PrecisionMode byte

const (
	PrecisionF32     PrecisionMode = 0x00
	PrecisionF16     PrecisionMode = 0x01
	PrecisionFixed16 PrecisionMode = 0x02
)

// Coordinate systems
type CoordinateSystem byte

const (
	CoordRightHandedYUp CoordinateSystem = 0x00
	CoordRightHandedZUp CoordinateSystem = 0x01
	CoordLeftHandedYUp  CoordinateSystem = 0x02
	CoordLeftHandedZUp  CoordinateSystem = 0x03
)

// SpatialHeader for binary spatial data
type SpatialHeader struct {
	Version    byte
	Precision  PrecisionMode
	Coordinate CoordinateSystem
	Flags      byte
}

// NewSpatialHeader creates default header
func NewSpatialHeader() *SpatialHeader {
	return &SpatialHeader{
		Version:    1,
		Precision:  PrecisionF32,
		Coordinate: CoordRightHandedYUp,
		Flags:      0,
	}
}

// WithPrecision sets precision mode
func (h *SpatialHeader) WithPrecision(p PrecisionMode) *SpatialHeader {
	h.Precision = p
	return h
}

// WithCoordinate sets coordinate system
func (h *SpatialHeader) WithCoordinate(c CoordinateSystem) *SpatialHeader {
	h.Coordinate = c
	return h
}

// Encode serializes header
func (h *SpatialHeader) Encode() []byte {
	return []byte{h.Version, byte(h.Precision), byte(h.Coordinate), h.Flags}
}

// ParseSpatialHeader parses header from bytes
func ParseSpatialHeader(data []byte) (*SpatialHeader, error) {
	if len(data) < 4 {
		return nil, NewTruncatedError(4, len(data))
	}
	return &SpatialHeader{
		Version:    data[0],
		Precision:  PrecisionMode(data[1]),
		Coordinate: CoordinateSystem(data[2]),
		Flags:      data[3],
	}, nil
}
