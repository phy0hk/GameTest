package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
)

var ScreenWidth = new(int)
var ScreenHeight = new(int)
var TargetFPS = new(int)
var GridSizeX = new(int)
var GridSizeY = new(int)
var Maze []string

func FlagParse() {
	flag.IntVar(ScreenWidth, "width", 800, "Screen Width")
	flag.IntVar(ScreenHeight, "height", 450, "Screen Height")
	flag.IntVar(TargetFPS, "fps", 60, "Target FPS")
	flag.Parse()
}
func Initialize() {
	FlagParse()
	ReadMaze()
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
