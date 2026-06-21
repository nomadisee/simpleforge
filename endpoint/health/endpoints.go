package health

import (
	"simpleforge/locallib/lendpoint"
)

func Endpoints(dbHealthRepo DbHealthQuery) []lendpoint.Config {
	return lendpoint.Endpoints(
		NewGetServiceHealth(),
		NewGetDbHealth(dbHealthRepo),
	)
}
