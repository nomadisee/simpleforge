package filter

import (
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
)

type SortOrder string

const (
	Asc  SortOrder = "ASC"
	Desc SortOrder = "DESC"
)

var (
	sortOrders = []SortOrder{Asc, Desc}
)

func NewSortOrder(s string) (SortOrder, error) {
	sortOrder := SortOrder(s)
	if !localslice.Has(sortOrders, sortOrder) {
		return sortOrder, localerr.Validation("sort order is not supported", "use ASC or DESC")
	}

	return sortOrder, nil
}

func (s SortOrder) IsAsc() bool {
	return s == Asc
}

func (s SortOrder) IsDesc() bool {
	return s == Desc
}
