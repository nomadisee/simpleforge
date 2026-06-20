package event

import "simpleforge/locallib/localendpoint"

var _ = localendpoint.ErrorResponse{}

// docGetStatEvents godoc
//
//	@Summary	List player stat events
//	@Tags		Stat Events
//	@Param		tenant		path	string				true	"Tenant"
//	@Param		player_id	path	string				true	"Player ID"
//	@Param		request		body	GetStatEventsRequest	true	"Request body"
//	@Success	200			{object}	GetStatEventsResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id}/stat_events [post]
func docGetStatEvents() {}

// docDeleteStatEvent godoc
//
//	@Summary	Delete stat event
//	@Tags		Stat Events
//	@Param		tenant			path	string	true	"Tenant"
//	@Param		stat_event_id	query	string	true	"Stat event ID"
//	@Success	200				{object}	DeleteStatEventResponse
//	@Failure	default			{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/stat_event [delete]
func docDeleteStatEvent() {}
