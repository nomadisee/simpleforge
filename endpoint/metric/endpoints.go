package metric

import (
	"simpleforge/locallib/ldispatch"
	"simpleforge/locallib/lendpoint"
)

func Endpoints(
	dispatcher ldispatch.Dispatcher,
	createAttributeCommand UpsertAttributeCommand,
	getAttributeQuery GetAttributeByNameQuery,
	getAttributesQuery GetAttributesQuery,
	createStatCommand UpsertStatCommand,
	getStatByNameQuery GetStatByNameQuery,
	getStatsQuery GetStatsQuery,
	deleteAttributeCommand DeleteAttributeCommand,
	deleteStatCommand DeleteStatCommand,
) []lendpoint.Config {
	return lendpoint.Endpoints(
		NewPostAttribute(createAttributeCommand),
		NewGetAttributeByName(getAttributeQuery),
		NewGetAttributes(getAttributesQuery),
		NewPostStat(createStatCommand),
		NewGetStatByName(getStatByNameQuery),
		NewGetStats(getStatsQuery),
		NewDeleteAttribute(deleteAttributeCommand),
		NewDeleteStat(deleteStatCommand),
	)
}
