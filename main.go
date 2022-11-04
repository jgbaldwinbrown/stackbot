package main

import (
	"os"
	"time"
	"math/rand"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	game := NewGame()
	game.FprintStatus(os.Stdout)
	for game.Running() {
		game.RunTurn()
		game.FprintStatus(os.Stdout)
	}
	game.End()
}
