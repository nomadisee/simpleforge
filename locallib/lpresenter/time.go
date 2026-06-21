package lpresenter

import "time"

func TimeToStr(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func TimeToStrPtr(tPtr *time.Time) *string {
	if tPtr == nil {
		return nil
	}

	t := *tPtr

	tStr := t.UTC().Format(time.RFC3339)

	return &tStr
}
