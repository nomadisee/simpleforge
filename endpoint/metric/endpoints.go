package metric

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	createAttributeCommand CreateAttributeCommand,
	getAttributeQuery GetAttributeByNameQuery,
	getAttributesQuery GetAttributesQuery,
	createStatCommand UpsertStatCommand,
	getStatByNameQuery GetStatByNameQuery,
	getStatsQuery GetStatsQuery,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostAttribute(createAttributeCommand),
		NewGetAttributeByName(getAttributeQuery),
		NewGetAttributes(getAttributesQuery),
		NewPostStat(createStatCommand),
		NewGetStatByName(getStatByNameQuery),
		NewGetStats(getStatsQuery),
	)
}
