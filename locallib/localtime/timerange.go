package localtime

import (
	"simpleforge/locallib/localerr"
	"time"
)

type TimeRange struct {
	startTime time.Time
	endTime   *time.Time
}

func NewTimeRange(startTime time.Time, endTime *time.Time) (TimeRange, error) {
	if endTime != nil && endTime.Before(startTime) {
		return TimeRange{}, localerr.Validation("end time must be after start time")
	}

	return TimeRange{
		startTime: startTime,
		endTime:   endTime,
	}, nil
}
