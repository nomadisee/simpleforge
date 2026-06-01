package player

import "github.com/google/uuid"

type PlayerStatEventId uuid.UUID

func (id PlayerStatEventId) UUID() uuid.UUID {
	return uuid.UUID(id)
}
