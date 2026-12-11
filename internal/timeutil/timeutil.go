package timeutil

import (
	"fmt"
	"time"
	_ "time/tzdata"
)

const DateLayout = "2006-01-02"

type Clock struct {
	loc *time.Location
}

func NewClock(tzName string) (*Clock, error) {
	if tzName == "" {
		tzName = "Asia/Jakarta"
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return nil, fmt.Errorf("load timezone %q: %w", tzName, err)
	}
	return &Clock{loc: loc}, nil
}

func (c *Clock) Location() *time.Location {
	return c.loc
}

func (c *Clock) Now() time.Time {
	return time.Now().In(c.loc)
}

func (c *Clock) Today() time.Time {
	return c.DateOnly(c.Now())
}

func (c *Clock) DateOnly(t time.Time) time.Time {
	inLoc := t.In(c.loc)
	return time.Date(inLoc.Year(), inLoc.Month(), inLoc.Day(), 0, 0, 0, 0, c.loc)
}

func (c *Clock) ParseDate(s string) (time.Time, error) {
	t, err := time.ParseInLocation(DateLayout, s, c.loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q (expected YYYY-MM-DD): %w", s, err)
	}
	return c.DateOnly(t), nil
}

func FormatDate(t time.Time) string {
	return t.Format(DateLayout)
}

// StartOfWeek returns Monday 00:00:00 of the week containing t.
func (c *Clock) StartOfWeek(t time.Time) time.Time {
	d := c.DateOnly(t)
	offset := (int(d.Weekday()) + 6) % 7 // Monday = 0, Sunday = 6
	return d.AddDate(0, 0, -offset)
}

func (c *Clock) EndOfWeek(t time.Time) time.Time {
	return c.StartOfWeek(t).AddDate(0, 0, 6)
}

func (c *Clock) StartOfMonth(t time.Time) time.Time {
	inLoc := t.In(c.loc)
	return time.Date(inLoc.Year(), inLoc.Month(), 1, 0, 0, 0, 0, c.loc)
}

func (c *Clock) EndOfMonth(t time.Time) time.Time {
	return c.StartOfMonth(t).AddDate(0, 1, -1)
}

// StartOfQuarter returns the first day of Q1 (Jan), Q2 (Apr), Q3 (Jul), or Q4 (Oct).
func (c *Clock) StartOfQuarter(t time.Time) time.Time {
	inLoc := t.In(c.loc)
	quarterStartMonth := ((inLoc.Month()-1)/3)*3 + 1
	return time.Date(inLoc.Year(), quarterStartMonth, 1, 0, 0, 0, 0, c.loc)
}

func (c *Clock) EndOfQuarter(t time.Time) time.Time {
	return c.StartOfQuarter(t).AddDate(0, 3, -1)
}

func (c *Clock) PeriodRange(granularity string, anchor time.Time) (time.Time, time.Time, string, error) {
	d := c.DateOnly(anchor)
	switch granularity {
	case "daily":
		return d, d, FormatDate(d), nil
	case "weekly":
		start := c.StartOfWeek(d)
		end := c.EndOfWeek(d)
		year, week := start.ISOWeek()
		return start, end, fmt.Sprintf("%04d-W%02d", year, week), nil
	case "monthly":
		start := c.StartOfMonth(d)
		end := c.EndOfMonth(d)
		return start, end, fmt.Sprintf("%04d-%02d", start.Year(), start.Month()), nil
	case "quarterly":
		start := c.StartOfQuarter(d)
		end := c.EndOfQuarter(d)
		q := (int(start.Month())-1)/3 + 1
		return start, end, fmt.Sprintf("%04d-Q%d", start.Year(), q), nil
	default:
		return time.Time{}, time.Time{}, "", fmt.Errorf("unsupported granularity %q", granularity)
	}
}
