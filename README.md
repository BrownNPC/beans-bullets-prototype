# Beans & Bullets prototype

> Prototype for a future indie game.

# Code Rules:
- Forces stored in a variable MUST per second displacement. NOT per tick displacement.
Example: 

```go
var Gravity = mf.V3(0,-10,0)
```

- Axis must be iterated in order Y,X,Z.
Example:
```go
const (
	x = 0
	y = 1
	z = 2
)
for _, axis := range [3]int{y, x, z} {
	for c := range colliders {
		got.SetAxis(axis, b.GetClip(axis, c, got.GetAxis(axis)))
	}

```

- `float64` must be used over `float32`.
