package main

import (
	"server/internal"
	"time"
)

func main() {
	if err := internal.Start(time.Now()); err != nil {
		panic(err)
	}
}
