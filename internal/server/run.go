package server

func Run() error {
	app, err := Build()
	if err != nil {
		return err
	}

	return Serve(app)
}
