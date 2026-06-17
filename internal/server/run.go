package server

func Run() error {
	server, err := Build()
	if err != nil {
		return err
	}

	return Serve(server)
}
