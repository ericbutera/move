package timestamp

import "time"

// Microseconds is the timestamp portion PostgreSQL can store. The companion
// Nanoseconds value retains its sub-microsecond remainder for exact round trips.
func Microseconds(instant *time.Time) *time.Time {
	if instant == nil {
		return nil
	}

	return new(instant.Truncate(time.Microsecond))
}

// Nanoseconds returns only the remaining 0-999 ns, preserving missing time as zero.
func Nanoseconds(instant *time.Time) int {
	if instant == nil {
		return 0
	}

	return instant.Nanosecond() % 1000
}

// RestoreTime combines the SQL timestamp and remainder, leaving missing time nil.
func RestoreTime(instant *time.Time, remainder int) *time.Time {
	if instant == nil {
		return nil
	}

	return new(instant.Add(time.Duration(remainder)).UTC())
}
