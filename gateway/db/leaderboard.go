package db

import (
	"simpleforge/domain/filter"
	"simpleforge/domain/generic"

	"github.com/google/uuid"
)

type PlayerMetricModel struct {
	PlayerId     string `conn:"player_id"`
	MetricName   string `conn:"metric_name"`
	MetricTypeId int    `conn:"metric_type_id"`

	Stat      generic.Number `conn:"value_stat"`
	Attribute generic.Name   `conn:"value_attribute"`

	AttributeId *string `conn:"attribute_id"`
}
type MetricModel struct {
}

type LeaderBoardDb struct {
}

func NewLeaderBoardDb() LeaderBoardDb {
	return LeaderBoardDb{}
}

func (db LeaderBoardDb) GetLeaders(query filter.Filter) (map[uuid.UUID][]PlayerMetricModel, error) {

	return nil, nil
}
