// Package spatial - Math utilities (matches math.rs)
package spatial

import "math"

// Vec3 is 3D vector for math operations
type Vec3 struct {
	X, Y, Z float32
}

// Add returns sum of vectors
func (v Vec3) Add(other Vec3) Vec3 {
	return Vec3{v.X + other.X, v.Y + other.Y, v.Z + other.Z}
}

// Sub returns difference of vectors
func (v Vec3) Sub(other Vec3) Vec3 {
	return Vec3{v.X - other.X, v.Y - other.Y, v.Z - other.Z}
}

// Scale multiplies vector by scalar
func (v Vec3) Scale(s float32) Vec3 {
	return Vec3{v.X * s, v.Y * s, v.Z * s}
}

// Dot returns dot product
func (v Vec3) Dot(other Vec3) float32 {
	return v.X*other.X + v.Y*other.Y + v.Z*other.Z
}

// Cross returns cross product
func (v Vec3) Cross(other Vec3) Vec3 {
	return Vec3{
		v.Y*other.Z - v.Z*other.Y,
		v.Z*other.X - v.X*other.Z,
		v.X*other.Y - v.Y*other.X,
	}
}

// Length returns magnitude
func (v Vec3) Length() float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z)))
}

// Normalize returns unit vector
func (v Vec3) Normalize() Vec3 {
	len := v.Length()
	if len == 0 {
		return Vec3{}
	}
	return v.Scale(1 / len)
}

// DistanceTo returns distance to another point
func (v Vec3) DistanceTo(other Vec3) float32 {
	return v.Sub(other).Length()
}

// Lerp linear interpolates between vectors
func (v Vec3) Lerp(other Vec3, t float32) Vec3 {
	return Vec3{
		v.X + (other.X-v.X)*t,
		v.Y + (other.Y-v.Y)*t,
		v.Z + (other.Z-v.Z)*t,
	}
}

// PositionToVec3 converts Position3D to Vec3
func PositionToVec3(p Position3D) Vec3 {
	return Vec3{p.X, p.Y, p.Z}
}

// Vec3ToPosition converts Vec3 to Position3D
func Vec3ToPosition(v Vec3) Position3D {
	return Position3D{X: v.X, Y: v.Y, Z: v.Z}
}

// QuaternionMultiply multiplies quaternions
func QuaternionMultiply(a, b Quaternion) Quaternion {
	return Quaternion{
		W: a.W*b.W - a.X*b.X - a.Y*b.Y - a.Z*b.Z,
		X: a.W*b.X + a.X*b.W + a.Y*b.Z - a.Z*b.Y,
		Y: a.W*b.Y - a.X*b.Z + a.Y*b.W + a.Z*b.X,
		Z: a.W*b.Z + a.X*b.Y - a.Y*b.X + a.Z*b.W,
	}
}

// QuaternionNormalize normalizes quaternion
func QuaternionNormalize(q Quaternion) Quaternion {
	len := float32(math.Sqrt(float64(q.W*q.W + q.X*q.X + q.Y*q.Y + q.Z*q.Z)))
	if len == 0 {
		return Quaternion{W: 1}
	}
	return Quaternion{
		W: q.W / len,
		X: q.X / len,
		Y: q.Y / len,
		Z: q.Z / len,
	}
}

// QuaternionSlerp spherical interpolation
func QuaternionSlerp(a, b Quaternion, t float32) Quaternion {
	// Dot product
	dot := a.W*b.W + a.X*b.X + a.Y*b.Y + a.Z*b.Z

	// If negative, negate one quaternion
	if dot < 0 {
		b = Quaternion{-b.W, -b.X, -b.Y, -b.Z}
		dot = -dot
	}

	// If nearly equal, use lerp
	if dot > 0.9995 {
		return QuaternionNormalize(Quaternion{
			W: a.W + (b.W-a.W)*t,
			X: a.X + (b.X-a.X)*t,
			Y: a.Y + (b.Y-a.Y)*t,
			Z: a.Z + (b.Z-a.Z)*t,
		})
	}

	theta := float32(math.Acos(float64(dot)))
	sinTheta := float32(math.Sin(float64(theta)))
	ratioA := float32(math.Sin(float64((1-t)*theta))) / sinTheta
	ratioB := float32(math.Sin(float64(t*theta))) / sinTheta

	return Quaternion{
		W: a.W*ratioA + b.W*ratioB,
		X: a.X*ratioA + b.X*ratioB,
		Y: a.Y*ratioA + b.Y*ratioB,
		Z: a.Z*ratioA + b.Z*ratioB,
	}
}

// EulerToQuaternion converts euler angles to quaternion
func EulerToQuaternion(r Rotation) Quaternion {
	cy := float32(math.Cos(float64(r.Yaw * 0.5)))
	sy := float32(math.Sin(float64(r.Yaw * 0.5)))
	cp := float32(math.Cos(float64(r.Pitch * 0.5)))
	sp := float32(math.Sin(float64(r.Pitch * 0.5)))
	cr := float32(math.Cos(float64(r.Roll * 0.5)))
	sr := float32(math.Sin(float64(r.Roll * 0.5)))

	return Quaternion{
		W: cr*cp*cy + sr*sp*sy,
		X: sr*cp*cy - cr*sp*sy,
		Y: cr*sp*cy + sr*cp*sy,
		Z: cr*cp*sy - sr*sp*cy,
	}
}
