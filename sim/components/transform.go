package cm

import "game/mathfunc"

// Transform represents a position/direction in the 2d world.
type Transform struct {
	// Position in the 2d world.
	Pos mf.Vec3
	//Normalized vector representing orientation in the 2d world.
	// Usually represents "Forward" vector.
	Dir mf.Vec3
	// Scale is the size.
	Scale mf.Vec3

	// Layer is the render depth (z coordinate)
	Layer int
}

func NewTransform(position mf.Vec3) Transform {
	return Transform{
		Pos:   position,
		Dir:   mf.V3(0, 0, -1),
		Scale: mf.V3(5, 10, 5),
		Layer: 0,
	}
}

// Lerp returns the transform blended between t (alpha = 0) and dst (alpha = 1).
// It does not modify t.
func (t Transform) Lerp(dst Transform, alpha float32) Transform {
	out := dst // Layer and other discrete fields come from the newest state

	out.Pos = t.Pos.Lerp(dst.Pos, alpha)
	out.Scale = t.Scale.Lerp(dst.Scale, alpha)

	// Blend the direction, then renormalize so it stays a unit vector.
	d := t.Dir.Lerp(dst.Dir, alpha)
	if d.LengthSqr() > 0 {
		out.Dir = d.Norm()
	} // else: directions exactly cancel, keep dst.Dir
	return out
}
