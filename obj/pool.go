package obj

import (
	"iter"
	"math"
	"slices"
)

type idx_t = uint16

// Handle is a stable reference to an Item in a Pool.
type Handle[T any] struct{ idx, gen idx_t }

// Invariant: len(generations) == len(slotInUse) == len(items)+len(pending).
// Slot i < len(items) lives in items[i]; otherwise in pending[i-len(items)].
// pending is only non-empty while an Each loop is running; it is merged into
// items when the outermost loop ends.
type Pool[T any] struct {
	items       []T
	pending     []T // items added during iteration, merged afterwards
	slotInUse   []bool
	freeSlots   []idx_t // indexes that are free in the items slice.
	generations []idx_t
	iterating   int // depth of running Each loops
}

// reserve index 0
func (p *Pool[T]) init() {
	if len(p.items) == 0 && len(p.pending) == 0 {
		p.items = append(p.items, *new(T))
		p.generations = append(p.generations, 1)
		p.slotInUse = append(p.slotInUse, false)
	}
}

// slot returns a pointer to the storage for slot i (no validity checks).
func (p *Pool[T]) slot(i idx_t) *T {
	if int(i) < len(p.items) {
		return &p.items[i]
	}
	return &p.pending[int(i)-len(p.items)]
}

// flush merges pending items into items.
func (p *Pool[T]) flush() {
	p.items = append(p.items, p.pending...)
	clear(p.pending)
	p.pending = p.pending[:0]
}

// Reserve will reserve memory for n items.
func (p *Pool[T]) Reserve(n int) {
	p.generations = slices.Grow(p.generations, n)
	p.items = slices.Grow(p.items, n)
	p.slotInUse = slices.Grow(p.slotInUse, n)
}

// AddBatch will add multiple items to the pool.
func (p *Pool[T]) AddBatch(v ...T) []Handle[T] {
	handles := make([]Handle[T], 0, len(v))
	for _, t := range v {
		handles = append(handles, p.Add(t))
	}
	return handles
}

// AddEx will add an item and return a pointer along with handle.
// The pointer is only valid until the next Add or the end of the current Each
// loop (items added during iteration move when merged). Store handles, not
// pointers.
func (p *Pool[T]) AddEx(v T) (*T, Handle[T]) {
	h := p.Add(v)
	return p.slot(h.idx), h
}

// Add will create a new item in the pool, and return the Handle associated with it.
//
// During an Each loop the item is stored in a pending list and merged when the
// loop ends. The handle is valid immediately (Get/Delete work), but the loop
// will not visit the item, and pointers into the pool already handed out by
// Each stay valid.
func (p *Pool[T]) Add(v T) Handle[T] {
	p.init()
	if p.iterating > 0 {
		if len(p.generations) > math.MaxUint16 {
			panic("pool is full: index type overflow")
		}
		i := idx_t(len(p.generations))
		p.pending = append(p.pending, v)
		p.generations = append(p.generations, 1) // gen 0 is reserved as "invalid"
		p.slotInUse = append(p.slotInUse, true)
		return Handle[T]{idx: i, gen: 1}
	}

	var i idx_t
	if len(p.freeSlots) > 0 {
		// reuse a slot
		i = p.freeSlots[len(p.freeSlots)-1]
		if p.slotInUse[i] {
			panic("invalid state: slot is in free list but still marked as in use")
		}
		p.freeSlots = p.freeSlots[:len(p.freeSlots)-1]
		p.items[i] = v
		p.slotInUse[i] = true
	} else {
		// New slot
		if len(p.items) > math.MaxUint16 {
			panic("pool is full: index type overflow")
		}
		i = idx_t(len(p.items))
		p.items = append(p.items, v)
		p.generations = append(p.generations, 1)
		p.slotInUse = append(p.slotInUse, true)
	}
	return Handle[T]{idx: i, gen: p.generations[i]}
}

// IsNotNil checks if a Handle points to a valid object in the pool.
func (p *Pool[T]) IsNotNil(h Handle[T]) bool {
	if h.idx == 0 || h.gen == 0 || int(h.idx) >= len(p.generations) {
		return false
	}
	return p.generations[h.idx] == h.gen && p.slotInUse[h.idx]
}

// Get will return what the handle points to.
// In case the Handle is invalid, it returns nil.
func (p *Pool[T]) Get(h Handle[T]) *T {
	if p.IsNotNil(h) {
		return p.slot(h.idx)
	}
	return nil
}

// Delete will mark the Handles invalid. Safe to call during Each, including
// on the current item and on items added during the loop.
func (p *Pool[T]) Delete(refs ...Handle[T]) {
	for _, h := range refs {
		if p.IsNotNil(h) {
			*p.slot(h.idx) = *new(T)
			p.generations[h.idx]++
			if p.generations[h.idx] == 0 { // wrapped; 0 is reserved as invalid
				p.generations[h.idx] = 1
			}
			p.freeSlots = append(p.freeSlots, h.idx)
			p.slotInUse[h.idx] = false
		}
	}
}

// Each iterates over all live items that existed when the loop started.
//
// Mutation during iteration:
//   - Add: allowed. New items are NOT visited by this loop and are merged into
//     the pool when the outermost Each ends. Existing *T pointers stay valid.
//   - Delete: allowed, including the current item. Deleted items not yet
//     reached are skipped.
//   - Nested Each is allowed; merging waits for the outermost loop.
func (p *Pool[T]) Each() iter.Seq2[Handle[T], *T] {
	return func(yield func(Handle[T], *T) bool) {
		if len(p.generations) != len(p.items)+len(p.pending) || len(p.slotInUse) != len(p.generations) {
			panic("invalid state: length of generations, slotInUse and items slices should be equal.")
		}
		p.iterating++
		defer func() {
			p.iterating--
			if p.iterating == 0 && len(p.pending) > 0 {
				p.flush()
			}
		}()
		// items does not change while iterating (Add goes to pending), so the
		// snapshot length is exact and yielded pointers are stable.
		for i := range p.items {
			if !p.slotInUse[i] {
				continue
			}
			h := Handle[T]{idx: idx_t(i), gen: p.generations[i]}
			if !yield(h, &p.items[i]) {
				return
			}
		}
	}
}

// CopyFrom makes p a copy of src. Panics if p is being iterated.
func (p *Pool[T]) CopyFrom(src *Pool[T]) {
	if p == src {
		return
	}
	if p.iterating > 0 {
		panic("CopyFrom called while iterating")
	}
	p.items = append(p.items[:0], src.items...)
	p.pending = append(p.pending[:0], src.pending...)
	p.generations = append(p.generations[:0], src.generations...)
	p.slotInUse = append(p.slotInUse[:0], src.slotInUse...)
	p.freeSlots = append(p.freeSlots[:0], src.freeSlots...)
	// p is not iterating, so nothing may stay pending (src may be mid-Each).
	if len(p.pending) > 0 {
		p.flush()
	}
}
