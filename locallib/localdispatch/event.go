package localdispatch

type Event interface {
	EventName() string
}
