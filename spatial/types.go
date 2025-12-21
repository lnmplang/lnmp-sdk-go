// Package spatial provides spatial types for positions, rotations, and transforms.
//
// This package corresponds to lnmp-spatial in Rust.
package spatial

import "math"

// SpatialType enum
type SpatialType uint8

const (
	TypePosition2D    SpatialType = 0x01
	TypePosition3D    SpatialType = 0x02
	TypeRotation      SpatialType = 0x03
	TypeVelocity      SpatialType = 0x04
	TypeAcceleration  SpatialType = 0x05
	TypeBoundingBox   SpatialType = 0x06
	TypeQuaternion    SpatialType = 0x07
	TypePath          SpatialType = 0x08
	TypeTransform     SpatialType = 0x09
	TypeSpatialState  SpatialType = 0x0A
	TypePositionDelta SpatialType = 0x0B
	TypeRotationDelta SpatialType = 0x0C
	TypeSpatialDelta  SpatialType = 0x0D
)

// Position2D represents a 2D position
type Position2D struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

// Position3D represents a 3D position
type Position3D struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
	Z float32 `json:"z"`
}

// Rotation represents Euler rotation (pitch, yaw, roll)
type Rotation struct {
	Pitch float32 `json:"pitch"`
	Yaw   float32 `json:"yaw"`
	Roll  float32 `json:"roll"`
}

// Velocity represents 3D velocity
type Velocity struct {
	VX float32 `json:"vx"`
	VY float32 `json:"vy"`
	VZ float32 `json:"vz"`
}

// Acceleration represents 3D acceleration
type Acceleration struct {
	AX float32 `json:"ax"`
	AY float32 `json:"ay"`
	AZ float32 `json:"az"`
}

// BoundingBox represents an axis-aligned bounding box
type BoundingBox struct {
	MinX float32 `json:"min_x"`
	MinY float32 `json:"min_y"`
	MinZ float32 `json:"min_z"`
	MaxX float32 `json:"max_x"`
	MaxY float32 `json:"max_y"`
	MaxZ float32 `json:"max_z"`
}

// Quaternion represents a rotation quaternion
type Quaternion struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
	Z float32 `json:"z"`
	W float32 `json:"w"`
}

// Path represents a sequence of 3D positions
type Path struct {
	Points []Position3D `json:"points"`
}

// Transform represents position + rotation + scale
type Transform struct {
	Position Position3D `json:"position"`
	Rotation Rotation   `json:"rotation"`
	Scale    Position3D `json:"scale"`
}

// SpatialState represents complete spatial state
type SpatialState struct {
	Position     *Position3D   `json:"position,omitempty"`
	Rotation     *Rotation     `json:"rotation,omitempty"`
	Velocity     *Velocity     `json:"velocity,omitempty"`
	Acceleration *Acceleration `json:"acceleration,omitempty"`
}

// PositionDelta represents position delta
type PositionDelta struct {
	DX float32 `json:"dx"`
	DY float32 `json:"dy"`
	DZ float32 `json:"dz"`
}

// RotationDelta represents rotation delta
type RotationDelta struct {
	DPitch float32 `json:"d_pitch"`
	DYaw   float32 `json:"d_yaw"`
	DRoll  float32 `json:"d_roll"`
}

// --- Helper methods ---

// NewPosition3D creates a new 3D position
func NewPosition3D(x, y, z float32) Position3D {
	return Position3D{X: x, Y: y, Z: z}
}

// NewRotation creates a new rotation
func NewRotation(pitch, yaw, roll float32) Rotation {
	return Rotation{Pitch: pitch, Yaw: yaw, Roll: roll}
}

// NewVelocity creates a new velocity
func NewVelocity(vx, vy, vz float32) Velocity {
	return Velocity{VX: vx, VY: vy, VZ: vz}
}

// NewQuaternion creates a quaternion
func NewQuaternion(x, y, z, w float32) Quaternion {
	return Quaternion{X: x, Y: y, Z: z, W: w}
}

// IdentityQuaternion returns identity quaternion
func IdentityQuaternion() Quaternion {
	return Quaternion{X: 0, Y: 0, Z: 0, W: 1}
}

