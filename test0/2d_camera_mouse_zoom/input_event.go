package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func InputEventHandler() {
	if rl.IsKeyPressed(rl.KeyOne) {
		ZoomMode = 0
	} else if rl.IsKeyPressed(rl.KeyTwo) {
		ZoomMode = 1
	}

	if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		delta := rl.GetMouseDelta()
		delta = rl.Vector2Scale(delta, -1.0/Camera.Zoom)
		Camera.Target = rl.Vector2Add(Camera.Target, delta)
	}
	if ZoomMode == 0 {
		wheel := rl.GetMouseWheelMove()
		if wheel != 0 {
			mouseWorldPos := rl.GetScreenToWorld2D(rl.GetMousePosition(), Camera)

			Camera.Offset = rl.GetMousePosition()

			Camera.Target = mouseWorldPos

			scale := 0.2 * wheel
			Camera.Zoom = rl.Clamp(float32(math.Exp(math.Log(float64(Camera.Zoom)+float64(scale)))), 0.125, 64.0)
		}
	} else {
		if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
			mouseWorldPos := rl.GetScreenToWorld2D(rl.GetMousePosition(), Camera)
			Camera.Offset = rl.GetMousePosition()
			Camera.Target = mouseWorldPos
		}

		if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
			deltaX := rl.GetMouseDelta().X
			scale := 0.005 * deltaX
			Camera.Zoom = rl.Clamp(float32(math.Exp(math.Log(float64(Camera.Zoom)+float64(scale)))), 0.125, 64.0)
		}
	}
}
