//go:build !cgo

package main

import (
	"game/client"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagVsyncHint | rl.FlagWindowHighdpi)
	rl.SetTargetFPS(0)
	rl.InitWindow(0, 0, "Prototype")

	cl := client.NewClient()

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		cl.UpdateAndDraw()
		rl.ClearBackground(rl.White)
		rl.EndDrawing()
	}
}
