package event

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	deleteStatEventCommand DeleteStatEventCommand,
	getStatEventsQuery GetStatEventsQuery,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewDeleteStatEvent(deleteStatEventCommand),
		NewGetStatEvents(getStatEventsQuery),
	)
}
