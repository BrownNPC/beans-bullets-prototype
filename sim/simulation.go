// package sim contains everything related to the world simulation. Client lives in a seperate package.
// It provides the world state as a bag of data for the client to use.
// It can definitely hold renderer specific data. Like animation frames.
//
// The only limitation is that this package is not allowed to interact with the GPU in any way.
// And it should not import raylib.
package sim

import (
	mf "game/mathfunc"
	"game/obj"
	"game/sim/tick"
	"iter"
	"math"
	"slices"
)

type PlayerEventKind = int

const (
	PlayerEventKindInvalid PlayerEventKind = iota
	PlayerEventKindJoin
	PlayerEventKindDisconnect
)

type PlayerEvent struct {
	Kind PlayerEventKind
	ID   uint64
}
type Transport interface {
	PollPlayerEvent() iter.Seq[PlayerEvent]

	// Welcome will give the player their very own entity handle.
	// the simulation will start sending messages and requesting inputs
	// after this.
	Welcome(ev PlayerEvent, h EntityRef)

	// GetInputAction returns the action for the entity for a specific tick.
	// Implementations should buffer at least one second or [tick.Rate] worth of actions.
	// return value can be nil.
	// This should be used for user input.
	GetInputAction(tick tick.Tick, h EntityRef) EntityAction

	// BroadcastMessage will send a message to specified targets.
	BroadcastMessage(message any, targets ...EntityRef)
}

type EntityRef = obj.Handle[Entity]
type EntityBuilder func(e *Entity)

// State is a moment of the simulation at a specific tick.
type Simulation struct {
	AirResistance  float64
	GroundFriction float64

	Gravity mf.Vec3

	transport Transport
	tick      tick.Tick

	players obj.Pool[EntityRef]

	queuedActions map[EntityRef][]EntityAction

	entities obj.Pool[Entity]
	walls    obj.Pool[mf.AABB]
}

// QueueAction will queue an Entity Action to be consumed later.
// Queued actions are always ran after flag actions.
//
// Flag actions are those actions that are decided based on an entity flag by the simulation itself.
//
// the Physics Step and Collision checks are both Flag Actions.
// See [Simulation.runFlagActions]
func (s *Simulation) QueueAction(ref EntityRef, action ...EntityAction) {
	queue, ok := s.queuedActions[ref]
	if !ok {
		queue = make([]EntityAction, 0, max(10, len(action)))
	}
	queue = append(queue, action...)
	s.queuedActions[ref] = queue
}

// ConsumeActionQueue will return an iterator over all the actions. and consume them.
func (s *Simulation) GetEntityQueuedActions(ref EntityRef) iter.Seq[EntityAction] {
	queue, ok := s.queuedActions[ref]
	if ok {
		s.queuedActions[ref] = queue[:0]
	}
	return slices.Values(queue)
}

// GetEntity will return nil if an invalid handle is passed.
func (s *Simulation) GetEntity(ref EntityRef) *Entity { return s.entities.Get(ref) }

// SpawnEntity passes a default entity to the builder function.
func (s *Simulation) SpawnEntity(builder EntityBuilder) EntityRef {
	e, ref := s.entities.AddEx(Entity{})
	e.Self = ref
	// modify
	if builder != nil {
		builder(e)
	}
	return ref
}

func BuildPlayerEntity(position mf.Vec3) EntityBuilder {
	return func(e *Entity) {
		e.SetPosition(position)
		e.SetSize(.6, 1.8)
		e.JumpHeight = 1
		e.SetFlag(EProcessInput, true)
	}
}

func NewSimulation(t Transport) *Simulation {
	s := Simulation{
		tick:          1,
		Gravity:       mf.V3(0, -10, 0),
		queuedActions: make(map[EntityRef][]EntityAction, 100),
	}
	s.walls.Add(mf.NewAABBFromCeiling(mf.V3(0, 0, 0), 100, 4))
	return &s
}

// GetColliders will return the colliders in the world that intersect with the query AABB.
func (s *Simulation) GetColliders(query mf.AABB) iter.Seq[mf.AABB] {
	return func(yield func(mf.AABB) bool) {
		for _, w := range s.walls.Each() {
			if w.Intersects(query) {
				if !yield(*w) {
					return
				}
			}
		}
	}
}

// runFlagActions runs actions that must happen before queued actions.
//
// It's called a flag action because they are controlled by setting a flag on the entity.
// These flags are run by the simulation itself.
func (s *Simulation) runFlagActions(e *Entity) {
	if !e.HasFlag(EIgnorePhysics) {
		ActionIntegrateImpulse(e, s)
		ActionIntegrateAirResistance(e, s)
		ActionStepPhysics(e, s)
	}
	if e.HasFlag(EProcessInput) {
		s.transport.GetInputAction(s.tick, e.Self)(e, s)
	}
}

func (s *Simulation) updateEntities() {
	for ref, e := range s.entities.Each() {
		if e.HasFlag(Inactive) {
			continue
		}
		s.runFlagActions(e)
		// run queued actions.
		for action := range s.GetEntityQueuedActions(ref) {
			action(e, s)
		}
	}
}
func (s *Simulation) Step() {
	s.updateEntities()
	s.tick++
}

var ActionIntegrateImpulse EntityAction = func(e *Entity, s *Simulation) {
	e.Velocity = e.Velocity.Add(e.impulse)
	e.impulse = mf.V3(0, 0, 0)
}
var ActionIntegrateAirResistance EntityAction = func(e *Entity, s *Simulation) {
	// if we are on ground then don't apply air resistance.
	if e.Collision.OnGround() {
		return
	}
	drag := s.AirResistance
	damping := math.Exp(-drag * tick.DeltaTime)
	e.Velocity.X *= damping
	e.Velocity.Z *= damping
}
var ActionStepPhysics EntityAction = func(e *Entity, s *Simulation) {
	var query = e.AABB.Expand(e.Velocity).Grow(mf.V3(1, 1, 1))
	e.Collision = e.Step(tick.DeltaTime, s.GetColliders(query))
}
