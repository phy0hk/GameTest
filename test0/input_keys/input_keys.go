package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	const screenWidth int32 = 800
	const screenHeight int32 = 450
	const targetFPS int32 = 60

	rl.InitWindow(screenWidth, screenHeight, "Input Key Test")
	rl.SetTargetFPS(targetFPS)

	ballPosition := rl.Vector2{X: float32(screenWidth) / 2, Y: float32(screenHeight) / 2}
	defer rl.CloseWindow()
	for !rl.WindowShouldClose() {

		if rl.IsKeyDown(rl.KeyRight) {
			ballPosition.X += 5
		}

		if rl.IsKeyDown(rl.KeyLeft) {
			ballPosition.X -= 5
		}
		if rl.IsKeyDown(rl.KeyDown) {
			ballPosition.Y += 5
		}
		if rl.IsKeyDown(rl.KeyUp) {
			ballPosition.Y -= 5
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)
		rl.DrawText("Move the ball with arrow keys", 10, 10, 20, rl.DarkGray)
		rl.DrawCircleV(ballPosition, 50, rl.Maroon)
		rl.EndDrawing()
	}

}
