package main

import (
	. "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	const screenWidth int32 = 800
	const screenHeight int32 = 450
	const targetFPS = 60

	InitWindow(screenWidth, screenHeight, "Mouse Move")
	SetTargetFPS(targetFPS)

	ballPosition := Vector2{X: float32(screenHeight) / 2, Y: float32(screenWidth) / 2}
	ballColor := DarkBlue

	defer CloseWindow()

	for !WindowShouldClose() {

		if IsKeyPressed(KeyH) {
			if IsCursorHidden() {
				ShowCursor()
			} else {
				HideCursor()
			}
		}

		if IsMouseButtonPressed(MouseButtonLeft) {
			ballColor = Maroon
		} else if IsMouseButtonPressed(MouseButtonMiddle) {
			ballColor = Lime
		} else if IsMouseButtonPressed(MouseButtonRight) {
			ballColor = DarkBlue
		}

		BeginDrawing()

		ClearBackground(RayWhite)
		ballPosition = Vector2{X: GetMousePosition().X, Y: GetMousePosition().Y}
		DrawCircleV(ballPosition, 40, ballColor)
		DrawText("Move the ball with mouse and click mouse button to cange color", 10, 10, 20, DarkGray)
		DrawText("Press 'H' to hide the cursor visibility", 10, 30, 20, DarkGray)
		if IsCursorHidden() {
			DrawText("Cursor hidden", 20, 60, 20, Red)
		} else {
			DrawText("Cursor visible", 20, 60, 20, Lime)
		}

		EndDrawing()

	}

}
