// Package spatial - Decoder for binary spatial data (matches decoder.rs)
package spatial

import (
	"encoding/binary"
	"errors"
	"math"
)

// Decoder decodes spatial types from binary
type Decoder struct {
	data   []byte
	offset int
}

// NewDecoder creates decoder from bytes
func NewDecoder(data []byte) *Decoder {
	return &Decoder{data: data, offset: 0}
}

// DecodePosition3D decodes 3D position
func (d *Decoder) DecodePosition3D() (Position3D, error) {
	if d.remaining() < 12 {
		return Position3D{}, errors.New("insufficient data for Position3D")
	}
	p := Position3D{
		X: d.readFloat32(),
		Y: d.readFloat32(),
		Z: d.readFloat32(),
	}
	return p, nil
}

// DecodeRotation decodes rotation
func (d *Decoder) DecodeRotation() (Rotation, error) {
	if d.remaining() < 12 {
		return Rotation{}, errors.New("insufficient data for Rotation")
	}
	r := Rotation{
		Pitch: d.readFloat32(),
		Yaw:   d.readFloat32(),
		Roll:  d.readFloat32(),
	}
	return r, nil
}

// DecodeQuaternion decodes quaternion
func (d *Decoder) DecodeQuaternion() (Quaternion, error) {
	if d.remaining() < 16 {
		return Quaternion{}, errors.New("insufficient data for Quaternion")
	}
	q := Quaternion{
		W: d.readFloat32(),
		X: d.readFloat32(),
		Y: d.readFloat32(),
		Z: d.readFloat32(),
	}
	return q, nil
}

// DecodeBoundingBox decodes bounding box
func (d *Decoder) DecodeBoundingBox() (BoundingBox, error) {
	if d.remaining() < 24 {
		return BoundingBox{}, errors.New("insufficient data for BoundingBox")
	}
	b := BoundingBox{
		MinX: d.readFloat32(),
		MinY: d.readFloat32(),
		MinZ: d.readFloat32(),
		MaxX: d.readFloat32(),
		MaxY: d.readFloat32(),
		MaxZ: d.readFloat32(),
	}
	return b, nil
}

// DecodeVelocity decodes velocity
func (d *Decoder) DecodeVelocity() (Velocity, error) {
	if d.remaining() < 12 {
		return Velocity{}, errors.New("insufficient data for Velocity")
	}
	v := Velocity{
		VX: d.readFloat32(),
		VY: d.readFloat32(),
		VZ: d.readFloat32(),
	}
	return v, nil
}

// DecodeSpatialState decodes complete spatial state
func (d *Decoder) DecodeSpatialState() (*SpatialState, error) {
	flags := d.readUint8()
	state := &SpatialState{}

	if flags&0x01 != 0 {
		pos, err := d.DecodePosition3D()
		if err != nil {
			return nil, err
		}
		state.Position = &pos
	}
	if flags&0x02 != 0 {
		rot, err := d.DecodeRotation()
		if err != nil {
			return nil, err
		}
		state.Rotation = &rot
	}
	if flags&0x04 != 0 {
		vel, err := d.DecodeVelocity()
		if err != nil {
			return nil, err
		}
		state.Velocity = &vel
	}

	return state, nil
}

func (d *Decoder) remaining() int {
	return len(d.data) - d.offset
}

func (d *Decoder) readFloat32() float32 {
	bits := binary.LittleEndian.Uint32(d.data[d.offset:])
	d.offset += 4
	return math.Float32frombits(bits)
}

func (d *Decoder) readUint8() uint8 {
	v := d.data[d.offset]
	d.offset++
	return v
}

// Encoder encodes spatial types to binary
type Encoder struct {
	buf []byte
}

// NewEncoder creates new encoder
func NewEncoder() *Encoder {
	return &Encoder{buf: make([]byte, 0, 256)}
}

// EncodePosition3D encodes position
func (e *Encoder) EncodePosition3D(p Position3D) {
	e.writeFloat32(p.X)
	e.writeFloat32(p.Y)
	e.writeFloat32(p.Z)
}

// EncodeRotation encodes rotation
func (e *Encoder) EncodeRotation(r Rotation) {
	e.writeFloat32(r.Pitch)
	e.writeFloat32(r.Yaw)
	e.writeFloat32(r.Roll)
}

// EncodeQuaternion encodes quaternion
func (e *Encoder) EncodeQuaternion(q Quaternion) {
	e.writeFloat32(q.W)
	e.writeFloat32(q.X)
	e.writeFloat32(q.Y)
	e.writeFloat32(q.Z)
}

// EncodeSpatialState encodes spatial state
func (e *Encoder) EncodeSpatialState(s *SpatialState) {
	var flags uint8
	if s.Position != nil {
		flags |= 0x01
	}
	if s.Rotation != nil {
		flags |= 0x02
	}
	if s.Velocity != nil {
		flags |= 0x04
	}

	e.buf = append(e.buf, flags)

	if s.Position != nil {
		e.EncodePosition3D(*s.Position)
	}
	if s.Rotation != nil {
		e.EncodeRotation(*s.Rotation)
	}
	if s.Velocity != nil {
		e.writeFloat32(s.Velocity.VX)
		e.writeFloat32(s.Velocity.VY)
		e.writeFloat32(s.Velocity.VZ)
	}
}

// Bytes returns encoded bytes
func (e *Encoder) Bytes() []byte {
	return e.buf
}

// Reset clears the encoder
func (e *Encoder) Reset() {
	e.buf = e.buf[:0]
}

func (e *Encoder) writeFloat32(v float32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], math.Float32bits(v))
	e.buf = append(e.buf, b[:]...)
}
