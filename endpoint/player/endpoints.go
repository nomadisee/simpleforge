package player

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	createPlayerStatEventCommand CreatePlayerStatEventCommand,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostPlayerStatEvent(createPlayerStatEventCommand),
	)
}
