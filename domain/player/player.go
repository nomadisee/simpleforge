package player

import (
	"maps"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
)

type Player struct {
	Id      PlayerID
	Metrics map[generic.Name]metric.Metric
}

// Missing metric is considered less than the other player
func (p Player) IsGTEByMetricName(other Player, name generic.Name) bool {
	if p.Metrics[name] == nil { // if you don't have the metric, you can't be greater than or equal to the other player
		return false
	}

	if other.Metrics[name] == nil { // if the other player doesn't have the metric, you are greater than or equal to them
		return true
	}

	return p.Metrics[name].IsGTE(other.Metrics[name])
}

func ReconstitutePlayer(id PlayerID, metrics map[generic.Name]metric.Metric) Player {
	return Player{
		Id:      id,
		Metrics: maps.Clone(metrics),
	}
}
