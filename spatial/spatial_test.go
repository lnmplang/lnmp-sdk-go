package spatial

import (
	"math"
	"testing"
)

func TestVec3Operations(t *testing.T) {
	t.Run("Add", func(t *testing.T) {
		v1 := Vec3{1, 2, 3}
		v2 := Vec3{4, 5, 6}
		result := v1.Add(v2)
		if result.X != 5 || result.Y != 7 || result.Z != 9 {
			t.Errorf("Add failed: %v", result)
		}
	})

	t.Run("Sub", func(t *testing.T) {
		v1 := Vec3{5, 7, 9}
		v2 := Vec3{1, 2, 3}
		result := v1.Sub(v2)
		if result.X != 4 || result.Y != 5 || result.Z != 6 {
			t.Errorf("Sub failed: %v", result)
		}
	})

	t.Run("Scale", func(t *testing.T) {
		v := Vec3{1, 2, 3}
		result := v.Scale(2)
		if result.X != 2 || result.Y != 4 || result.Z != 6 {
			t.Errorf("Scale failed: %v", result)
		}
	})

	t.Run("Dot", func(t *testing.T) {
		v1 := Vec3{1, 2, 3}
		v2 := Vec3{4, 5, 6}
		result := v1.Dot(v2)
		expected := float32(1*4 + 2*5 + 3*6)
		if result != expected {
			t.Errorf("Dot = %v, want %v", result, expected)
		}
	})

	t.Run("Cross", func(t *testing.T) {
		v1 := Vec3{1, 0, 0}
		v2 := Vec3{0, 1, 0}
		result := v1.Cross(v2)
		if result.X != 0 || result.Y != 0 || result.Z != 1 {
			t.Errorf("Cross failed: %v", result)
		}
	})

	t.Run("Length", func(t *testing.T) {
		v := Vec3{3, 4, 0}
		if v.Length() != 5 {
			t.Errorf("Length = %v, want 5", v.Length())
		}
	})

	t.Run("Normalize", func(t *testing.T) {
		v := Vec3{3, 0, 0}
		n := v.Normalize()
		if n.X != 1 || n.Y != 0 || n.Z != 0 {
			t.Errorf("Normalize failed: %v", n)
		}
	})

	t.Run("Lerp", func(t *testing.T) {
		v1 := Vec3{0, 0, 0}
		v2 := Vec3{10, 10, 10}
		result := v1.Lerp(v2, 0.5)
		if result.X != 5 || result.Y != 5 || result.Z != 5 {
			t.Errorf("Lerp failed: %v", result)
		}
	})
}

func TestQuaternionOperations(t *testing.T) {
	t.Run("QuaternionNormalize", func(t *testing.T) {
		q := Quaternion{W: 2, X: 0, Y: 0, Z: 0}
		n := QuaternionNormalize(q)
		if n.W != 1 {
			t.Errorf("QuaternionNormalize failed: %v", n)
		}
	})

	t.Run("QuaternionMultiply", func(t *testing.T) {
		q1 := Quaternion{W: 1, X: 0, Y: 0, Z: 0} // Identity
		q2 := Quaternion{W: 0.707, X: 0.707, Y: 0, Z: 0}
		result := QuaternionMultiply(q1, q2)
		if math.Abs(float64(result.W-0.707)) > 0.01 {
			t.Errorf("QuaternionMultiply failed: %v", result)
		}
	})

	t.Run("EulerToQuaternion", func(t *testing.T) {
		r := Rotation{Pitch: 0, Yaw: 0, Roll: 0}
		q := EulerToQuaternion(r)
		if q.W != 1 || q.X != 0 || q.Y != 0 || q.Z != 0 {
			t.Errorf("EulerToQuaternion(0,0,0) = %v, want identity", q)
		}
	})
}

func TestSpatialChecksum(t *testing.T) {
	t.Run("AddPosition", func(t *testing.T) {
		cs := NewSpatialChecksum()
		cs.AddPosition(Position3D{1.0, 2.0, 3.0})
		h1 := cs.Finish()

		cs.Reset()
		cs.AddPosition(Position3D{1.0, 2.0, 3.0})
		h2 := cs.Finish()

		if h1 != h2 {
			t.Error("same position should produce same checksum")
		}
	})

	t.Run("DifferentPositions", func(t *testing.T) {
		cs1 := NewSpatialChecksum()
		cs1.AddPosition(Position3D{1.0, 2.0, 3.0})

		cs2 := NewSpatialChecksum()
		cs2.AddPosition(Position3D{4.0, 5.0, 6.0})

		if cs1.Finish() == cs2.Finish() {
			t.Error("different positions should produce different checksums")
		}
	})

	t.Run("Verify", func(t *testing.T) {
		cs := NewSpatialChecksum()
		cs.AddPosition(Position3D{1.0, 2.0, 3.0})
		expected := cs.Finish()

		cs.Reset()
		cs.AddPosition(Position3D{1.0, 2.0, 3.0})
		if !cs.Verify(expected) {
			t.Error("Verify should return true for matching checksum")
		}
	})
}

