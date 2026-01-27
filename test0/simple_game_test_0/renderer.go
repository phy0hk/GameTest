package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func Renderer() {
	Draw2DGrid()
	DrawMaze()
}

func Draw2DGrid() {
	for x := range *GridSizeX + 1 {
		rl.DrawLine(int32(x*50), 0, int32(x*50), int32(*ScreenHeight), rl.Black)
	}
	for y := range *GridSizeY + 1 {
		rl.DrawLine(0, int32(y*50), int32(*ScreenWidth), int32(y*50), rl.Black)
	}
}
func DrawMaze() {
	for x, char := range Maze[0] {
		fmt.Print(x)
	}
}
