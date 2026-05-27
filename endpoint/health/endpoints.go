package health

import (
	"simpleforge/libz/endpoint"
)

func Endpoints(dbHealthRepo DbHealthQuery, cacheHealthQuery CacheHealthQuery) []endpoint.Endpoint {
	return endpoint.Endpoints(
		NewGetServiceHealth(),
		NewGetDbHealth(dbHealthRepo),
		NewGetCacheHealth(cacheHealthQuery),
	)
}
