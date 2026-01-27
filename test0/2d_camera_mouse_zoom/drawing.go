package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func StartDrawing() {
	rl.BeginDrawing()
	rl.BeginMode2D(Camera)
	rl.PushMatrix()
	rl.Translatef(0, 25*50, 0)
	rl.Rotatef(90, 1, 0, 0)
	rl.DrawGrid(100, 50)
	rl.PopMatrix()
	rl.DrawCircle(int32(rl.GetScreenWidth())/2, int32(rl.GetScreenHeight())/2, 50, rl.Maroon)
	rl.EndMode2D()

	rl.DrawCircleV(rl.GetMousePosition(), 4, rl.DarkGray)
	rl.DrawTextEx(rl.GetFontDefault(), fmt.Sprintf("[%f, %f]", rl.GetMousePosition().X, rl.GetMousePosition().Y), rl.Vector2Add(rl.GetMousePosition(), rl.Vector2{X: -44, Y: -24}), 20, 2, rl.Black)
	// rl.DrawText("[1][2] Select")
	rl.EndDrawing()
}
