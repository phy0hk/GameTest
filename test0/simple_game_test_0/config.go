package main

import (
	"flag"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var ScreenWidth = new(int)
var ScreenHeight = new(int)
var TargetFPS = new(int)
var GridSizeX = new(int)
var GridSizeY = new(int)
var Maze []string
var PlayerPos rl.Vector2 = rl.Vector2{X: 0, Y: 0}
var Player rl.Rectangle
var Walls []rl.Rectangle
var CollisionOccured bool
var CurrentDirection string

func FlagParse() {
	flag.IntVar(ScreenWidth, "width", 800, "Screen Width")
	flag.IntVar(ScreenHeight, "height", 450, "Screen Height")
	flag.IntVar(TargetFPS, "fps", 60, "Target FPS")
	flag.Parse()
	PlayerPos = rl.Vector2{X: float32(*ScreenWidth / 2), Y: float32(*ScreenHeight / 2)}
}
