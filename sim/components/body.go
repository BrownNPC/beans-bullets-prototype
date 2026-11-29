package cm

import (
	"game/mathfunc"
	"iter"
)

// Collision describes what blocked a body during a Step.
type Collision struct {
	// Axis describes the axis (x,y,z) upon which the collision occured.
	// +1 and -1 describe a Collision on positive or negative axis.
	// a value of zero means there was no collison on said axis.
	Axis [3]int

	// Impact is the velocity just before colliding.
	// Useful for damage, sounds and orientation.
	Impact mf.Vec3
}

// Any reports whether the body was blocked on any axis.
func (h Collision) OnAnyAxis() bool { return h.Axis != [3]int{} }

// Ground reports whether the body was blocked while moving down.
func (h Collision) OnGround() bool { return h.Axis[1] < 0 }

// Ceiling reports whether the body was blocked while moving up.
func (h Collision) Ceiling() bool { return h.Axis[1] > 0 }

// Body is a pure mover. It knows nothing about gravity, AI or health.
// It applies Velocity*dt, clips against the given colliders, zeroes the
// velocity on blocked axes, and reports what happened.
type Body struct {
	// Velocity is the displacement in one second.
	Velocity mf.Vec3
	mf.AABB
}

// GetSpeed returns the speed of the body.
func (b Body) GetSpeed() float64 { return b.Velocity.Length() }

// Step will move the body according to Velocity, and detect collisons.
// it returns details about which axis a collison happend on. see [Collision]
func (b *Body) Step(dt float64, colliders iter.Seq[mf.AABB]) Collision {
	want := b.Velocity.Scale(dt)
	got := want

	var hit Collision
	hit.Impact = b.Velocity
	const (
		x = 0
		y = 1
		z = 2
	)
	for _, axis := range [3]int{y, x, z} {
		// Shrink the displacement to the smallest allowed distance
		// across every collider.
		for c := range colliders {
			got.SetAxis(axis, b.GetClip(axis, c, got.GetAxis(axis)))
		}

		// Apply the movement on this single axis.
		var move mf.Vec3
		move.SetAxis(axis, got.GetAxis(axis))
		b.AABB = b.Move(move)

		// The clip functions return their input untouched when nothing
		// blocks, so a float != comparison is safe here.
		if got.GetAxis(axis) != want.GetAxis(axis) {
			if want.GetAxis(axis) > 0 {
				hit.Axis[axis] = 1
			} else {
				hit.Axis[axis] = -1
			}
			b.Velocity.SetAxis(axis, 0)
		}
	}

	return hit
}
