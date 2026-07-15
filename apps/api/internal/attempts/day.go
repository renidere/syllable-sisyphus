package attempts

import (
	"errors"
	"time"
)

// ErrInvalidDay is returned when a day string is not a valid "YYYY-MM-DD" date.
var ErrInvalidDay = errors.New("invalid day")

// dayLayout is the calendar-date format the progress query accepts.
const dayLayout = "2006-01-02"

// DayRange parses day ("YYYY-MM-DD") into the UTC [start, end) window covering that
// calendar day (midnight..+24h). An empty day defaults to today in UTC. The window
// is UTC, so it will not exactly match a client's local midnight — the client sends
// its own local calendar date to keep "today" correct (documented in the plan).
func DayRange(day string) (start, end time.Time, err error) {
	if day == "" {
		now := time.Now().UTC()
		start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		return start, start.Add(24 * time.Hour), nil
	}
	start, err = time.ParseInLocation(dayLayout, day, time.UTC)
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidDay
	}
	return start, start.Add(24 * time.Hour), nil
}
