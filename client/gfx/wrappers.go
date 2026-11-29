// Wrapper functions and types over raylib types.
package gfx

import (
	"game/mf"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// h: value from 0-360 (hue in degrees)
// s: value from 0-1 (saturation percentage)
// l: value from 0-1 (lightness percentage)
// a: optional value from 0-1 (alpha)
func ColorHSL(h, s, l float32, a ...float32) rl.Color {
	// https://github.com/Crazy3lf/colorconv/blob/v1.2.0/colorconv.go
	if h < 0 || h >= 1 ||
		s < 0 || s > 1 ||
		l < 0 || l > 1 {
		panic("Invalid HSL color (Out of Range)")
	}
	// When 0 ≤ h < 360, 0 ≤ s ≤ 1 and 0 ≤ l ≤ 1:
	C := (1 - math.Abs((2*float64(l))-1)) * float64(s)
	X := C * (1 - math.Abs(math.Mod(float64(h)/60, 2)-1))
	m := float64(l) - (C / 2)
	var Rnot, Gnot, Bnot float64

	switch {
	case 0 <= h && h < 60:
		Rnot, Gnot, Bnot = C, X, 0
	case 60 <= h && h < 120:
		Rnot, Gnot, Bnot = X, C, 0
	case 120 <= h && h < 180:
		Rnot, Gnot, Bnot = 0, C, X
	case 180 <= h && h < 240:
		Rnot, Gnot, Bnot = 0, X, C
	case 240 <= h && h < 300:
		Rnot, Gnot, Bnot = X, 0, C
	case 300 <= h && h < 360:
		Rnot, Gnot, Bnot = C, 0, X
	}
	r := uint8(math.Round((Rnot + m) * 255))
	g := uint8(math.Round((Gnot + m) * 255))
	b := uint8(math.Round((Bnot + m) * 255))
	alpha := float32(255.0)
	if len(a) > 0 {
		alpha = a[0] * 255
	}
	return rl.Color{
		R: r,
		G: g,
		B: b,
		A: uint8(alpha),
	}
}

func DrawTextureTiled(
	texture rl.Texture2D,
	dest rl.Rectangle,
	scale float32,
	tint rl.Color,
) {
	if texture.ID == 0 {
		return
	}

	if scale <= 0 {
		scale = 1
	}

	tileW := float32(texture.Width) * scale
	tileH := float32(texture.Height) * scale

	// UVs larger than 1.0 cause GL_REPEAT wrapping
	u := dest.Width / tileW
	v := dest.Height / tileH

	rl.SetTexture(texture.ID)

	rl.Begin(rl.Quads)

	rl.Color4ub(tint.R, tint.G, tint.B, tint.A)
	rl.Normal3f(0, 0, 1)

	// Top-left
	rl.TexCoord2f(0, 0)
	rl.Vertex2f(dest.X, dest.Y)

	rl.TexCoord2f(0, v)
	rl.Vertex2f(dest.X, dest.Y+dest.Height)

	// Bottom-right
	rl.TexCoord2f(u, v)
	rl.Vertex2f(dest.X+dest.Width, dest.Y+dest.Height)

	// Top-right
	rl.TexCoord2f(u, 0)
	rl.Vertex2f(dest.X+dest.Width, dest.Y)

	rl.End()
	rl.SetTexture(0)
}

// Returns a vector representing Screen Size
func GetRenderSize() mf.Vec2 {
	w, h := rl.GetRenderWidth(), rl.GetRenderHeight()
	return mf.V(w, h)
}
func GetMousePosition() mf.Vec2 {
	return mf.Vec2(rl.GetMousePosition())
}
