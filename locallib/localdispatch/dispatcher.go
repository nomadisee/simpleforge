package localdispatch

import (
	"context"
	"fmt"
)

type Dispatcher struct {
	listeners map[string][]func(context.Context, Event) error
}

func NewDispatcher() Dispatcher {
	return Dispatcher{
		listeners: make(map[string][]func(context.Context, Event) error),
	}
}

func Register[E Event](dispatcher Dispatcher, eventName string, handler Handler[E]) {
	dispatcher.listeners[eventName] = append(dispatcher.listeners[eventName],
		func(ctx context.Context, event Event) error {
			typedEvent, ok := event.(E)
			if !ok {
				return fmt.Errorf("localevent: wrong event type for %q", eventName)
			}

			return handler(ctx, typedEvent)
		},
	)
}

func Dispatch(ctx context.Context, dispatcher Dispatcher, event Event) error {
	for _, handler := range dispatcher.listeners[event.EventName()] {
		if err := handler(ctx, event); err != nil {
			return err
		}
	}

	return nil
}
