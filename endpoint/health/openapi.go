package health

import "simpleforge/locallib/localendpoint"

var _ = localendpoint.ErrorResponse{}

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
//	@Failure	default	{object}	localendpoint.ErrorResponse
//	@Router		/db_health [get]
func docGetDbHealth() {}

// docGetCacheHealth godoc
//
//	@Summary	Get cache health
//	@Tags		Health
//	@Success	200		{object}	CacheResponse
//	@Failure	default	{object}	localendpoint.ErrorResponse
//	@Router		/cache_health [get]
func docGetCacheHealth() {}
