package main

import "server/internal/game"

func main() {
	if err := game.Init(); err != nil {
		panic(err)
	}
}
