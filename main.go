package main

import (
	"simpleforge/internal/server"
)

func main() {
	if err := server.Run(); err != nil {
		panic(err)
	}
}
