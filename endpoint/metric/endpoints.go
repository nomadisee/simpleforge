package metric

import (
	"simpleforge/locallib/localdispatch"
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	dispatcher localdispatch.Dispatcher,
	createAttributeCommand UpsertAttributeCommand,
	getAttributeQuery GetAttributeByNameQuery,
	getAttributesQuery GetAttributesQuery,
	createStatCommand UpsertStatCommand,
	getStatByNameQuery GetStatByNameQuery,
	getStatsQuery GetStatsQuery,
	deleteAttributeCommand DeleteAttributeCommand,
	deleteStatCommand DeleteStatCommand,
) []localendpoint.Config {
	return localendpoint.Endpoints(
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
