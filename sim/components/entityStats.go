package cm

type PhysicsConfig struct {
	// AeroDynamic is a value between 0..1 that decides
	// how much air resistance is applied to this entity.
	// 0 = full air resistance.
	// 1 = no air resistance.
	AeroDynamic float64

	// JumpHeight is the number of units the entity goes up when it jumps.
	// assuming no opposing downwards force other than gravity.
	JumpHeight float64
}

