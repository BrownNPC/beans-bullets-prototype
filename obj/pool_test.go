package obj

import (
	"slices"
	"testing"
)

func collect(p *Pool[int]) []int {
	var out []int
	for _, v := range p.Each() {
		out = append(out, *v)
	}
	return out
}

func sorted(s []int) []int {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}

func checkInvariant(t *testing.T, p *Pool[int]) {
	t.Helper()
	if len(p.generations) != len(p.items)+len(p.pending) || len(p.slotInUse) != len(p.generations) {
		t.Fatalf("length invariant broken: gen=%d inUse=%d items=%d pending=%d",
			len(p.generations), len(p.slotInUse), len(p.items), len(p.pending))
	}
	if p.iterating == 0 && len(p.pending) != 0 {
		t.Fatal("pending not merged after iteration ended")
	}
}

// ---------- basic behaviour ----------

func TestFirstHandleIsValid(t *testing.T) {
	var p Pool[int]
	h := p.Add(42)
	if !p.IsNotNil(h) {
		t.Fatal("first handle must be valid (new slots must not start at generation 0)")
	}
	if got := p.Get(h); got == nil || *got != 42 {
		t.Fatalf("Get = %v, want 42", got)
	}
}

func TestZeroHandleInvalid(t *testing.T) {
	var p Pool[int]
	var h Handle[int]
	if p.IsNotNil(h) || p.Get(h) != nil {
		t.Fatal("zero handle must be invalid, even on an empty pool")
	}
	p.Add(1)
	if p.IsNotNil(h) || p.Get(h) != nil {
		t.Fatal("zero handle must be invalid")
	}
}

func TestOutOfRangeHandle(t *testing.T) {
	var p Pool[int]
	p.Add(1)
	if p.IsNotNil(Handle[int]{idx: 500, gen: 1}) {
		t.Fatal("out of range handle must be invalid")
	}
}

func TestDeleteInvalidatesHandle(t *testing.T) {
	var p Pool[string]
	h := p.Add("a")
	p.Delete(h)
	if p.IsNotNil(h) || p.Get(h) != nil {
		t.Fatal("deleted handle must be invalid")
	}
	p.Delete(h) // double delete must be harmless
	if len(p.freeSlots) != 1 {
		t.Fatalf("double delete pushed slot twice: %v", p.freeSlots)
	}
}

func TestSlotReuseDoesNotRevive(t *testing.T) {
	var p Pool[int]
	old := p.Add(1)
	p.Delete(old)
	nw := p.Add(2)
	if nw.idx != old.idx {
		t.Fatalf("expected slot reuse, got %d vs %d", nw.idx, old.idx)
	}
	if p.IsNotNil(old) {
		t.Fatal("old handle must stay invalid after slot reuse")
	}
	if got := p.Get(nw); got == nil || *got != 2 {
		t.Fatal("new handle should resolve to 2")
	}
}

func TestDeleteZeroesItem(t *testing.T) {
	var p Pool[int]
	h := p.Add(7)
	p.Delete(h)
	if p.items[h.idx] != 0 {
		t.Fatal("deleted slot should be zeroed")
	}
}

func TestAddBatchAndReserve(t *testing.T) {
	var p Pool[int]
	p.Reserve(10)
	hs := p.AddBatch(1, 2, 3)
	if len(hs) != 3 {
		t.Fatalf("len = %d", len(hs))
	}
	for i, h := range hs {
		if got := p.Get(h); got == nil || *got != i+1 {
			t.Fatalf("handle %d bad", i)
		}
	}
}

func TestAddEx(t *testing.T) {
	var p Pool[int]
	ptr, h := p.AddEx(5)
	*ptr = 9
	if *p.Get(h) != 9 {
		t.Fatal("write through AddEx pointer not visible")
	}
}

