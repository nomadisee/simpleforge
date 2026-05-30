package db

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/query"

	"github.com/google/uuid"
)

type PlayerMetricModel struct {
	PlayerId     string `conn:"player_id"`
	MetricName   string `conn:"metric_name"`
	MetricTypeId int    `conn:"metric_type_id"`

	Stat      generic.Number `conn:"value_stat"`
	Attribute generic.Name   `conn:"value_attribute"`

	AttributeGroupId *string `conn:"attribute_group_id"`
}
type MetricModel struct {
}

type LeaderBoardDb struct {
}

func NewLeaderBoardDb() LeaderBoardDb {
	return LeaderBoardDb{}
}

func (db LeaderBoardDb) GetLeaders(query query.Query) (map[uuid.UUID][]PlayerMetricModel, error) {

	return nil, nil
}
