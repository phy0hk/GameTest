package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func Renderer() {

	DrawPlayer()
	DrawWalls()
}

func Draw2DGrid() {
	for x := range *GridSizeX + 1 {
		rl.DrawLine(int32(x*50), 0, int32(x*50), int32(*ScreenHeight), rl.Black)
	}
	for y := range *GridSizeY + 1 {
		rl.DrawLine(0, int32(y*50), int32(*ScreenWidth), int32(y*50), rl.Black)
	}
}

func DrawPlayer() {
	rl.DrawRectangle(int32(Player.X), int32(Player.Y), int32(Player.Width), int32(Player.Height), rl.Red)
}

func DrawWalls() {
	for _, wall := range Walls {
		rl.DrawRectangle(int32(wall.X), int32(wall.Y), int32(wall.Width), int32(wall.Height), rl.Blue)
		if rl.CheckCollisionRecs(Player, wall) {
			rl.DrawText("Collision!", int32(Player.X), int32(Player.Y), 20, rl.Red)
			CollisionOccured = true
		}
	}
}
