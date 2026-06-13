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
	upsertAttributeValueCommand UpsertAttributeValueCommand,
	getAttributeValuesQuery GetAttributeValuesQuery,
	getStatValuesQuery GetStatValuesQuery,
	updatePlayerCommand UpdatePlayerCommand,
	deletePlayerCommand DeletePlayerCommand,
	deleteAttributeValueCommand DeleteAttributeValueCommand,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostStatEvent(createStatEventCommand),
		NewGetStatValue(getStatValueQuery),
		NewGetPlayerById(getPlayerByIdQuery),
		NewPostPlayer(createPlayerCommand),
		NewGetAttributeValue(getAttributeValueQuery),
		NewPostAttributeValue(upsertAttributeValueCommand),
		NewGetAttributeValues(getAttributeValuesQuery),
		NewGetStatValues(getStatValuesQuery),
		NewPutPlayer(updatePlayerCommand),
		NewDeletePlayer(deletePlayerCommand),
		NewDeleteAttributeValue(deleteAttributeValueCommand),
	)
}
