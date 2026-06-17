package health

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(dbHealthRepo DbHealthQuery) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewGetServiceHealth(),
		NewGetDbHealth(dbHealthRepo),
	)
}
