package localevent

import (
	"context"
	"fmt"
)

type Registry struct {
	listeners map[string][]func(context.Context, Event) error
}

func NewBus() *Registry {
	return &Registry{
		listeners: make(map[string][]func(context.Context, Event) error),
	}
}

func Register[E Event](registry Registry, eventName string, handler Handler[E]) {
	registry.listeners[eventName] = append(registry.listeners[eventName],
		func(ctx context.Context, event Event) error {
			typedEvent, ok := event.(E)
			if !ok {
				return fmt.Errorf("localevent: wrong event type for %q", eventName)
			}

			return handler(ctx, typedEvent)
		},
	)
}

func Dispatch(ctx context.Context, registry *Registry, event Event) error {
	for _, handler := range registry.listeners[event.EventName()] {
		if err := handler(ctx, event); err != nil {
			return err
		}
	}

	return nil
}
