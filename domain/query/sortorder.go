package query

type SortOrder struct {
	asc bool
}

func NewAscOrder() SortOrder {
	return SortOrder{
		asc: true,
	}
}

func NewDescOrder() SortOrder {
	return SortOrder{
		asc: false,
	}
}

func (s SortOrder) IsAsc() bool {
	return s.asc
}

func (s SortOrder) IsDesc() bool {
	return !s.asc
}
