package human

import (
	"math"
	"strconv"
	"time"
)

// Time arithmetic constants.
const (
	SecondsPerMinute = 60

	MinutesPerHour = 60

	HoursPerDay = 24

	DaysPerWeek  = 7
	DaysPerMonth = 30
	DaysPerYear  = 365

	WeeksPerMonth = 4
	WeeksPerYear  = 52

	MonthsPerYear = 12
)

// Rounded amounts at which [FormatRelativeTime] moves up to the next unit.
const (
	minutesAtSeconds = 45 // 45 seconds reads "1 minute"
	hoursAtMinutes   = 45 // 45 minutes reads "1 hour"
	daysAtHours      = 22 // 22 hours reads "1 day"
	yearsAtMonths    = 11 // 11 months reads "1 year"
)

type timeUnit int

const (
	unitSecond timeUnit = iota
	unitMinute
	unitHour
	unitDay
	unitWeek
	unitMonth
	unitYear
)

var timeUnitNames = [...]struct{ singular, plural, short string }{
	unitSecond: {"second", "seconds", "s"},
	unitMinute: {"minute", "minutes", "m"},
	unitHour:   {"hour", "hours", "h"},
	unitDay:    {"day", "days", "d"},
	unitWeek:   {"week", "weeks", "w"},
	unitMonth:  {"month", "months", "mo"},
	unitYear:   {"year", "years", "y"},
}

// FormatRelativeTime formats `t` relative to the current time, such as "now",
// "5 minutes ago" or "in 2 days". Under 5 seconds reads "now". Otherwise it
// rounds to the nearest whole unit and moves up a unit early: 45 seconds reads
// "1 minute", 45 minutes "1 hour", 22 hours "1 day", 11 months "1 year". Pass
// [WithNow], [WithNowThreshold], [WithCompact] or [WithCalendar] to change this.
func FormatRelativeTime(t time.Time, opts ...RelativeTimeOption) string {
	cfg := relativeTimeConfig{now: time.Now(), nowThreshold: defaultNowThreshold}
	for _, opt := range opts {
		opt(&cfg)
	}

	d := cfg.now.Sub(t)
	future := d < 0
	d = d.Abs()
	n, unit := relativeUnit(d)
	if d < cfg.nowThreshold || n == 0 {
		return "now"
	}
	if d == math.MaxInt64 {
		// Time.Sub saturates beyond ~292 years.
		n = yearsBetween(t, cfg.now)
	}
	if cfg.calendar && unit == unitDay {
		n, unit = calendarUnit(t, cfg.now, d)
		if n == 1 && unit == unitDay && !cfg.compact {
			if future {
				return "tomorrow"
			}
			return "yesterday"
		}
	}

	name := timeUnitNames[unit]
	var s string
	if cfg.compact {
		s = strconv.Itoa(n) + name.short
	} else {
		s = Pluralize(n, name.singular, name.plural)
	}
	if future {
		return "in " + s
	}
	return s + " ago"
}

// relativeUnit picks the unit for `d` and rounds `d` to it.
func relativeUnit(d time.Duration) (int, timeUnit) {
	const day = HoursPerDay * time.Hour
	seconds := roundTo(d, time.Second)
	minutes := roundTo(d, time.Minute)
	hours := roundTo(d, time.Hour)
	days := roundTo(d, day)
	weeks := roundTo(d, DaysPerWeek*day)
	months := roundTo(d, DaysPerMonth*day)
	years := roundTo(d, DaysPerYear*day)

	switch {
	case seconds < minutesAtSeconds:
		return int(seconds), unitSecond
	case minutes < hoursAtMinutes:
		return int(minutes), unitMinute
	case hours < daysAtHours:
		return int(hours), unitHour
	case days < DaysPerWeek:
		return int(days), unitDay
	case weeks <= WeeksPerMonth:
		return int(weeks), unitWeek
	case months < yearsAtMonths:
		return int(months), unitMonth
	default:
		return int(years), unitYear
	}
}

// calendarUnit recounts a day-sized gap in calendar dates in the timezone of
// `now`. A gap on the same date stays in hours, and 7 dates reads "1 week".
func calendarUnit(t, now time.Time, d time.Duration) (int, timeUnit) {
	days := int(dateOf(now).Sub(dateOf(t.In(now.Location()))) / (HoursPerDay * time.Hour))
	days = max(days, -days)
	switch {
	case days == 0:
		return int(roundTo(d, time.Hour)), unitHour
	case days >= DaysPerWeek:
		return 1, unitWeek
	default:
		return days, unitDay
	}
}

// dateOf returns midnight UTC on `t`'s calendar date, so subtracting two dates
// gives whole days regardless of daylight saving.
func dateOf(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// yearsBetween counts the years between `t` and `now`, rounded to the nearest
// year, for spans too long for a time.Duration. It rounds forward from the last
// full anniversary so each year has a single rounding point.
func yearsBetween(t, now time.Time) int {
	earlier, later := t.UTC(), now.UTC()
	if later.Before(earlier) {
		earlier, later = later, earlier
	}
	years := later.Year() - earlier.Year()
	anniversary := earlier.AddDate(years, 0, 0)
	if anniversary.After(later) {
		years--
		anniversary = earlier.AddDate(years, 0, 0)
	}
	const halfYear = DaysPerYear * HoursPerDay * time.Hour / 2
	if later.Sub(anniversary) >= halfYear {
		years++
	}
	return years
}

// roundTo returns `d` in whole units, rounding half up. It uses integer
// arithmetic so long spans keep nanosecond precision, and returns int64 so
// counts of small units cannot overflow on 32-bit platforms.
func roundTo(d, unit time.Duration) int64 {
	q, r := d/unit, d%unit
	if r >= unit-r {
		q++
	}
	return int64(q)
}
