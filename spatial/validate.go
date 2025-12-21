// Package spatial - Validation helpers (matches validate.rs)
package spatial

import "math"

// ValidatePosition checks position bounds
func ValidatePosition(p Position3D, bounds BoundingBox) *SpatialError {
	if p.X < bounds.MinX || p.X > bounds.MaxX ||
		p.Y < bounds.MinY || p.Y > bounds.MaxY ||
		p.Z < bounds.MinZ || p.Z > bounds.MaxZ {
		return NewOutOfBoundsError(float64(p.X), float64(bounds.MinX), float64(bounds.MaxX))
	}
	return nil
}

// ValidateQuaternion checks quaternion normalization
func ValidateQuaternion(q Quaternion) *SpatialError {
	len := q.W*q.W + q.X*q.X + q.Y*q.Y + q.Z*q.Z
	if len < 0.99 || len > 1.01 {
		return NewInvalidQuaternionError()
	}
	return nil
}

// ValidateBoundingBox checks bounding box validity
func ValidateBoundingBox(b BoundingBox) *SpatialError {
	if b.MinX > b.MaxX || b.MinY > b.MaxY || b.MinZ > b.MaxZ {
		return &SpatialError{
			Type:    ErrInvalidBounds,
			Message: "min > max in bounding box",
		}
	}
	return nil
}

// ValidateRotation checks rotation ranges
func ValidateRotation(r Rotation) *SpatialError {
	// Check for NaN or Inf
	if math.IsNaN(float64(r.Pitch)) || math.IsInf(float64(r.Pitch), 0) ||
		math.IsNaN(float64(r.Yaw)) || math.IsInf(float64(r.Yaw), 0) ||
		math.IsNaN(float64(r.Roll)) || math.IsInf(float64(r.Roll), 0) {
		return NewInvalidFormatError("rotation contains NaN or Inf")
	}
	return nil
}

// ValidateVelocity checks velocity reasonableness
func ValidateVelocity(v Velocity, maxSpeed float32) *SpatialError {
	speed := float32(math.Sqrt(float64(v.VX*v.VX + v.VY*v.VY + v.VZ*v.VZ)))
	if speed > maxSpeed {
		return NewOutOfBoundsError(float64(speed), 0, float64(maxSpeed))
	}
	return nil
}

// IsFinite checks if all components are finite
func IsFinite(p Position3D) bool {
	return !math.IsNaN(float64(p.X)) && !math.IsInf(float64(p.X), 0) &&
		!math.IsNaN(float64(p.Y)) && !math.IsInf(float64(p.Y), 0) &&
		!math.IsNaN(float64(p.Z)) && !math.IsInf(float64(p.Z), 0)
}

// ClampPosition clamps position to bounds
func ClampPosition(p Position3D, bounds BoundingBox) Position3D {
	return Position3D{
		X: clamp(p.X, bounds.MinX, bounds.MaxX),
		Y: clamp(p.Y, bounds.MinY, bounds.MaxY),
		Z: clamp(p.Z, bounds.MinZ, bounds.MaxZ),
	}
}

func clamp(v, min, max float32) float32 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
