package player

import "github.com/google/uuid"

type PlayerID uuid.UUID

func (id PlayerID) UUID() uuid.UUID {
	return uuid.UUID(id)
}
