package human

import "time"

// RelativeTimeOption configures [FormatRelativeTime].
type RelativeTimeOption func(*relativeTimeConfig)

const defaultNowThreshold = 5 * time.Second

type relativeTimeConfig struct {
	now          time.Time
	nowThreshold time.Duration
	calendar     bool
	compact      bool
}

// WithNow formats relative to `now` instead of the current time.
func WithNow(now time.Time) RelativeTimeOption {
	return func(c *relativeTimeConfig) { c.now = now }
}

// WithNowThreshold reads times less than `threshold` from now as "now",
// instead of the default 5 seconds. A time that rounds to 0 seconds always
// reads "now".
func WithNowThreshold(threshold time.Duration) RelativeTimeOption {
	return func(c *relativeTimeConfig) { c.nowThreshold = threshold }
}

// WithCompact uses short unit suffixes, such as "5m ago" or "in 2d".
func WithCompact() RelativeTimeOption {
	return func(c *relativeTimeConfig) { c.compact = true }
}

// WithCalendar counts days in calendar dates in the timezone of `now`, and
// reads "yesterday" or "tomorrow" for 1 date away. It only changes times that
// would otherwise read in days: a time on the same date stays in hours, and 7
// dates away reads "1 week".
func WithCalendar() RelativeTimeOption {
	return func(c *relativeTimeConfig) { c.calendar = true }
}
