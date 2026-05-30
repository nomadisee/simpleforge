package metric

import "github.com/google/uuid"

type StatId uuid.UUID

func (id StatId) IsEmpty() bool {
	return id == StatId(uuid.Nil)
}

func (id StatId) UUID() uuid.UUID {
	return uuid.UUID(id)
}

func (id StatId) String() string {
	return uuid.UUID(id).String()
}
