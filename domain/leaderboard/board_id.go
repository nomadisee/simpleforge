package leaderboard

import "github.com/google/uuid"

type BoardID uuid.UUID

func (id BoardID) UUID() uuid.UUID {
	return uuid.UUID(id)
}
