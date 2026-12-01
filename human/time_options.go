package human

import "time"

// TimeAgoOption configures [FormatTimeAgo] and [FormatTimeAgoFrom].
type TimeAgoOption func(*timeAgoConfig)

type timeAgoConfig struct {
	yesterdayThreshold time.Duration
}

// WithYesterdayThreshold makes past times from `threshold` old up to a week old
// count calendar dates in the timezone of `now`, capped at the number of full
// days elapsed, and read "yesterday" for 1 day. A threshold of 0 or less keeps
// the default of counting elapsed 24-hour days.
func WithYesterdayThreshold(threshold time.Duration) TimeAgoOption {
	return func(c *timeAgoConfig) { c.yesterdayThreshold = threshold }
}
