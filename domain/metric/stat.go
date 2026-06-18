package metric

import (
	"math"
	"simpleforge/domain/generic"
	"simpleforge/locallib/localerr"
	"strings"

	"github.com/google/uuid"
)

type StatDto struct {
	Id       uuid.UUID
	Name     string
	MinValue float64
	MaxValue float64
}

type NewStatDto struct {
	Name     string
	MinValue *float64
	MaxValue *float64
}

type Stat struct {
	id         StatId
	name       generic.Name
	valueRange generic.NumberRange
}

func NewStat(dto NewStatDto) (Stat, error) {
	if strings.TrimSpace(dto.Name) == "" {
		return Stat{}, localerr.Validation("stat name cannot be empty", "use a name that is neither spaces nor \"\"")
	}

	if dto.MinValue == nil {
		floatMin := -math.MaxFloat64
		dto.MinValue = &floatMin
	}

	if dto.MaxValue == nil {
		floatMax := math.MaxFloat64
		dto.MaxValue = &floatMax
	}

	valueRange, err := generic.NewNumberRange(*dto.MinValue, *dto.MaxValue)
	if err != nil {
		return Stat{}, err
	}

	return Stat{
		id:         StatId(uuid.New()),
		name:       generic.Name(dto.Name),
		valueRange: valueRange,
	}, nil
}

func (s Stat) Id() StatId {
	return s.id
}

func (s Stat) Name() generic.Name {
	return s.name
}

func (s Stat) ValueRange() generic.NumberRange {
	return s.valueRange
}

func (s Stat) IsValidValue(value generic.Number) bool {
	return s.valueRange.Contains(value)
}

func (s Stat) Dto() StatDto {
	return StatDto{
		Id:       s.id.UUID(),
		Name:     string(s.name),
		MinValue: s.valueRange.Min(),
		MaxValue: s.valueRange.Max(),
	}
}

func ReconstituteStat(dto StatDto) Stat {
	return Stat{
		id:         StatId(dto.Id),
		name:       generic.Name(dto.Name),
		valueRange: generic.ReconstituteNumberRange(dto.MinValue, dto.MaxValue),
	}
}
