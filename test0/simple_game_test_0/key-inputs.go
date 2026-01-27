package main

import rl "github.com/gen2brain/raylib-go/raylib"

func HandleInputs() {
	if rl.IsKeyDown(rl.KeyUp) {
		if CurrentDirection == "UP" && CollisionOccured {
			return
		}
		CurrentDirection = "UP"
		Player.Y -= 5
		CollisionOccured = false
	}
	if rl.IsKeyDown(rl.KeyDown) {
		if CurrentDirection == "DOWN" && CollisionOccured {
			return
		}
		CurrentDirection = "DOWN"
		Player.Y += 5
		CollisionOccured = false
	}
	if rl.IsKeyDown(rl.KeyLeft) {
		if CurrentDirection == "LEFT" && CollisionOccured {
			return
		}
		CurrentDirection = "LEFT"
		Player.X -= 5
		CollisionOccured = false
	}
	if rl.IsKeyDown(rl.KeyRight) {
		if CurrentDirection == "RIGHT" && CollisionOccured {
			return
		}
		CurrentDirection = "RIGHT"
		Player.X += 5
		CollisionOccured = false
	}
}
