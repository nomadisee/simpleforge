package server

import (
	"fmt"
	"net/http"
)

func Serve(server App) error {
	if len(server.EndpointConfigs) > 0 {
		for _, cfg := range server.EndpointConfigs {
			endpoint := cfg.Build(server.Db.RunTx)
			http.Handle(fmt.Sprintf("%s %s", endpoint.Method.String(), endpoint.Path.String()), endpoint.Handler)
		}
	}

	fmt.Println(fmt.Sprintf("listening on :%d", server.Cfg.Port))
	return http.ListenAndServe(fmt.Sprintf(":%d", server.Cfg.Port), nil)
}
