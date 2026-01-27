package main

import rl "github.com/gen2brain/raylib-go/raylib"

const SCREEN_WIDTH = 800
const SCREEN_HEIGHT = 450
const TARGET_FPS = 60

var ZoomMode int32 = 0
var Camera rl.Camera2D

func main() {
	rl.InitWindow(SCREEN_WIDTH, SCREEN_HEIGHT, "2D Camera Mouse Zoom")
	rl.SetTargetFPS(TARGET_FPS)

	Camera.Zoom = 1.0

	defer rl.CloseWindow()

	//Game Process
	for !rl.WindowShouldClose() {
		InputEventHandler()
		StartDrawing()
	}

}
