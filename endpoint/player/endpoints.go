package player

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	createStatEventCommand CreateStatEventCommand,
	getStatValueQuery GetStatValueQuery,
	getPlayerByIdQuery GetPlayerByIdQuery,
	createPlayerCommand CreatePlayerCommand,
	getAttributeValueQuery GetAttributeValueQuery,
	createAttributeValueCommand CreateAttributeValueCommand,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostStatEvent(createStatEventCommand),
		NewGetStatValue(getStatValueQuery),
		NewGetPlayerById(getPlayerByIdQuery),
		NewPostPlayer(createPlayerCommand),
		NewGetAttributeValue(getAttributeValueQuery),
		NewPostAttributeValue(createAttributeValueCommand),
	)
}
