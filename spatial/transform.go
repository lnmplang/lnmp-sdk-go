// Package spatial - Transform matrix operations (extends existing Transform type)
package spatial

import "math"

// Matrix4x4 represents a 4x4 transformation matrix
type Matrix4x4 [16]float32

// IdentityMatrix returns identity matrix
func IdentityMatrix() Matrix4x4 {
	return Matrix4x4{
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 1, 0,
		0, 0, 0, 1,
	}
}

// TranslationMatrix creates a translation matrix
func TranslationMatrix(x, y, z float32) Matrix4x4 {
	return Matrix4x4{
		1, 0, 0, x,
		0, 1, 0, y,
		0, 0, 1, z,
		0, 0, 0, 1,
	}
}

// ScaleMatrix creates a scale matrix
func ScaleMatrix(x, y, z float32) Matrix4x4 {
	return Matrix4x4{
		x, 0, 0, 0,
		0, y, 0, 0,
		0, 0, z, 0,
		0, 0, 0, 1,
	}
}

// RotationXMatrix creates X-axis rotation matrix
func RotationXMatrix(radians float32) Matrix4x4 {
	c := float32(math.Cos(float64(radians)))
	s := float32(math.Sin(float64(radians)))
	return Matrix4x4{
		1, 0, 0, 0,
		0, c, -s, 0,
		0, s, c, 0,
		0, 0, 0, 1,
	}
}

// RotationYMatrix creates Y-axis rotation matrix
func RotationYMatrix(radians float32) Matrix4x4 {
	c := float32(math.Cos(float64(radians)))
	s := float32(math.Sin(float64(radians)))
	return Matrix4x4{
		c, 0, s, 0,
		0, 1, 0, 0,
		-s, 0, c, 0,
		0, 0, 0, 1,
	}
}

// RotationZMatrix creates Z-axis rotation matrix
func RotationZMatrix(radians float32) Matrix4x4 {
	c := float32(math.Cos(float64(radians)))
	s := float32(math.Sin(float64(radians)))
	return Matrix4x4{
		c, -s, 0, 0,
		s, c, 0, 0,
		0, 0, 1, 0,
		0, 0, 0, 1,
	}
}

// Multiply multiplies two matrices
func (m Matrix4x4) Multiply(other Matrix4x4) Matrix4x4 {
	var result Matrix4x4
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			var sum float32
			for k := 0; k < 4; k++ {
				sum += m[row*4+k] * other[k*4+col]
			}
			result[row*4+col] = sum
		}
	}
	return result
}

// TransformPoint applies matrix to point
func (m Matrix4x4) TransformPoint(p Position3D) Position3D {
	x := m[0]*p.X + m[1]*p.Y + m[2]*p.Z + m[3]
	y := m[4]*p.X + m[5]*p.Y + m[6]*p.Z + m[7]
	z := m[8]*p.X + m[9]*p.Y + m[10]*p.Z + m[11]
	return Position3D{X: x, Y: y, Z: z}
}

// TransformVector applies matrix to vector (ignores translation)
func (m Matrix4x4) TransformVector(v Position3D) Position3D {
	x := m[0]*v.X + m[1]*v.Y + m[2]*v.Z
	y := m[4]*v.X + m[5]*v.Y + m[6]*v.Z
	z := m[8]*v.X + m[9]*v.Y + m[10]*v.Z
	return Position3D{X: x, Y: y, Z: z}
}

// ToMatrix converts existing Transform to matrix
func (t Transform) ToMatrix() Matrix4x4 {
	s := ScaleMatrix(t.Scale.X, t.Scale.Y, t.Scale.Z)
	ry := RotationYMatrix(t.Rotation.Yaw * math.Pi / 180)
	rx := RotationXMatrix(t.Rotation.Pitch * math.Pi / 180)
	rz := RotationZMatrix(t.Rotation.Roll * math.Pi / 180)
	tr := TranslationMatrix(t.Position.X, t.Position.Y, t.Position.Z)

	return tr.Multiply(ry.Multiply(rx.Multiply(rz.Multiply(s))))
}

// Apply applies transform to point
func (t Transform) Apply(p Position3D) Position3D {
	return t.ToMatrix().TransformPoint(p)
}

// Interpolate linearly interpolates between transforms
func (t Transform) Interpolate(other Transform, alpha float32) Transform {
	return Transform{
		Position: Position3D{
			X: t.Position.X + (other.Position.X-t.Position.X)*alpha,
			Y: t.Position.Y + (other.Position.Y-t.Position.Y)*alpha,
			Z: t.Position.Z + (other.Position.Z-t.Position.Z)*alpha,
		},
		Rotation: Rotation{
			Pitch: t.Rotation.Pitch + (other.Rotation.Pitch-t.Rotation.Pitch)*alpha,
			Yaw:   t.Rotation.Yaw + (other.Rotation.Yaw-t.Rotation.Yaw)*alpha,
			Roll:  t.Rotation.Roll + (other.Rotation.Roll-t.Rotation.Roll)*alpha,
		},
		Scale: Position3D{
			X: t.Scale.X + (other.Scale.X-t.Scale.X)*alpha,
			Y: t.Scale.Y + (other.Scale.Y-t.Scale.Y)*alpha,
			Z: t.Scale.Z + (other.Scale.Z-t.Scale.Z)*alpha,
		},
	}
}

// NewTransformIdentity creates identity transform
func NewTransformIdentity() Transform {
	return Transform{
		Position: Position3D{0, 0, 0},
		Rotation: Rotation{0, 0, 0},
		Scale:    Position3D{1, 1, 1},
	}
}
