package main

import (
	. "github.com/gen2brain/raylib-go/raylib"
)

const (
	BUTTON_NONE  = -1
	BUTTON_UP    = 0
	BUTTON_LEFT  = 1
	BUTTON_RIGHT = 2
	BUTTON_DOWN  = 3
	BUTTON_MAX   = 4
)

func main() {

	const ScreenWidth int32 = 800
	const ScreenHeight int32 = 450
	const TargetFPS int32 = 60
	InitWindow(ScreenWidth, ScreenHeight, "Move Character With Dpad")
	SetTargetFPS(TargetFPS)

	padPosition := Vector2{X: 100, Y: 350}
	buttonRadius := float32(30.0)

	buttonLabels := []string{"Y", "X", "B", "A"}
	buttonPositions := []Vector2{
		{X: padPosition.X, Y: padPosition.Y - buttonRadius*1.5},
		{X: padPosition.X - buttonRadius*1.5, Y: padPosition.Y},
		{X: padPosition.X + buttonRadius*1.5, Y: padPosition.Y},
		{X: padPosition.X, Y: padPosition.Y + buttonRadius*1.5},
	}

	buttonLabelColors := []Color{Yellow, Blue, Red, Green}

	playerPosition := Vector2{X: float32(ScreenWidth) / 2, Y: float32(ScreenHeight) / 2}
	playerSpeed := float32(75)

	defer CloseWindow()

	for !WindowShouldClose() {
		pressedButton := BUTTON_NONE
		inputPosition := Vector2{X: 0, Y: 0}

		if GetTouchPointCount() > 0 {
			inputPosition = GetTouchPosition(0)
		} else {
			inputPosition = GetMousePosition()
		}
		if GetTouchPointCount() > 0 || IsMouseButtonDown(MouseButtonLeft) {
			for i := range BUTTON_MAX {

				if CheckCollisionPointCircle(inputPosition, buttonPositions[i], buttonRadius) {
					pressedButton = i
					break
				}
			}
		}

		if IsKeyDown(KeyUp) {
			pressedButton = 0
		}
		if IsKeyDown(KeyLeft) {
			pressedButton = 1
		}
		if IsKeyDown(KeyRight) {
			pressedButton = 2
		}
		if IsKeyDown(KeyDown) {
			pressedButton = 3
		}

		switch pressedButton {
		case BUTTON_UP:
			playerPosition.Y -= playerSpeed * GetFrameTime()
		case BUTTON_DOWN:
			playerPosition.Y += playerSpeed * GetFrameTime()
		case BUTTON_LEFT:
			playerPosition.X -= playerSpeed * GetFrameTime()
		case BUTTON_RIGHT:
			playerPosition.X += playerSpeed * GetFrameTime()
		}

		BeginDrawing()
		ClearBackground(RayWhite)
		DrawCircleV(playerPosition, 50, Maroon)
		for i := range BUTTON_MAX {
			color := Black
			if i == pressedButton {
				color = DarkGray
			}
			DrawCircleV(buttonPositions[i], buttonRadius, color)
			DrawText(buttonLabels[i], int32(buttonPositions[i].X-7), int32(buttonPositions[i].Y-8), 20, buttonLabelColors[i])
		}
		EndDrawing()
	}

}
