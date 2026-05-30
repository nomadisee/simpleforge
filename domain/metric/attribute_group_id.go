package metric

import "github.com/google/uuid"

type GroupId uuid.UUID

func (id GroupId) IsEmpty() bool {
	return id == GroupId(uuid.Nil)
}

func (id GroupId) UUID() uuid.UUID {
	return uuid.UUID(id)
}

func (id GroupId) String() string {
	return uuid.UUID(id).String()
}
