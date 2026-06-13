package event

import (
	"time"

	"github.com/google/uuid"
)

type StatEventSearchDto struct {
	Id        uuid.UUID
	PlayerId  uuid.UUID
	StatName  string
	Value     float64
	CreatedAt time.Time
}
