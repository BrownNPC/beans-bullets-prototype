package tick

// Tick is a point in time. a single moment in a simultion. like time.Time
type Tick int32

// Ticks is a span (timespan/tickspan). like time.Duration.
type Ticks int32

// Rate is the number of ticks in 1 second.
const Rate = 45

// DeltaTime is the number of seconds in one tick.
const DeltaTime = 1.0 / Rate

type Ticker struct {
	target Ticks
	accum  float32
}
