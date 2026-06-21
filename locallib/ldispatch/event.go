package ldispatch

type Event interface {
	EventName() string
}
