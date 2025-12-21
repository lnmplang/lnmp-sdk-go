// Package spatial - Binary encoding for spatial types
package spatial

import (
	"encoding/binary"
	"errors"
	"math"
)

// SpatialEncoder encodes spatial types to binary
type SpatialEncoder struct{}

// NewSpatialEncoder creates encoder
func NewSpatialEncoder() *SpatialEncoder {
	return &SpatialEncoder{}
}

// EncodePosition encodes Position3D to 12 bytes
func (e *SpatialEncoder) EncodePosition(p Position3D) []byte {
	buf := make([]byte, 12)
	binary.LittleEndian.PutUint32(buf[0:], math.Float32bits(p.X))
	binary.LittleEndian.PutUint32(buf[4:], math.Float32bits(p.Y))
	binary.LittleEndian.PutUint32(buf[8:], math.Float32bits(p.Z))
	return buf
}

// EncodeRotation encodes Rotation to 12 bytes
func (e *SpatialEncoder) EncodeRotation(r Rotation) []byte {
	buf := make([]byte, 12)
	binary.LittleEndian.PutUint32(buf[0:], math.Float32bits(r.Pitch))
	binary.LittleEndian.PutUint32(buf[4:], math.Float32bits(r.Yaw))
	binary.LittleEndian.PutUint32(buf[8:], math.Float32bits(r.Roll))
	return buf
}

// EncodeQuaternion encodes Quaternion to 16 bytes
func (e *SpatialEncoder) EncodeQuaternion(q Quaternion) []byte {
	buf := make([]byte, 16)
	binary.LittleEndian.PutUint32(buf[0:], math.Float32bits(q.W))
	binary.LittleEndian.PutUint32(buf[4:], math.Float32bits(q.X))
	binary.LittleEndian.PutUint32(buf[8:], math.Float32bits(q.Y))
	binary.LittleEndian.PutUint32(buf[12:], math.Float32bits(q.Z))
	return buf
}

// EncodeBoundingBox encodes BoundingBox to 24 bytes
func (e *SpatialEncoder) EncodeBoundingBox(b BoundingBox) []byte {
	buf := make([]byte, 24)
	binary.LittleEndian.PutUint32(buf[0:], math.Float32bits(b.MinX))
	binary.LittleEndian.PutUint32(buf[4:], math.Float32bits(b.MinY))
	binary.LittleEndian.PutUint32(buf[8:], math.Float32bits(b.MinZ))
	binary.LittleEndian.PutUint32(buf[12:], math.Float32bits(b.MaxX))
	binary.LittleEndian.PutUint32(buf[16:], math.Float32bits(b.MaxY))
	binary.LittleEndian.PutUint32(buf[20:], math.Float32bits(b.MaxZ))
	return buf
}

// SpatialDecoder decodes spatial types from binary
type SpatialDecoder struct{}

// NewSpatialDecoder creates decoder
func NewSpatialDecoder() *SpatialDecoder {
	return &SpatialDecoder{}
}

// DecodePosition decodes Position3D from 12 bytes
func (d *SpatialDecoder) DecodePosition(data []byte) (Position3D, error) {
	if len(data) < 12 {
		return Position3D{}, errors.New("insufficient data for Position3D")
	}
	return Position3D{
		X: math.Float32frombits(binary.LittleEndian.Uint32(data[0:])),
		Y: math.Float32frombits(binary.LittleEndian.Uint32(data[4:])),
		Z: math.Float32frombits(binary.LittleEndian.Uint32(data[8:])),
	}, nil
}

// DecodeRotation decodes Rotation from 12 bytes
func (d *SpatialDecoder) DecodeRotation(data []byte) (Rotation, error) {
	if len(data) < 12 {
		return Rotation{}, errors.New("insufficient data for Rotation")
	}
	return Rotation{
		Pitch: math.Float32frombits(binary.LittleEndian.Uint32(data[0:])),
		Yaw:   math.Float32frombits(binary.LittleEndian.Uint32(data[4:])),
		Roll:  math.Float32frombits(binary.LittleEndian.Uint32(data[8:])),
	}, nil
}

// DecodeQuaternion decodes Quaternion from 16 bytes
func (d *SpatialDecoder) DecodeQuaternion(data []byte) (Quaternion, error) {
	if len(data) < 16 {
		return Quaternion{}, errors.New("insufficient data for Quaternion")
	}
	return Quaternion{
		W: math.Float32frombits(binary.LittleEndian.Uint32(data[0:])),
		X: math.Float32frombits(binary.LittleEndian.Uint32(data[4:])),
		Y: math.Float32frombits(binary.LittleEndian.Uint32(data[8:])),
		Z: math.Float32frombits(binary.LittleEndian.Uint32(data[12:])),
	}, nil
}

// DecodeBoundingBox decodes BoundingBox from 24 bytes
func (d *SpatialDecoder) DecodeBoundingBox(data []byte) (BoundingBox, error) {
	if len(data) < 24 {
		return BoundingBox{}, errors.New("insufficient data for BoundingBox")
	}
	return BoundingBox{
		MinX: math.Float32frombits(binary.LittleEndian.Uint32(data[0:])),
		MinY: math.Float32frombits(binary.LittleEndian.Uint32(data[4:])),
		MinZ: math.Float32frombits(binary.LittleEndian.Uint32(data[8:])),
		MaxX: math.Float32frombits(binary.LittleEndian.Uint32(data[12:])),
		MaxY: math.Float32frombits(binary.LittleEndian.Uint32(data[16:])),
		MaxZ: math.Float32frombits(binary.LittleEndian.Uint32(data[20:])),
	}, nil
}
