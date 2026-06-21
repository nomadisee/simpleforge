package health

import "simpleforge/locallib/lendpoint"

var _ = lendpoint.ErrorResponse{}

// docGetServiceHealth godoc
//
//	@Summary	Get service health
//	@Tags		Health
//	@Success	200	{object}	ServiceResponse
//	@Router		/health [get]
func docGetServiceHealth() {}

// docGetDbHealth godoc
//
//	@Summary	Get database health
//	@Tags		Health
//	@Success	200		{object}	DbResponse
//	@Failure	default	{object}	lendpoint.ErrorResponse
//	@Router		/db_health [get]
func docGetDbHealth() {}

// docGetCacheHealth godoc
//
//	@Summary	Get cache health
//	@Tags		Health
//	@Success	200		{object}	CacheResponse
//	@Failure	default	{object}	lendpoint.ErrorResponse
//	@Router		/cache_health [get]
func docGetCacheHealth() {}
