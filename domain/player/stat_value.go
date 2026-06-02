package player

import (
	"github.com/google/uuid"
)

type StatValueDto struct {
	PlayerId uuid.UUID
	StatName string
	Value    float64
}
