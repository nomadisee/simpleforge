package metric

import "simpleforge/domain/generic"

type Metric interface { // a metric is just a >= ordering
	Name() generic.Name
	IsGTE(other Metric) bool
}
