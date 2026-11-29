package cm

// EntityInput is the intent of the entity in a single tick.
// for things like moving, jumping etc. the controller function will
// directly write into the entity.
type EntityInput struct {
	// try to fire this tick?
	Fire bool
	// try to reload this tick?
	Reload bool
	//try to jump this tick?
	Jump bool
}
