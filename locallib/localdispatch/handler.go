package localdispatch

import "context"

type Handler[E Event] func(context.Context, E) error
