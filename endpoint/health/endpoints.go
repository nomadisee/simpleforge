package health

import (
	"simpleforge/lib/endpoint"
)

func Endpoints(dbHealthRepo DbHealthQuery, cacheHealthQuery CacheHealthQuery) []endpoint.Endpoint {
	return endpoint.Endpoints(
		NewGetServiceHealth(),
		NewGetDbHealth(dbHealthRepo),
		NewGetCacheHealth(cacheHealthQuery),
	)
}
