package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	// FlagParse()
	Initialize()
	rl.InitWindow(int32(*ScreenWidth), int32(*ScreenHeight), "Simple Game Test 0")
	rl.SetTargetFPS(int32(*TargetFPS))
	rl.ClearWindowState(rl.FlagWindowResizable)
	defer rl.CloseWindow()
	// rl.IsWindowResized()
	for !rl.WindowShouldClose() {
		HandleInputs()
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)
		Renderer()
		rl.EndDrawing()
	}

}
