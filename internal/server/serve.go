package server

import (
	"fmt"
	"net/http"
)

func Serve(app App) error {
	if len(app.EndpointConfigs) > 0 {
		for _, cfg := range app.EndpointConfigs {
			endpoint := cfg.Build(app.Cfg, app.Db)
			http.Handle(fmt.Sprintf("%s %s", endpoint.Method.String(), endpoint.Path.String()), endpoint.Handler)
		}
	}

	fmt.Println(fmt.Sprintf("listening on :%d\n", app.Cfg.Port))
	return http.ListenAndServe(fmt.Sprintf(":%d", app.Cfg.Port), nil)
}
