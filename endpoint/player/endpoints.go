package player

import (
	"simpleforge/locallib/lendpoint"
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
) []lendpoint.Config {
	return lendpoint.Endpoints(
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
