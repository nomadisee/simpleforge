package ranking

import (
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
)

type Order string

const (
	HighestWins Order = "highest_wins"
	LowestWins  Order = "lowest_wins"
)

var (
	orders = []Order{HighestWins, LowestWins}
)

func NewOrder(s string) (Order, error) {
	order := Order(s)
	if !localslice.Has(orders, order) {
		return "", localerr.Validationf("order is not supported: %s", s)
	}

	return order, nil
}

func (o Order) String() string {
	return string(o)
}