func TestGenerationWrap(t *testing.T) {
	var p Pool[int]
	for i := 0; i < 70000; i++ { // > MaxUint16 reuse cycles of the same slot
		h := p.Add(i)
		if !p.IsNotNil(h) {
			t.Fatalf("handle invalid at iteration %d (gen=%d)", i, h.gen)
		}
		p.Delete(h)
		if p.IsNotNil(h) {
			t.Fatalf("deleted handle valid at iteration %d", i)
		}
	}
}

func TestFullPoolPanics(t *testing.T) {
	var p Pool[struct{}]
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic when index space is exhausted")
		}
	}()
	for i := 0; i < 70000; i++ {
		p.Add(struct{}{})
	}
}

// ---------- Each ----------

func TestEachSkipsFreeSlots(t *testing.T) {
	var p Pool[int]
	hs := p.AddBatch(1, 2, 3, 4)
	p.Delete(hs[1], hs[2])
	if got := collect(&p); !slices.Equal(got, []int{1, 4}) {
		t.Fatalf("got %v", got)
	}
}

func TestEachEmpty(t *testing.T) {
	var p Pool[int]
	if got := collect(&p); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestEachHandlesAreValid(t *testing.T) {
	var p Pool[int]
	p.AddBatch(1, 2, 3)
	for h, v := range p.Each() {
		if p.Get(h) != v {
			t.Fatal("handle from Each should resolve to the same pointer")
		}
	}
}

func TestEachMutateThroughPointer(t *testing.T) {
	var p Pool[int]
	hs := p.AddBatch(1, 2, 3)
	for _, v := range p.Each() {
		*v *= 2
	}
	for i, h := range hs {
		if *p.Get(h) != (i+1)*2 {
			t.Fatal("mutation not persisted")
		}
	}
}

func TestEachBreak(t *testing.T) {
	var p Pool[int]
	p.AddBatch(1, 2, 3, 4)
	n := 0
	for range p.Each() {
		n++
		if n == 2 {
			break
		}
	}
	if n != 2 {
		t.Fatalf("n = %d", n)
	}
	if p.iterating != 0 {
		t.Fatal("iterating counter not reset after break")
	}
}

func TestEachDeleteLaterItemSkipsIt(t *testing.T) {
	var p Pool[int]
	hs := p.AddBatch(1, 2, 3)
	var seen []int
	for _, v := range p.Each() {
		seen = append(seen, *v)
		if *v == 1 {
			p.Delete(hs[1])
		}
	}
	if !slices.Equal(seen, []int{1, 3}) {
		t.Fatalf("seen %v", seen)
	}
}

func TestEachDeleteCurrent(t *testing.T) {
	var p Pool[int]
	p.AddBatch(1, 2, 3)
	for h := range p.Each() {
		p.Delete(h)
	}
	if got := collect(&p); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	if len(p.freeSlots) != 3 {
		t.Fatalf("freeSlots = %v", p.freeSlots)
	}
}

// ---------- adding during Each (pending list) ----------

func TestAddDuringEachIsNotVisitedThenMerged(t *testing.T) {
	var p Pool[int]
	p.AddBatch(1, 2, 3)
	var added []Handle[int]
	var seen []int
	for _, v := range p.Each() {
		seen = append(seen, *v)
		h := p.Add(*v * 10)
		added = append(added, h)
		// Handle is usable immediately, before the merge.
		if got := p.Get(h); got == nil || *got != *v*10 {
			t.Fatalf("pending item not retrievable right away: %v", got)
		}
	}
	if want := []int{1, 2, 3}; !slices.Equal(sorted(seen), want) {
		t.Fatalf("seen %v, want only pre-existing items %v", seen, want)
	}
	checkInvariant(t, &p)
	// After the loop everything is merged, handles still valid.
	for i, h := range added {
		if got := p.Get(h); got == nil || *got != (i+1)*10 {
			t.Fatalf("added handle %d invalid after merge", i)
		}
	}
	if want := []int{1, 2, 3, 10, 20, 30}; !slices.Equal(sorted(collect(&p)), want) {
		t.Fatalf("after merge got %v, want %v", collect(&p), want)
	}
}

// A loop that adds on every visit must terminate (new items are not visited).
func TestAddEveryVisitTerminates(t *testing.T) {
	var p Pool[int]
	p.AddBatch(1, 2, 3, 4, 5)
	count := 0
	for _, v := range p.Each() {
		count++
		p.Add(*v + 100)
	}
	if count != 5 {
		t.Fatalf("count = %d, want 5", count)
	}
	if n := len(collect(&p)); n != 10 {
		t.Fatalf("pool size = %d, want 10", n)
	}
	checkInvariant(t, &p)
}

// The whole point: pointers from Each survive any number of Adds.
func TestPointerStableAcrossAdds(t *testing.T) {
	var p Pool[int]
	first := p.Add(1)
	p.Add(2)
	for h, v := range p.Each() {
		for i := 0; i < 5000; i++ {
			p.Add(i) // would force reallocation of items without pending
		}
		if p.Get(h) != v {
			t.Fatal("pointer from Each moved while adding")
		}
		*v += 1000
	}
	if got := *p.Get(first); got != 1001 {
		t.Fatalf("write through stable pointer lost: %d", got)
	}
	checkInvariant(t, &p)
	if n := len(collect(&p)); n != 2+2*5000 {
		t.Fatalf("pool size = %d", n)
	}
}

func TestAddDuringEachDoesNotReuseFreeSlot(t *testing.T) {
	var p Pool[int]
	hs := p.AddBatch(1, 2, 3)
	p.Delete(hs[0])
	var nh Handle[int]
	first := true
	for range p.Each() {
		if first {
			nh = p.Add(99)
			first = false
			if nh.idx == hs[0].idx {
				t.Fatal("must not reuse a free slot during iteration")
			}
		}
	}
	if len(p.freeSlots) != 1 || p.freeSlots[0] != hs[0].idx {
		t.Fatalf("free slot should be untouched, got %v", p.freeSlots)
	}
	if want := []int{2, 3, 99}; !slices.Equal(sorted(collect(&p)), want) {
		t.Fatalf("got %v", collect(&p))
	}
	// After iteration, normal reuse resumes.
	if again := p.Add(5); again.idx != hs[0].idx {
		t.Fatal("expected free slot reuse after iteration")
	}
	checkInvariant(t, &p)
}

func TestDeletePendingItemDuringEach(t *testing.T) {
	var p Pool[int]
	p.Add(1)
	var nh Handle[int]
	for range p.Each() {
		nh = p.Add(5)
		p.Delete(nh)
		if p.IsNotNil(nh) || p.Get(nh) != nil {
			t.Fatal("deleted pending handle must be invalid")
		}
	}
	checkInvariant(t, &p)
	if got := collect(&p); !slices.Equal(got, []int{1}) {
		t.Fatalf("got %v", got)
	}
	if p.IsNotNil(nh) {
		t.Fatal("deleted pending handle must stay invalid after merge")
	}
	// Its slot is reusable and the old handle doesn't revive.
	nw := p.Add(8)
	if nw.idx != nh.idx {
		t.Fatalf("expected reuse of freed pending slot, got %d want %d", nw.idx, nh.idx)
	}
	if p.IsNotNil(nh) || *p.Get(nw) != 8 {
		t.Fatal("stale handle revived or new handle wrong")
	}
}

func TestMutatePendingItemViaGet(t *testing.T) {
	var p Pool[int]
	p.Add(1)
	var nh Handle[int]
	for range p.Each() {
		nh = p.Add(5)
		*p.Get(nh) = 6
	}
	if got := *p.Get(nh); got != 6 {
		t.Fatalf("got %d, want 6", got)
	}
}

func TestBreakStillMergesPending(t *testing.T) {
	var p Pool[int]
	p.AddBatch(1, 2, 3)
	for range p.Each() {
		p.Add(9)
		break
	}
	checkInvariant(t, &p)
	if p.iterating != 0 {
		t.Fatal("iterating counter not reset")
	}
	if n := len(collect(&p)); n != 4 {
		t.Fatalf("size = %d, want 4", n)
	}
}

func TestPanicInLoopStillMerges(t *testing.T) {
	var p Pool[int]
	p.AddBatch(1, 2)
	func() {
		defer func() { _ = recover() }()
		for range p.Each() {
			p.Add(7)
			panic("boom")
		}
	}()
	checkInvariant(t, &p)
	if n := len(collect(&p)); n != 3 {
		t.Fatalf("size = %d, want 3", n)
	}
}

func TestNestedEachMergesOnlyAtOutermost(t *testing.T) {
	var p Pool[int]
	p.AddBatch(1, 2)
	outer, inner := 0, 0
	for range p.Each() {
		outer++
		for range p.Each() {
			inner++
			p.Add(100)
		}
		if len(p.pending) == 0 {
			t.Fatal("pending must not be merged until the outermost loop ends")
		}
	}
	if outer != 2 || inner != 4 {
		t.Fatalf("outer=%d inner=%d, want 2 and 4", outer, inner)
	}
	checkInvariant(t, &p)
	if n := len(collect(&p)); n != 6 {
		t.Fatalf("size = %d, want 6", n)
	}
}

func TestAddToEmptyPoolThenIterate(t *testing.T) {
	var p Pool[int]
	for range p.Each() { // empty, never runs body
		t.Fatal("should not iterate")
	}
	h := p.Add(3)
	for range p.Each() {
		p.Add(4)
	}
	if got := collect(&p); !slices.Equal(got, []int{3, 4}) {
		t.Fatalf("got %v", got)
	}
	if !p.IsNotNil(h) {
		t.Fatal("handle lost")
	}
}

// ---------- CopyFrom ----------

func TestCopyFromIndependent(t *testing.T) {
	var a, b Pool[int]
	hs := a.AddBatch(1, 2, 3)
	a.Delete(hs[1])
	b.CopyFrom(&a)

	if got := b.Get(hs[0]); got == nil || *got != 1 {
		t.Fatal("handle should work in copy")
	}
	if b.IsNotNil(hs[1]) {
		t.Fatal("deleted handle should be invalid in copy")
	}
	*b.Get(hs[0]) = 100
	if *a.Get(hs[0]) != 1 {
		t.Fatal("copy shares memory with source")
	}
	b.Add(5)
	if len(collect(&a)) != 2 {
		t.Fatal("adding to copy affected source")
	}
	if a.Add(7).idx != hs[1].idx {
		t.Fatal("free list not preserved in source")
	}
}

func TestCopyFromSelf(t *testing.T) {
	var a Pool[int]
	a.AddBatch(1, 2)
	a.CopyFrom(&a)
	if got := collect(&a); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("got %v", got)
	}
}

func TestCopyFromWhileIteratingPanics(t *testing.T) {
	var a, b Pool[int]
	a.Add(1)
	b.Add(2)
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	for range a.Each() {
		a.CopyFrom(&b)
	}
}

func TestCopyFromSourceWithPending(t *testing.T) {
	var src, dst Pool[int]
	src.Add(1)
	for range src.Each() {
		src.Add(2) // pending in src
		dst.CopyFrom(&src)
	}
	checkInvariant(t, &dst) // dst must have merged the copied pending item
	if got := sorted(collect(&dst)); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("dst has %v, want [1 2]", got)
	}
	// dst must keep working normally afterwards.
	h := dst.Add(3)
	if got := dst.Get(h); got == nil || *got != 3 {
		t.Fatal("Add after CopyFrom broken")
	}
	checkInvariant(t, &dst)
}
