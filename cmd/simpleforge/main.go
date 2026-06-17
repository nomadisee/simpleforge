package main

import (
	"log"
	"simpleforge/cmd/simpleforge/command"
)

func main() {
	if err := command.Execute(); err != nil {
		log.Fatal(err)
	}
}
