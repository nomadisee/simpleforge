package player

import "github.com/google/uuid"

type StatEventId uuid.UUID

func (id StatEventId) UUID() uuid.UUID {
	return uuid.UUID(id)
}
