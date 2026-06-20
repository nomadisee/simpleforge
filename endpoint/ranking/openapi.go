package ranking

import "simpleforge/locallib/localendpoint"

var _ = localendpoint.ErrorResponse{}

// docPostRankings godoc
//
//	@Summary	Get rankings
//	@Tags		Rankings
//	@Param		tenant	path	string				true	"Tenant"
//	@Param		request	body	PostRankingsRequest	true	"Request body"
//	@Success	200		{object}	PostRankingsResponse
//	@Failure	default	{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/ranking [post]
func docPostRankings() {}
