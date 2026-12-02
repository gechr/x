package human

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const day = 24 * time.Hour

func TestFormatRelativeTime(t *testing.T) {
	now := time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		offset time.Duration
		want   string
	}{
		{0, "now"},
		{-4 * time.Second, "now"},
		{-5*time.Second + 1, "now"},
		{-5 * time.Second, "5 seconds ago"},
		{-44 * time.Second, "44 seconds ago"},
		{-44*time.Second - 500*time.Millisecond, "1 minute ago"},
		{-45 * time.Second, "1 minute ago"},
		{-89 * time.Second, "1 minute ago"},
		{-90 * time.Second, "2 minutes ago"},
		{-44 * time.Minute, "44 minutes ago"},
		{-45 * time.Minute, "1 hour ago"},
		{-89 * time.Minute, "1 hour ago"},
		{-90 * time.Minute, "2 hours ago"},
		{-21 * time.Hour, "21 hours ago"},
		{-22 * time.Hour, "1 day ago"},
		{-35 * time.Hour, "1 day ago"},
		{-36 * time.Hour, "2 days ago"},
		{-6 * day, "6 days ago"},
		{-6*day - 12*time.Hour, "1 week ago"},
		{-10 * day, "1 week ago"},
		{-11 * day, "2 weeks ago"},
		{-31 * day, "4 weeks ago"},
		{-32 * day, "1 month ago"},
		{-45 * day, "2 months ago"},
		{-314 * day, "10 months ago"},
		{-319 * day, "1 year ago"},
		{-547 * day, "1 year ago"},
		{-548 * day, "2 years ago"},
		{-70 * 365 * day, "70 years ago"},

		{4 * time.Second, "now"},
		{44 * time.Second, "in 44 seconds"},
		{90 * time.Second, "in 2 minutes"},
		{45 * time.Minute, "in 1 hour"},
		{22 * time.Hour, "in 1 day"},
		{36 * time.Hour, "in 2 days"},
		{11 * day, "in 2 weeks"},
		{45 * day, "in 2 months"},
		{548 * day, "in 2 years"},

		// Long half-unit cutoffs keep nanosecond precision.
		{315*day - 1, "in 10 months"},
		{315 * day, "in 1 year"},
		{547*day + 12*time.Hour - 1, "in 1 year"},
		{547*day + 12*time.Hour, "in 2 years"},
	}

	for _, tt := range tests {
		t.Run(tt.offset.String(), func(t *testing.T) {
			require.Equal(t, tt.want, FormatRelativeTime(now.Add(tt.offset), WithNow(now)))
		})
	}
}

