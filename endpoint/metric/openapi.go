package metric

import "simpleforge/locallib/localendpoint"

var _ = localendpoint.ErrorResponse{}

// docPostStat godoc
//
//	@Summary	Upsert stat
//	@Tags		Stats
//	@Param		tenant	path	string			true	"Tenant"
//	@Param		request	body	PostStatRequest	true	"Request body"
//	@Success	200		{object}	PostStatResponse
//	@Failure	default	{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/stat [post]
func docPostStat() {}

// docGetStatByName godoc
//
//	@Summary	Get stat
//	@Tags		Stats
//	@Param		tenant		path	string	true	"Tenant"
//	@Param		stat_name	query	string	true	"Stat name"
//	@Success	200			{object}	GetStatByNameResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/stat [get]
func docGetStatByName() {}

// docGetStats godoc
//
//	@Summary	List stats
//	@Tags		Stats
//	@Param		tenant	path	string	true	"Tenant"
//	@Success	200		{object}	GetStatsResponse
//	@Failure	default	{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/stats [get]
func docGetStats() {}

// docDeleteStat godoc
//
//	@Summary	Delete stat
//	@Tags		Stats
//	@Param		tenant		path	string	true	"Tenant"
//	@Param		stat_name	query	string	true	"Stat name"
//	@Success	200			{object}	DeleteStatResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/stat [delete]
func docDeleteStat() {}

// docPostAttribute godoc
//
//	@Summary	Upsert attribute
//	@Tags		Attributes
//	@Param		tenant	path	string				true	"Tenant"
//	@Param		request	body	PostAttributeRequest	true	"Request body"
//	@Success	200		{object}	PostAttributeResponse
//	@Failure	default	{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/attribute [post]
func docPostAttribute() {}

// docGetAttributeByName godoc
//
//	@Summary	Get attribute
//	@Tags		Attributes
//	@Param		tenant			path	string	true	"Tenant"
//	@Param		attribute_name	query	string	true	"Attribute name"
//	@Success	200				{object}	GetAttributeByNameResponse
//	@Failure	default			{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/attribute [get]
func docGetAttributeByName() {}

// docGetAttributes godoc
//
//	@Summary	List attributes
//	@Tags		Attributes
//	@Param		tenant	path	string	true	"Tenant"
//	@Success	200		{object}	GetAttributesResponse
//	@Failure	default	{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/attributes [get]
func docGetAttributes() {}

// docDeleteAttribute godoc
//
//	@Summary	Delete attribute
//	@Tags		Attributes
//	@Param		tenant			path	string	true	"Tenant"
//	@Param		attribute_name	query	string	true	"Attribute name"
//	@Success	200				{object}	DeleteAttributeResponse
//	@Failure	default			{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/attribute [delete]
func docDeleteAttribute() {}
