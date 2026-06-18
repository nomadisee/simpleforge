package event

import (
	"simpleforge/locallib/localerr"
	"strings"
)

type InvalidEventBehavior string

const (
	InvalidEventBehaviorReject InvalidEventBehavior = "reject"
	InvalidEventBehaviorClamp  InvalidEventBehavior = "clamp"
	InvalidEventBehaviorRetire InvalidEventBehavior = "retire"
)

func (i InvalidEventBehavior) String() string {
	return string(i)
}

func NewInvalidEventBehavior(str string) (InvalidEventBehavior, error) {
	if strings.TrimSpace(str) == "" {
		return InvalidEventBehaviorReject, nil
	}

	behavior := InvalidEventBehavior(str)

	switch behavior {
	case InvalidEventBehaviorReject,
		InvalidEventBehaviorClamp,
		InvalidEventBehaviorRetire:
		return behavior, nil
	default:
		return "", localerr.Validation("invalid invalid_event_behavior", "use expected reject, clamp, or retire")
	}
}