// --- Position3D methods ---

// Add adds two positions
func (p Position3D) Add(other Position3D) Position3D {
	return Position3D{X: p.X + other.X, Y: p.Y + other.Y, Z: p.Z + other.Z}
}

// Sub subtracts positions
func (p Position3D) Sub(other Position3D) Position3D {
	return Position3D{X: p.X - other.X, Y: p.Y - other.Y, Z: p.Z - other.Z}
}

// Scale scales position
func (p Position3D) Scale(s float32) Position3D {
	return Position3D{X: p.X * s, Y: p.Y * s, Z: p.Z * s}
}

// Length returns vector length
func (p Position3D) Length() float32 {
	return float32(math.Sqrt(float64(p.X*p.X + p.Y*p.Y + p.Z*p.Z)))
}

// Distance returns distance to another position
func (p Position3D) Distance(other Position3D) float32 {
	return p.Sub(other).Length()
}

// Delta computes delta from base to this position
func (p Position3D) Delta(base Position3D) PositionDelta {
	return PositionDelta{
		DX: p.X - base.X,
		DY: p.Y - base.Y,
		DZ: p.Z - base.Z,
	}
}

// ApplyDelta applies delta to position
func (p Position3D) ApplyDelta(d PositionDelta) Position3D {
	return Position3D{
		X: p.X + d.DX,
		Y: p.Y + d.DY,
		Z: p.Z + d.DZ,
	}
}

// --- Rotation methods ---

// Delta computes delta from base rotation
func (r Rotation) Delta(base Rotation) RotationDelta {
	return RotationDelta{
		DPitch: r.Pitch - base.Pitch,
		DYaw:   r.Yaw - base.Yaw,
		DRoll:  r.Roll - base.Roll,
	}
}

// ApplyDelta applies delta to rotation
func (r Rotation) ApplyDelta(d RotationDelta) Rotation {
	return Rotation{
		Pitch: r.Pitch + d.DPitch,
		Yaw:   r.Yaw + d.DYaw,
		Roll:  r.Roll + d.DRoll,
	}
}

// --- Quaternion methods ---

// Normalize normalizes quaternion
func (q Quaternion) Normalize() Quaternion {
	mag := float32(math.Sqrt(float64(q.X*q.X + q.Y*q.Y + q.Z*q.Z + q.W*q.W)))
	if mag == 0 {
		return IdentityQuaternion()
	}
	return Quaternion{X: q.X / mag, Y: q.Y / mag, Z: q.Z / mag, W: q.W / mag}
}

// Multiply multiplies two quaternions
func (q Quaternion) Multiply(other Quaternion) Quaternion {
	return Quaternion{
		W: q.W*other.W - q.X*other.X - q.Y*other.Y - q.Z*other.Z,
		X: q.W*other.X + q.X*other.W + q.Y*other.Z - q.Z*other.Y,
		Y: q.W*other.Y - q.X*other.Z + q.Y*other.W + q.Z*other.X,
		Z: q.W*other.Z + q.X*other.Y - q.Y*other.X + q.Z*other.W,
	}
}

// --- BoundingBox methods ---

// Contains checks if point is inside box
func (b BoundingBox) Contains(p Position3D) bool {
	return p.X >= b.MinX && p.X <= b.MaxX &&
		p.Y >= b.MinY && p.Y <= b.MaxY &&
		p.Z >= b.MinZ && p.Z <= b.MaxZ
}

// Intersects checks if two boxes intersect
func (b BoundingBox) Intersects(other BoundingBox) bool {
	return b.MinX <= other.MaxX && b.MaxX >= other.MinX &&
		b.MinY <= other.MaxY && b.MaxY >= other.MinY &&
		b.MinZ <= other.MaxZ && b.MaxZ >= other.MinZ
}

// Center returns center of bounding box
func (b BoundingBox) Center() Position3D {
	return Position3D{
		X: (b.MinX + b.MaxX) / 2,
		Y: (b.MinY + b.MaxY) / 2,
		Z: (b.MinZ + b.MaxZ) / 2,
	}
}
