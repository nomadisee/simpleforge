package server

import (
	"fmt"
	"net/http"
	"time"
)

func Serve(app App) error {
	fmt.Println("building app\n")
	if len(app.EndpointConfigs) > 0 {
		for _, cfg := range app.EndpointConfigs {
			endpoint := cfg.Build(app.Cfg, app.Db)
			http.Handle(fmt.Sprintf("%s %s", endpoint.Method.String(), endpoint.Path.String()), endpoint.Handler)
			fmt.Printf("registered endpoint %s %s\n", endpoint.Method.String(), endpoint.Path.String())
		}
	}

	fmt.Println("\nstarting server")
	fmt.Println(`
 _________________________________
|      SIMPLEFORGE         | \|==/
|__________________________|_/
      \     /|,        /
       \__\____/_____/
         [      ]
`)
	fmt.Printf("startup completed in %dms\n", time.Since(app.StartTime).Milliseconds())
	fmt.Println(fmt.Sprintf("listening on :%d", app.Cfg.Port))
	fmt.Println("forge is hot 🔥")
	return http.ListenAndServe(fmt.Sprintf(":%d", app.Cfg.Port), nil)
}
