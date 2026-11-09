package segment

import "time"

// ProgressWindow describes UTC calendar periods over saved segment results.
type ProgressWindow struct {
	Range, Grain, Date, FromDate, ThroughDate, PreviousDate, NextDate string
	From, To                                                          time.Time
}

func NewProgressWindow(mode, date string, now time.Time) (ProgressWindow, error) {
	if mode == "" {
		mode = "all"
	}

	if date == "" {
		date = now.UTC().Format(time.DateOnly)
	}

	anchor, err := time.Parse(time.DateOnly, date)
	if err != nil || anchor.Year() < 1900 || anchor.Year() > 9998 {
		return ProgressWindow{}, ErrInvalid
	}

	window := ProgressWindow{Range: mode, Date: date}
	switch mode {
	case "all":
		window.Grain = "year"

		return window, nil
	case "year":
		window.Grain = "month"
		window.From = time.Date(anchor.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		window.To = window.From.AddDate(1, 0, 0)
		window.PreviousDate = window.From.AddDate(-1, 0, 0).Format(time.DateOnly)
		window.NextDate = window.To.Format(time.DateOnly)
	case "six_months":
		window.Grain = "week"
		week := progressWeek(anchor)
		window.To = week.AddDate(0, 0, 7)
		window.From = window.To.AddDate(0, 0, -26*7)
		window.PreviousDate = week.AddDate(0, 0, -26*7).Format(time.DateOnly)
		window.NextDate = week.AddDate(0, 0, 26*7).Format(time.DateOnly)
	case "month":
		window.Grain = "effort"
		window.From = time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, time.UTC)
		window.To = window.From.AddDate(0, 1, 0)
		window.PreviousDate = window.From.AddDate(0, -1, 0).Format(time.DateOnly)
		window.NextDate = window.To.Format(time.DateOnly)
	case "week", "day":
		window.Grain = "effort"
		window.From = anchor
		days := 1

		if mode == "week" {
			window.From = progressWeek(anchor)
			days = 7
		}

		window.To = window.From.AddDate(0, 0, days)
		window.PreviousDate = window.From.AddDate(0, 0, -days).Format(time.DateOnly)
		window.NextDate = window.To.Format(time.DateOnly)
	default:
		return ProgressWindow{}, ErrInvalid
	}

	window.PreviousDate = progressNavigationDate(window.PreviousDate)
	window.NextDate = progressNavigationDate(window.NextDate)
	window.FromDate = window.From.Format(time.DateOnly)
	window.ThroughDate = window.To.AddDate(0, 0, -1).Format(time.DateOnly)

	return window, nil
}

func progressWeek(instant time.Time) time.Time {
	day := time.Date(instant.UTC().Year(), instant.UTC().Month(), instant.UTC().Day(), 0, 0, 0, 0, time.UTC)

	return day.AddDate(0, 0, -(int(day.Weekday())+6)%7)
}

func progressNavigationDate(date string) string {
	instant, err := time.Parse(time.DateOnly, date)
	if err != nil || instant.Year() < 1900 || instant.Year() > 9998 {
		return ""
	}

	return date
}
