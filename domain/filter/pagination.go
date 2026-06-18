package filter

import (
	"fmt"
	"simpleforge/locallib/localerr"
)

type Pagination struct {
	limit  int
	offset int
}

func NewPagination(limit, offset int) (Pagination, error) {
	if limit == 0 {
		return Pagination{}, localerr.Validation("limit must be greater than 0", "consider not using pagination, retrieving all data, or a reasonable limit like 100")
	}

	if offset < 0 {
		return Pagination{}, localerr.Validation(
			"offset must be greater than or equal to 0",
			fmt.Sprintf("consider not using pagination, retrieving all data, or a 0 offset to retrieve the first %d", limit),
		)
	}

	return Pagination{
		limit:  limit,
		offset: offset,
	}, nil
}

func (p Pagination) Limit() int {
	return p.limit
}

func (p Pagination) Offset() int {
	return p.offset
}
