package server

import "fmt"

func Run() error {
	fmt.Println("lighting the forge\n")
	app, err := Build()
	if err != nil {
		return err
	}

	return Serve(app)
}
