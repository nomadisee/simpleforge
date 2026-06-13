package event

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(deleteStatEventCommand DeleteStatEventCommand) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewDeleteStatEvent(deleteStatEventCommand),
	)
}