func TestFormatRelativeTimeCompact(t *testing.T) {
	now := time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		offset time.Duration
		want   string
	}{
		{-2 * time.Second, "now"},
		{-10 * time.Second, "10s ago"},
		{-5 * time.Minute, "5m ago"},
		{-90 * time.Minute, "2h ago"},
		{-36 * time.Hour, "2d ago"},
		{-14 * day, "2w ago"},
		{-60 * day, "2mo ago"},
		{-800 * day, "2y ago"},
		{3 * time.Hour, "in 3h"},
	}

	for _, tt := range tests {
		t.Run(tt.offset.String(), func(t *testing.T) {
			got := FormatRelativeTime(now.Add(tt.offset), WithNow(now), WithCompact())
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFormatRelativeTimeCalendar(t *testing.T) {
	loc := time.FixedZone("UTC+2", 2*60*60)
	morning := time.Date(2025, time.May, 7, 8, 0, 0, 0, loc)
	evening := time.Date(2025, time.May, 7, 23, 0, 0, 0, loc)

	tests := []struct {
		name   string
		now    time.Time
		offset time.Duration
		want   string
	}{
		{
			"minutes across midnight",
			morning.Add(-8 * time.Hour),
			-10 * time.Minute,
			"10 minutes ago",
		},
		{"hours on previous date", morning, -21 * time.Hour, "21 hours ago"},
		{"previous date", morning, -22 * time.Hour, "yesterday"},
		{"early previous date", morning, -29 * time.Hour, "yesterday"},
		{"late date before previous", morning, -33 * time.Hour, "2 days ago"},
		{"same date", evening, -22 * time.Hour, "22 hours ago"},
		{"6 dates back", morning, -6 * day, "6 days ago"},
		{"7 dates back", morning, -6*day - 10*time.Hour, "1 week ago"},
		{"hours on next date", morning, 16 * time.Hour, "in 16 hours"},
		{"next date", morning, 22 * time.Hour, "tomorrow"},
		{"date after next", morning, 40 * time.Hour, "in 2 days"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatRelativeTime(tt.now.Add(tt.offset).UTC(), WithNow(tt.now), WithCalendar())
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFormatRelativeTimeCalendarCompact(t *testing.T) {
	now := time.Date(2025, time.May, 7, 8, 0, 0, 0, time.UTC)
	opts := []RelativeTimeOption{WithNow(now), WithCalendar(), WithCompact()}

	require.Equal(t, "1d ago", FormatRelativeTime(now.Add(-29*time.Hour), opts...))
	require.Equal(t, "2d ago", FormatRelativeTime(now.Add(-33*time.Hour), opts...))
}

func TestFormatRelativeTimeCalendarDaylightSaving(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	// 2 November 2025 has 25 hours in New York.
	now := time.Date(2025, time.November, 2, 23, 30, 0, 0, loc)
	opts := []RelativeTimeOption{WithNow(now), WithCalendar()}

	require.Equal(t, "24 hours ago", FormatRelativeTime(now.Add(-24*time.Hour), opts...))
	require.Equal(t, "yesterday", FormatRelativeTime(now.Add(-25*time.Hour), opts...))

	// 9 March 2025 has 23 hours in New York, so 23h45m can span 2 midnights.
	now = time.Date(2025, time.March, 10, 0, 30, 0, 0, loc)
	event := now.Add(-23*time.Hour - 45*time.Minute).UTC()
	require.Equal(t, "2 days ago", FormatRelativeTime(event, WithNow(now), WithCalendar()))
	require.Equal(t, "1 day ago", FormatRelativeTime(event, WithNow(now)))
}

func TestFormatRelativeTimeBeyondDuration(t *testing.T) {
	now := time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		t    time.Time
		want string
	}{
		{"500 years ahead", now.AddDate(500, 0, 0), "in 500 years"},
		{"300 years back", now.AddDate(-300, 0, 0), "300 years ago"},
		{"rounds down", now.AddDate(-400, 7, 0), "399 years ago"},
		{"rounds up", now.AddDate(-400, 5, 0), "400 years ago"},
		{"zero time", time.Time{}, "2024 years ago"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, FormatRelativeTime(tt.t, WithNow(now)))
		})
	}

	// Each year has one rounding point, whatever the leap days and timezone.
	now = time.Date(1700, time.July, 1, 13, 0, 0, 0, time.UTC)
	event := time.Date(2304, time.January, 1, 0, 0, 0, 0, time.UTC)
	require.Equal(t, "in 604 years", FormatRelativeTime(event.Add(-1), WithNow(now)))
	require.Equal(t, "in 604 years", FormatRelativeTime(event, WithNow(now)))
	require.Equal(
		t,
		"in 604 years",
		FormatRelativeTime(event.In(time.FixedZone("UTC-1", -60*60)), WithNow(now)),
	)
}

func TestFormatRelativeTimeNowThreshold(t *testing.T) {
	now := time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		threshold time.Duration
		offset    time.Duration
		want      string
	}{
		{40 * time.Second, -39 * time.Second, "now"},
		{40 * time.Second, -40 * time.Second, "40 seconds ago"},
		{2 * time.Minute, 90 * time.Second, "now"},
		{2 * time.Minute, 2 * time.Minute, "in 2 minutes"},
		{0, 0, "now"},
		{0, -400 * time.Millisecond, "now"},
		{0, -time.Second, "1 second ago"},
	}

	for _, tt := range tests {
		t.Run(tt.threshold.String()+"/"+tt.offset.String(), func(t *testing.T) {
			got := FormatRelativeTime(
				now.Add(tt.offset),
				WithNow(now),
				WithNowThreshold(tt.threshold),
			)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFormatRelativeTimeDefaultNow(t *testing.T) {
	require.Equal(t, "now", FormatRelativeTime(time.Now().Add(2*time.Second)))
	require.Equal(t, "2 hours ago", FormatRelativeTime(time.Now().Add(-2*time.Hour)))
}
