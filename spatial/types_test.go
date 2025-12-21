package spatial

import (
	"testing"
)

func TestPosition3DAdd(t *testing.T) {
	p1 := Position3D{X: 1, Y: 2, Z: 3}
	p2 := Position3D{X: 4, Y: 5, Z: 6}
	result := p1.Add(p2)

	if result.X != 5 || result.Y != 7 || result.Z != 9 {
		t.Errorf("Expected (5,7,9), got (%f,%f,%f)", result.X, result.Y, result.Z)
	}
}

func TestPosition3DSub(t *testing.T) {
	p1 := Position3D{X: 4, Y: 5, Z: 6}
	p2 := Position3D{X: 1, Y: 2, Z: 3}
	result := p1.Sub(p2)

	if result.X != 3 || result.Y != 3 || result.Z != 3 {
		t.Errorf("Expected (3,3,3), got (%f,%f,%f)", result.X, result.Y, result.Z)
	}
}

func TestPosition3DDistance(t *testing.T) {
	p1 := Position3D{X: 0, Y: 0, Z: 0}
	p2 := Position3D{X: 3, Y: 4, Z: 0}
	distance := p1.Distance(p2)

	if distance != 5 {
		t.Errorf("Expected 5, got %f", distance)
	}
}

func TestPosition3DDelta(t *testing.T) {
	p1 := Position3D{X: 10, Y: 20, Z: 30}
	p2 := Position3D{X: 5, Y: 15, Z: 25}
	delta := p1.Delta(p2)

	if delta.DX != 5 || delta.DY != 5 || delta.DZ != 5 {
		t.Errorf("Expected delta (5,5,5), got (%f,%f,%f)", delta.DX, delta.DY, delta.DZ)
	}
}

func TestPosition3DApplyDelta(t *testing.T) {
	p := Position3D{X: 10, Y: 20, Z: 30}
	d := PositionDelta{DX: 5, DY: -5, DZ: 10}
	result := p.ApplyDelta(d)

	if result.X != 15 || result.Y != 15 || result.Z != 40 {
		t.Errorf("Expected (15,15,40), got (%f,%f,%f)", result.X, result.Y, result.Z)
	}
}

func TestQuaternionNormalize(t *testing.T) {
	q := Quaternion{X: 0, Y: 0, Z: 0, W: 2}
	normalized := q.Normalize()

	if normalized.W != 1 {
		t.Errorf("Expected W=1, got %f", normalized.W)
	}
}

func TestQuaternionMultiply(t *testing.T) {
	identity := IdentityQuaternion()
	q := Quaternion{X: 0.5, Y: 0.5, Z: 0.5, W: 0.5}
	result := identity.Multiply(q)

	// Identity * Q = Q
	if result != q {
		t.Errorf("Identity multiply should return same quaternion")
	}
}

func TestBoundingBoxContains(t *testing.T) {
	box := BoundingBox{
		MinX: 0, MinY: 0, MinZ: 0,
		MaxX: 10, MaxY: 10, MaxZ: 10,
	}

	inside := Position3D{X: 5, Y: 5, Z: 5}
	outside := Position3D{X: 15, Y: 5, Z: 5}

	if !box.Contains(inside) {
		t.Error("Point should be inside box")
	}
	if box.Contains(outside) {
		t.Error("Point should be outside box")
	}
}

func TestBoundingBoxIntersects(t *testing.T) {
	box1 := BoundingBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 10, MaxY: 10, MaxZ: 10}
	box2 := BoundingBox{MinX: 5, MinY: 5, MinZ: 5, MaxX: 15, MaxY: 15, MaxZ: 15}
	box3 := BoundingBox{MinX: 20, MinY: 20, MinZ: 20, MaxX: 30, MaxY: 30, MaxZ: 30}

	if !box1.Intersects(box2) {
		t.Error("box1 and box2 should intersect")
	}
	if box1.Intersects(box3) {
		t.Error("box1 and box3 should not intersect")
	}
}

func TestBoundingBoxCenter(t *testing.T) {
	box := BoundingBox{MinX: 0, MinY: 0, MinZ: 0, MaxX: 10, MaxY: 20, MaxZ: 30}
	center := box.Center()

	if center.X != 5 || center.Y != 10 || center.Z != 15 {
		t.Errorf("Expected center (5,10,15), got (%f,%f,%f)", center.X, center.Y, center.Z)
	}
}
