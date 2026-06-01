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
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostStatEvent(createStatEventCommand),
		NewGetStatValue(getStatValueQuery),
		NewGetPlayerById(getPlayerByIdQuery),
		NewPostPlayer(createPlayerCommand),
		NewGetAttributeValue(getAttributeValueQuery),
	)
}
