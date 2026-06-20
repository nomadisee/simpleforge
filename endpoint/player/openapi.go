package player

import "simpleforge/locallib/localendpoint"

var _ = localendpoint.ErrorResponse{}

// docPostPlayer godoc
//
//	@Summary	Create player
//	@Tags		Players
//	@Param		tenant	path	string			true	"Tenant"
//	@Param		request	body	PostPlayerRequest	true	"Request body"
//	@Success	200		{object}	PostPlayerResponse
//	@Failure	default	{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player [post]
func docPostPlayer() {}

// docGetPlayerById godoc
//
//	@Summary	Get player
//	@Tags		Players
//	@Param		tenant		path	string	true	"Tenant"
//	@Param		player_id	path	string	true	"Player ID"
//	@Success	200			{object}	GetPlayerByIdResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id} [get]
func docGetPlayerById() {}

// docPutPlayer godoc
//
//	@Summary	Update player
//	@Tags		Players
//	@Param		tenant		path	string			true	"Tenant"
//	@Param		player_id	path	string			true	"Player ID"
//	@Param		request		body	PutPlayerRequest	true	"Request body"
//	@Success	200			{object}	PutPlayerResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id} [put]
func docPutPlayer() {}

// docDeletePlayer godoc
//
//	@Summary	Delete player
//	@Tags		Players
//	@Param		tenant		path	string	true	"Tenant"
//	@Param		player_id	path	string	true	"Player ID"
//	@Success	200			{object}	DeletePlayerResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id} [delete]
func docDeletePlayer() {}

// docPostStatEvent godoc
//
//	@Summary	Create stat event
//	@Tags		Stat Events
//	@Param		tenant		path	string				true	"Tenant"
//	@Param		player_id	path	string				true	"Player ID"
//	@Param		request		body	PostStatEventRequest	true	"Request body"
//	@Success	200			{object}	PostStatEventResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id}/stat_event [post]
func docPostStatEvent() {}

// docGetStatValue godoc
//
//	@Summary	Get player stat value
//	@Tags		Player Stats
//	@Param		tenant		path	string	true	"Tenant"
//	@Param		player_id	path	string	true	"Player ID"
//	@Param		stat_name	query	string	true	"Stat name"
//	@Success	200			{object}	GetStatValueResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id}/stat_value [get]
func docGetStatValue() {}

// docGetStatValues godoc
//
//	@Summary	List player stat values
//	@Tags		Player Stats
//	@Param		tenant		path	string	true	"Tenant"
//	@Param		player_id	path	string	true	"Player ID"
//	@Success	200			{object}	GetStatValuesResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id}/stat_values [get]
func docGetStatValues() {}

// docPostAttributeValue godoc
//
//	@Summary	Set player attribute value
//	@Tags		Player Attributes
//	@Param		tenant		path	string					true	"Tenant"
//	@Param		player_id	path	string					true	"Player ID"
//	@Param		request		body	PostAttributeValueRequest	true	"Request body"
//	@Success	200			{object}	PostAttributeValueResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id}/attribute_value [post]
func docPostAttributeValue() {}

// docGetAttributeValue godoc
//
//	@Summary	Get player attribute value
//	@Tags		Player Attributes
//	@Param		tenant			path	string	true	"Tenant"
//	@Param		player_id		path	string	true	"Player ID"
//	@Param		attribute_name	query	string	true	"Attribute name"
//	@Success	200				{object}	GetAttributeValueResponse
//	@Failure	default			{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id}/attribute_value [get]
func docGetAttributeValue() {}

// docGetAttributeValues godoc
//
//	@Summary	List player attribute values
//	@Tags		Player Attributes
//	@Param		tenant		path	string	true	"Tenant"
//	@Param		player_id	path	string	true	"Player ID"
//	@Success	200			{object}	GetAttributeValuesResponse
//	@Failure	default		{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id}/attribute_values [get]
func docGetAttributeValues() {}

// docDeleteAttributeValue godoc
//
//	@Summary	Delete player attribute value
//	@Tags		Player Attributes
//	@Param		tenant			path	string	true	"Tenant"
//	@Param		player_id		path	string	true	"Player ID"
//	@Param		attribute_name	query	string	true	"Attribute name"
//	@Success	200				{object}	DeleteAttributeValueResponse
//	@Failure	default			{object}	localendpoint.ErrorResponse
//	@Security	BearerAuth
//	@Router		/tenant/{tenant}/player/{player_id}/attribute_value [delete]
func docDeleteAttributeValue() {}
