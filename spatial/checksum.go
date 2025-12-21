// Package spatial - Checksum for spatial data (matches checksum.rs)
package spatial

import (
	"encoding/binary"
	"math"
)

// SpatialChecksum computes checksum for spatial data
type SpatialChecksum struct {
	hash uint32
}

// NewSpatialChecksum creates checksum calculator
func NewSpatialChecksum() *SpatialChecksum {
	return &SpatialChecksum{hash: 0}
}

// AddPosition adds position to checksum
func (c *SpatialChecksum) AddPosition(p Position3D) {
	c.addFloat32(p.X)
	c.addFloat32(p.Y)
	c.addFloat32(p.Z)
}

// AddRotation adds rotation to checksum
func (c *SpatialChecksum) AddRotation(r Rotation) {
	c.addFloat32(r.Pitch)
	c.addFloat32(r.Yaw)
	c.addFloat32(r.Roll)
}

// AddQuaternion adds quaternion to checksum
func (c *SpatialChecksum) AddQuaternion(q Quaternion) {
	c.addFloat32(q.W)
	c.addFloat32(q.X)
	c.addFloat32(q.Y)
	c.addFloat32(q.Z)
}

// AddVelocity adds velocity to checksum
func (c *SpatialChecksum) AddVelocity(v Velocity) {
	c.addFloat32(v.VX)
	c.addFloat32(v.VY)
	c.addFloat32(v.VZ)
}

// AddBoundingBox adds bounding box to checksum
func (c *SpatialChecksum) AddBoundingBox(b BoundingBox) {
	c.addFloat32(b.MinX)
	c.addFloat32(b.MinY)
	c.addFloat32(b.MinZ)
	c.addFloat32(b.MaxX)
	c.addFloat32(b.MaxY)
	c.addFloat32(b.MaxZ)
}

// Finish returns final checksum value
func (c *SpatialChecksum) Finish() uint32 {
	return c.hash
}

// Verify checks if checksum matches
func (c *SpatialChecksum) Verify(expected uint32) bool {
	return c.hash == expected
}

// Reset clears checksum state
func (c *SpatialChecksum) Reset() {
	c.hash = 0
}

func (c *SpatialChecksum) addFloat32(v float32) {
	bits := math.Float32bits(v)
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], bits)
	for _, b := range buf {
		c.hash = rotateLeft(c.hash, 5) ^ uint32(b)
	}
}

func rotateLeft(x uint32, n uint) uint32 {
	return (x << n) | (x >> (32 - n))
}
