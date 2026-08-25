package clock

import "time"

type Clock struct {
	Location *time.Location
}

func New() Clock {
	return Clock{Location: time.UTC}
}

func (c Clock) Now() time.Time {
	if c.Location == nil {
		return time.Now().UTC()
	}
	return time.Now().In(c.Location)
}

func (c Clock) Since(start time.Time) time.Duration {
	return c.Now().Sub(start)
}

func (c Clock) Add(start time.Time, amount time.Duration) time.Time {
	return start.Add(amount)
}

func (c Clock) DateLabel(value time.Time) string {
	return value.In(c.Location).Format("2006-01-02")
}
