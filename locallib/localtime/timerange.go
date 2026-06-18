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
		return TimeRange{}, localerr.Validation("end time must be after start time", "ensure your end time is after your start time")
	}

	return TimeRange{
		startTime: startTime,
		endTime:   endTime,
	}, nil
}

func (t TimeRange) StartTime() time.Time {
	return t.startTime
}

func (t TimeRange) EndTime() *time.Time {
	return t.endTime
}

func ReconstituteTimeRange(startTime time.Time, endTime *time.Time) TimeRange {
	return TimeRange{
		startTime: startTime,
		endTime:   endTime,
	}
}
