package dsig

import "time"

type fixedClock time.Time

func (c fixedClock) Now() time.Time {
	return time.Time(c)
}

func NewFakeClockAt(t time.Time) Clock {
	return fixedClock(t)
}
