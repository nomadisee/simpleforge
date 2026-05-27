package health

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(dbHealthRepo DbHealthQuery, cacheHealthQuery CacheHealthQuery) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewGetServiceHealth(),
		NewGetDbHealth(dbHealthRepo),
		NewGetCacheHealth(cacheHealthQuery),
	)
}
