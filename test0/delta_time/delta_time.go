package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	var screenWidth int32 = 800
	var screenHeight int32 = 450
	var currentFPS int32 = 60

	var deltaCircle rl.Vector2 = rl.Vector2{X: 0, Y: float32(screenHeight) / 3.0}
	var frameCircle rl.Vector2 = rl.Vector2{X: 0, Y: (float32(screenHeight) / 3.0) * 2.0}

	var speed float32 = 200.0 // Increased speed for visibility
	var circleRadius float32 = 32.0

	rl.InitWindow(screenWidth, screenHeight, "Delta Time")
	rl.SetTargetFPS(currentFPS)
	defer rl.CloseWindow()

	for !rl.WindowShouldClose() {
		// 1. INPUT HANDLING
		mouseWheel := rl.GetMouseWheelMove()
		if mouseWheel != 0 {
			currentFPS += int32(mouseWheel)
			if currentFPS < 0 {
				currentFPS = 0
			}
			rl.SetTargetFPS(currentFPS) // Apply the change!
		}

		if rl.IsKeyPressed(rl.KeyR) {
			deltaCircle.X = 0
			frameCircle.X = 0
		}

		// 2. UPDATE LOGIC (Moved outside the mouseWheel if-block)
		// Delta movement: speed * time = consistent speed
		deltaCircle.X += rl.GetFrameTime() * speed

		// Frame-based movement: will speed up/slow down with FPS
		frameCircle.X += 2.0

		if int32(deltaCircle.X) > screenWidth {
			deltaCircle.X = 0
		}
		if int32(frameCircle.X) > screenWidth {
			frameCircle.X = 0
		}

		// 3. DRAWING (Moved outside the mouseWheel if-block)
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)

		rl.DrawCircleV(deltaCircle, circleRadius, rl.Red)
		rl.DrawCircleV(frameCircle, circleRadius, rl.Blue)

		fpsText := ""
		if currentFPS <= 0 {
			fpsText = fmt.Sprintf("FPS: unlimited (%d)", rl.GetFPS())
		} else {
			fpsText = fmt.Sprintf("Target FPS: %d | Actual FPS: %d", currentFPS, rl.GetFPS())
		}

		rl.DrawText(fpsText, 10, 10, 20, rl.DarkGray)
		rl.DrawText(fmt.Sprintf("Frame Time %02.04f ms", rl.GetFrameTime()*1000), 10, 30, 20, rl.DarkGray)
		rl.DrawText("Red: Delta-timed | Blue: Frame-based", 10, 60, 20, rl.LightGray)

		rl.EndDrawing()
	}
}
