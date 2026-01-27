package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func Initialize() {
	FlagParse()
	ReadMaze()
	CreateMaze()
	CreatePlayer()
	*GridSizeX = *ScreenWidth / 50
	*GridSizeY = *ScreenHeight / 50
}
func ReadMaze() {
	mazeData, err := os.ReadFile("mazes/maze1.txt")

	if err != nil {
		fmt.Println("Error occur while reading maze file : " + err.Error())
		return
		// panic(err)
	}
	var lines []string
	scanner := bufio.NewScanner(bytes.NewReader(mazeData))
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	Maze = lines
}
func CreateMaze() {
	for y := range len(Maze) {
		for x, char := range strings.Split(Maze[y], "") {
			if char == "#" {
				Walls = append(Walls, rl.Rectangle{X: float32(x * 50), Y: float32(y * 50), Width: 50, Height: 50})
			}
		}
	}
}
func CreatePlayer() {
	Player = rl.Rectangle{X: PlayerPos.X, Y: PlayerPos.Y, Width: 30, Height: 30}
}
