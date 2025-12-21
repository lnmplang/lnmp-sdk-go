// Package spatial - Delta encoding for spatial data
package spatial

import "math"

// PositionDeltaEncoder encodes position changes
type PositionDeltaEncoder struct {
	threshold float32
}

// NewPositionDeltaEncoder creates encoder with threshold
func NewPositionDeltaEncoder(threshold float32) *PositionDeltaEncoder {
	if threshold <= 0 {
		threshold = 0.01
	}
	return &PositionDeltaEncoder{threshold: threshold}
}

// EncodeDelta encodes position change to delta
func (e *PositionDeltaEncoder) EncodeDelta(from, to Position3D) PositionDelta {
	return to.Delta(from)
}

// DecodeDelta applies delta to position
func (e *PositionDeltaEncoder) DecodeDelta(base Position3D, delta PositionDelta) Position3D {
	return base.ApplyDelta(delta)
}

// IsSignificant checks if delta is worth encoding
func (e *PositionDeltaEncoder) IsSignificant(delta PositionDelta) bool {
	length := float32(math.Sqrt(float64(delta.DX*delta.DX + delta.DY*delta.DY + delta.DZ*delta.DZ)))
	return length > e.threshold
}

// RotationDeltaEncoder encodes rotation changes
type RotationDeltaEncoder struct {
	threshold float32
}

// NewRotationDeltaEncoder creates encoder with threshold
func NewRotationDeltaEncoder(threshold float32) *RotationDeltaEncoder {
	if threshold <= 0 {
		threshold = 0.01
	}
	return &RotationDeltaEncoder{threshold: threshold}
}

// EncodeDelta encodes rotation change to delta
func (e *RotationDeltaEncoder) EncodeDelta(from, to Rotation) RotationDelta {
	return to.Delta(from)
}

// DecodeDelta applies delta to rotation
func (e *RotationDeltaEncoder) DecodeDelta(base Rotation, delta RotationDelta) Rotation {
	return base.ApplyDelta(delta)
}

// IsSignificant checks if rotation delta is significant
func (e *RotationDeltaEncoder) IsSignificant(delta RotationDelta) bool {
	length := float32(math.Sqrt(float64(
		delta.DPitch*delta.DPitch +
			delta.DYaw*delta.DYaw +
			delta.DRoll*delta.DRoll)))
	return length > e.threshold
}

// SpatialDeltaEncoder encodes complete spatial state changes
type SpatialDeltaEncoder struct {
	posEncoder *PositionDeltaEncoder
	rotEncoder *RotationDeltaEncoder
}

// NewSpatialDeltaEncoder creates combined encoder
func NewSpatialDeltaEncoder(posThreshold, rotThreshold float32) *SpatialDeltaEncoder {
	return &SpatialDeltaEncoder{
		posEncoder: NewPositionDeltaEncoder(posThreshold),
		rotEncoder: NewRotationDeltaEncoder(rotThreshold),
	}
}

// StateDelta represents changes in spatial state
type StateDelta struct {
	Position *PositionDelta
	Rotation *RotationDelta
	HasPos   bool
	HasRot   bool
}

// EncodeSpatialState encodes spatial state delta
func (e *SpatialDeltaEncoder) EncodeSpatialState(from, to *SpatialState) *StateDelta {
	delta := &StateDelta{}

	if from.Position != nil && to.Position != nil {
		posDelta := e.posEncoder.EncodeDelta(*from.Position, *to.Position)
		if e.posEncoder.IsSignificant(posDelta) {
			delta.Position = &posDelta
			delta.HasPos = true
		}
	}

	if from.Rotation != nil && to.Rotation != nil {
		rotDelta := e.rotEncoder.EncodeDelta(*from.Rotation, *to.Rotation)
		if e.rotEncoder.IsSignificant(rotDelta) {
			delta.Rotation = &rotDelta
			delta.HasRot = true
		}
	}

	return delta
}

// DecodeSpatialState applies delta to state
func (e *SpatialDeltaEncoder) DecodeSpatialState(base *SpatialState, delta *StateDelta) *SpatialState {
	result := &SpatialState{}

	if base.Position != nil {
		pos := *base.Position
		if delta.HasPos && delta.Position != nil {
			pos = e.posEncoder.DecodeDelta(*base.Position, *delta.Position)
		}
		result.Position = &pos
	}

	if base.Rotation != nil {
		rot := *base.Rotation
		if delta.HasRot && delta.Rotation != nil {
			rot = e.rotEncoder.DecodeDelta(*base.Rotation, *delta.Rotation)
		}
		result.Rotation = &rot
	}

	result.Velocity = base.Velocity
	result.Acceleration = base.Acceleration

	return result
}
