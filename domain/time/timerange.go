package time

import "time"

type TimeRange struct {
	StartTime, EndTime time.Time
}

func (tr TimeRange) IsCurrent() bool {
	timeNow := time.Now()
	return (timeNow.Equal(tr.StartTime) || timeNow.After(tr.StartTime)) &&
		(timeNow.Before(tr.EndTime) || timeNow.Equal(tr.EndTime))
}
