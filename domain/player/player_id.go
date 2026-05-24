package player

import "github.com/google/uuid"

type PlayerID uuid.UUID

func (pid PlayerID) String() string {
	return uuid.UUID(pid).String()
}
