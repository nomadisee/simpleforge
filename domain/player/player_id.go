package player

import "github.com/google/uuid"

type PlayerId uuid.UUID

func (id PlayerId) UUID() uuid.UUID {
	return uuid.UUID(id)
}