func TestSpatialValidation(t *testing.T) {
	t.Run("ValidateQuaternion_Normalized", func(t *testing.T) {
		q := Quaternion{W: 1, X: 0, Y: 0, Z: 0}
		if err := ValidateQuaternion(q); err != nil {
			t.Errorf("normalized quaternion should be valid: %v", err)
		}
	})

	t.Run("ValidateQuaternion_NotNormalized", func(t *testing.T) {
		q := Quaternion{W: 2, X: 0, Y: 0, Z: 0}
		if err := ValidateQuaternion(q); err == nil {
			t.Error("non-normalized quaternion should be invalid")
		}
	})

	t.Run("ValidateBoundingBox_Valid", func(t *testing.T) {
		b := BoundingBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1}
		if err := ValidateBoundingBox(b); err != nil {
			t.Errorf("valid bounding box should pass: %v", err)
		}
	})

	t.Run("ValidateBoundingBox_Invalid", func(t *testing.T) {
		b := BoundingBox{MinX: 1, MinY: 0, MinZ: 0, MaxX: 0, MaxY: 1, MaxZ: 1}
		if err := ValidateBoundingBox(b); err == nil {
			t.Error("min > max should be invalid")
		}
	})

	t.Run("ValidatePosition_InBounds", func(t *testing.T) {
		p := Position3D{X: 0.5, Y: 0.5, Z: 0.5}
		b := BoundingBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1}
		if err := ValidatePosition(p, b); err != nil {
			t.Errorf("position in bounds should be valid: %v", err)
		}
	})

	t.Run("ValidatePosition_OutOfBounds", func(t *testing.T) {
		p := Position3D{X: 2, Y: 0.5, Z: 0.5}
		b := BoundingBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1}
		if err := ValidatePosition(p, b); err == nil {
			t.Error("position out of bounds should be invalid")
		}
	})

	t.Run("ClampPosition", func(t *testing.T) {
		p := Position3D{X: 5, Y: -5, Z: 0.5}
		b := BoundingBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 1, MaxY: 1, MaxZ: 1}
		clamped := ClampPosition(p, b)

		if clamped.X != 1 || clamped.Y != 0 || clamped.Z != 0.5 {
			t.Errorf("ClampPosition failed: %v", clamped)
		}
	})
}

func TestSpatialProtocol(t *testing.T) {
	t.Run("SpatialHeader", func(t *testing.T) {
		h := NewSpatialHeader().
			WithPrecision(PrecisionF16).
			WithCoordinate(CoordRightHandedZUp)

		if h.Precision != PrecisionF16 {
			t.Errorf("expected PrecisionF16, got %v", h.Precision)
		}
		if h.Coordinate != CoordRightHandedZUp {
			t.Errorf("expected CoordRightHandedZUp, got %v", h.Coordinate)
		}
	})

	t.Run("SpatialHeader_Encode", func(t *testing.T) {
		h := NewSpatialHeader()
		data := h.Encode()
		if len(data) != 4 {
			t.Errorf("expected 4 bytes, got %d", len(data))
		}
		if data[0] != 1 {
			t.Errorf("expected version 1, got %d", data[0])
		}
	})

	t.Run("ParseSpatialHeader", func(t *testing.T) {
		data := []byte{1, byte(PrecisionF32), byte(CoordRightHandedYUp), 0}
		h, err := ParseSpatialHeader(data)
		if err != nil {
			t.Fatalf("ParseSpatialHeader failed: %v", err)
		}
		if h.Version != 1 {
			t.Errorf("expected version 1, got %d", h.Version)
		}
	})
}

func TestSpatialDecoder(t *testing.T) {
	t.Run("DecodePosition3D", func(t *testing.T) {
		encoder := NewEncoder()
		encoder.EncodePosition3D(Position3D{1.5, 2.5, 3.5})
		data := encoder.Bytes()

		decoder := NewDecoder(data)
		pos, err := decoder.DecodePosition3D()
		if err != nil {
			t.Fatalf("DecodePosition3D failed: %v", err)
		}
		if pos.X != 1.5 || pos.Y != 2.5 || pos.Z != 3.5 {
			t.Errorf("position mismatch: %v", pos)
		}
	})

	t.Run("DecodeRotation", func(t *testing.T) {
		encoder := NewEncoder()
		encoder.EncodeRotation(Rotation{0.1, 0.2, 0.3})
		data := encoder.Bytes()

		decoder := NewDecoder(data)
		rot, err := decoder.DecodeRotation()
		if err != nil {
			t.Fatalf("DecodeRotation failed: %v", err)
		}
		if math.Abs(float64(rot.Pitch-0.1)) > 0.001 {
			t.Errorf("rotation mismatch: %v", rot)
		}
	})
}
