package filter

import "simpleforge/domain/generic"

type AttributeFilter struct {
	Name       string
	OptionName string
}

type StatFilter struct {
	Name string
	Min  *float64
	Max  *float64
}

type Pagination struct {
	Limit  int
	Offset int
}

type Filter struct {
	AttributeFilters [][]AttributeFilter
	StatFilters      []StatFilter
	Pagination       *Pagination
	Percentile       *generic.Percentile
}
