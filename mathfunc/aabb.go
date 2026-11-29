package mf

type AABB struct {
	Min, Max Vec3
}

// NewAABB returns a new axis-aligned bounding box.
func NewAABB(min, max Vec3) AABB {
	return AABB{
		Min: min,
		Max: max,
	}
}

// NewAABBFromFeet builds cube from a feet position (center of the base).
func NewAABBFromFeet(feet Vec3, width, height float64) AABB {
	h := width / 2
	return AABB{
		Min: Vec3{feet.X - h, feet.Y, feet.Z - h},
		Max: Vec3{feet.X + h, feet.Y + height, feet.Z + h},
	}
}

// NewAABBFromFeet builds cube from a feet position (center of the base).
func NewAABBFromCeiling(ceiling Vec3, width, height float64) AABB {
	feet := V3(ceiling.X, ceiling.Y-height, ceiling.Z)
	return NewAABBFromFeet(feet, width, height)
}

// Center returns the mid-point of the AABB.
func (box AABB) Center() Vec3 {
	return box.Min.Add(box.Max).Scale(.5)
}

// Feet returns the feet position of the AABB (center of the base).
func (box AABB) Feet() Vec3 {
	return Vec3{
		X: (box.Min.X + box.Max.X) * 0.5,
		Y: box.Min.Y,
		Z: (box.Min.Z + box.Max.Z) * 0.5,
	}
}
func (box AABB) Width() float64 {
	return box.Max.X - box.Min.X
}
func (box AABB) Height() float64 {
	return box.Max.Y - box.Min.Y
}
func (box AABB) Depth() float64 {
	return box.Max.Z - box.Min.Z
}
func (box AABB) Size() Vec3 {
	return V3(box.Width(), box.Height(), box.Depth())
}

// Move adds the offset to box Min and Max points, moving it.
func (box AABB) Move(offset Vec3) AABB {
	return AABB{
		Min: box.Min.Add(offset),
		Max: box.Max.Add(offset),
	}
}

// Expand will grow the AABB in the direction of the provided vector.
func (a AABB) Expand(d Vec3) AABB {
	out := a
	if d.X < 0 {
		out.Min.X += d.X
	} else {
		out.Max.X += d.X
	}
	if d.Y < 0 {
		out.Min.Y += d.Y
	} else {
		out.Max.Y += d.Y
	}
	if d.Z < 0 {
		out.Min.Z += d.Z
	} else {
		out.Max.Z += d.Z
	}
	return out
}

// Grow will grow the AABB by provided units, using the center as the anchor point.
func (a AABB) Grow(v Vec3) AABB {
	return NewAABB(a.Min.Subtract(v), a.Max.Add(v))
}

// overlaps1D reports whether the intervals [aMin,aMax] and [bMin,bMax] overlap.
func overlaps1D(aMin, aMax, bMin, bMax float64) bool {
	return min(aMax, bMax)-max(aMin, bMin) > 0
}

// clip1D limits a movement d along one axis so interval a can't pass into interval b.
func clip1D(aMin, aMax, bMin, bMax, d float64) float64 {
	switch {
	case d > 0 && aMax <= bMin:
		return min(d, bMin-aMax)
	case d < 0 && aMin >= bMax:
		return max(d, bMax-aMin)
	}
	return d
}

func (a AABB) IntersectsX(b AABB) bool { return overlaps1D(a.Min.X, a.Max.X, b.Min.X, b.Max.X) }
func (a AABB) IntersectsY(b AABB) bool { return overlaps1D(a.Min.Y, a.Max.Y, b.Min.Y, b.Max.Y) }
func (a AABB) IntersectsZ(b AABB) bool { return overlaps1D(a.Min.Z, a.Max.Z, b.Min.Z, b.Max.Z) }

func (a AABB) Intersects(b AABB) bool {
	return a.IntersectsX(b) && a.IntersectsY(b) && a.IntersectsZ(b)
}

func (a AABB) GetClip(axis int, b AABB, delta float64) float64 {
	switch axis {
	case 0:
		return a.GetClipX(b, delta)
	case 1:
		return a.GetClipY(b, delta)
	case 2:
		return a.GetClipZ(b, delta)
	}
	return 0
}
func (a AABB) GetClipX(b AABB, dX float64) float64 {
	if !a.IntersectsY(b) || !a.IntersectsZ(b) {
		return dX
	}
	return clip1D(a.Min.X, a.Max.X, b.Min.X, b.Max.X, dX)
}

func (a AABB) GetClipY(b AABB, dY float64) float64 {
	if !a.IntersectsX(b) || !a.IntersectsZ(b) {
		return dY
	}
	return clip1D(a.Min.Y, a.Max.Y, b.Min.Y, b.Max.Y, dY)
}

func (a AABB) GetClipZ(b AABB, dZ float64) float64 {
	if !a.IntersectsX(b) || !a.IntersectsY(b) {
		return dZ
	}
	return clip1D(a.Min.Z, a.Max.Z, b.Min.Z, b.Max.Z, dZ)
}
