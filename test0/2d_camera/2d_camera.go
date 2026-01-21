package main

import (
	"image/color"
	"math"

	. "github.com/gen2brain/raylib-go/raylib"
)

const MAX_BUILDING = 100

func main() {
	const screenWidth int32 = 800
	const screenHeight int32 = 450
	const targetFrame int32 = 60

	InitWindow(screenWidth, screenHeight, "2D Camera")
	SetTargetFPS(targetFrame)

	player := Rectangle{X: 400, Y: 280, Width: 40, Height: 40}
	var buildings [MAX_BUILDING]Rectangle
	var buildColors [MAX_BUILDING]Color

	var spacing float32 = 0

	for i := range MAX_BUILDING {
		buildings[i].Width = float32(GetRandomValue(50, 200))
		buildings[i].Height = float32(GetRandomValue(100, 800))
		buildings[i].Y = float32(screenHeight) - 130.0 - buildings[i].Height
		buildings[i].X = -6000.0 + spacing

		spacing += buildings[i].Width

		buildColors[i] = color.RGBA{byte(GetRandomValue(200, 240)), byte(GetRandomValue(200, 240)), byte(GetRandomValue(200, 240)), 255}
	}

	var camera Camera2D
	camera.Target = Vector2{X: player.X + 20, Y: player.Y + 20}
	camera.Offset = Vector2{X: float32(screenWidth) / 2, Y: float32(screenHeight) / 2}
	camera.Rotation = 0.0
	camera.Zoom = 1.0
	//Close the window after the completion
	defer CloseWindow()

	for !WindowShouldClose() {
		if IsKeyDown(KeyRight) {
			player.X += 2
		} else if IsKeyDown(KeyLeft) {
			player.X -= 2
		}

		camera.Target = Vector2{X: player.X + 20, Y: player.Y + 20}

		//Rotation
		if IsKeyDown(KeyA) {
			camera.Rotation--
		}
		if IsKeyDown(KeyD) {
			camera.Rotation++
		}

		camera.Zoom = float32(math.Exp(math.Log(float64(camera.Zoom) + float64(GetMouseWheelMove()*0.1))))

		if camera.Zoom > 3.0 {
			camera.Zoom = 3.0
		} else if camera.Zoom < 0.1 {
			camera.Zoom = 0.1
		}

		if IsKeyPressed(KeyR) {
			camera.Zoom = 1
			camera.Rotation = 0
		}

		BeginDrawing()
		ClearBackground(RayWhite)
		BeginMode2D(camera)
		DrawRectangle(-6000, 320, 13000, 8000, DarkGray)
		for i := range MAX_BUILDING {
			DrawRectangleRec(buildings[i], buildColors[i])
		}

		DrawRectangleRec(player, Red)

		DrawLine(int32(camera.Target.X), -screenHeight*10, int32(camera.Target.X), screenHeight*10, Green)
		DrawLine(-screenWidth*10, int32(camera.Target.Y), screenWidth*10, int32(camera.Target.Y), Green)

		EndMode2D()
		DrawText("Screen Area", 640, 10, 20, Red)
		DrawRectangle(0, screenHeight-5, screenWidth, 5, Red)

		DrawRectangle(10, 10, 250, 113, Fade(SkyBlue, 0.5))
		DrawRectangleLines(10, 10, 250, 113, Blue)

		DrawText("Free 2D camera controls:", 20, 20, 10, Black)
		DrawText("- Right/Left to move player", 40, 40, 10, DarkGray)
		DrawText("- Mouse Wheel to Zoom in-out", 40, 60, 10, DarkGray)
		DrawText("- A / S to Rotate", 40, 80, 10, DarkGray)
		DrawText("- R to reset Zoom and Rotation", 40, 100, 10, DarkGray)
		EndDrawing()

		//End of WindowShouldClose
	}

}
