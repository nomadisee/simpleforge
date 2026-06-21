package event

import (
	"simpleforge/locallib/lendpoint"
)

func Endpoints(
	deleteStatEventCommand DeleteStatEventCommand,
	getStatEventsQuery GetStatEventsQuery,
) []lendpoint.Config {
	return lendpoint.Endpoints(
		NewDeleteStatEvent(deleteStatEventCommand),
		NewGetStatEvents(getStatEventsQuery),
	)
}
