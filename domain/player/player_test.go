package player

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"
	"testing"
)

func TestIsGTEByMetric(t *testing.T) {
	rankAttributeName := generic.Name("rank")
	ranks := localslice.Map(
		[]string{"diamond", "platinum", "gold", "silver", "bronze"},
		func(rank string) generic.Name {
			return generic.Name(rank)
		},
	)

	locationsAttributeName := generic.Name("location")
	locations := localslice.Map(
		[]string{"US", "EU", "ASIA"},
		func(rank string) generic.Name {
			return generic.Name(rank)
		},
	)

	locationsGroup, err := metric.NewGroup("locations", locations)
	if err != nil {
		t.Fail()
		return
	}

	rankGroup, err := metric.NewGroup("ranks", ranks)
	if err != nil {
		t.Fail()
		return
	}

	goldAttribute, ok := rankGroup.GetAttributeByName("gold")
	if !ok {
		t.Fail()
		return
	}

	bronzeAttribute, ok := rankGroup.GetAttributeByName("bronze")
	if !ok {
		t.Fail()
		return
	}

	usAttribute, ok := locationsGroup.GetAttributeByName("US")
	if !ok {
		t.Fail()
		return
	}

	tests := []struct {
		name    string
		metric  generic.Name
		result  bool
		playerA Player
		playerB Player
	}{
		{
			name:   "valid_metric_is_gte",
			metric: "rank",
			result: true,
			playerA: ReconstitutePlayer(
				PlayerID{},
				map[generic.Name]metric.Metric{
					rankAttributeName:      goldAttribute,
					locationsAttributeName: usAttribute,
				},
			),
			playerB: ReconstitutePlayer(
				PlayerID{},
				map[generic.Name]metric.Metric{
					rankAttributeName:      bronzeAttribute,
					locationsAttributeName: usAttribute,
				},
			),
		},
		{
			name:   "valid_metric_is_not_gte",
			metric: "rank",
			result: false,
			playerA: ReconstitutePlayer(
				PlayerID{},
				map[generic.Name]metric.Metric{
					rankAttributeName: bronzeAttribute,
				},
			),
			playerB: ReconstitutePlayer(
				PlayerID{},
				map[generic.Name]metric.Metric{
					rankAttributeName: goldAttribute,
				},
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.playerA.IsGTEByMetricName(tt.playerB, tt.metric) != tt.result {
				t.Fail()
				return
			}
			return
		})
	}
}
