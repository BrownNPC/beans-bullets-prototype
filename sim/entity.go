package sim

import (
	mf "game/mathfunc"
	"game/obj"
	cm "game/sim/components"
)

// EntityAction is an operation performed on the entity.
type EntityAction func(e *Entity, s *Simulation)

type EntityFlag uint64

// Has returns true when the entity Has the required flags.
func (p EntityFlag) HasFlag(flag EntityFlag) bool { return flag != 0 && p&flag == flag }

// SetFlag will enable or disable a flag.
func (p *EntityFlag) SetFlag(flag EntityFlag, enabled bool) {
	if enabled {
		*p |= flag
	} else {
		*p &^= flag
	}
}

const (
	// Inactive means the Entity will be ignored by the simulation.
	Inactive EntityFlag = 1 << iota
	EIgnorePhysics
	EProcessInput
)

type Entity struct {
	EntityFlag

	cm.PhysicsConfig

	Self obj.Handle[Entity]

	cm.Body
	// Collision is the latest collison update that was processed.
	Collision cm.Collision
	// queued forces, that must be consumed.
	impulse mf.Vec3
}

// GetPosition returns the feet position of the body.
func (e *Entity) GetPosition() mf.Vec3 { return e.Feet() }

// SetPosition sets the feet position of the Entity
func (e *Entity) SetPosition(pos mf.Vec3) *Entity {
	e.AABB = mf.NewAABBFromFeet(pos, e.Width(), e.Height())
	return e
}

// SetSize grows the size of the entity without changing the feet position.
func (e *Entity) SetSize(width, height float64) *Entity {
	e.AABB = mf.NewAABBFromFeet(e.GetPosition(), width, height)
	return e
}

// QueueImpulse will queue the impulse for the upcoming physics step.
func (e *Entity) QueueImpulse(i mf.Vec3) { e.impulse = e.impulse.Add(i) }
