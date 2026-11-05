package recording

import "github.com/ericbutera/move/internal/activity"

// Session totals are native inputs to the ordinary summary stage, never copied from only the first leg.
func summarizeSessions(value *activity.Recording) {
	if len(value.Sessions) < 2 {
		return
	}

	rows := make([]activity.Metrics, 0, len(value.Sessions))
	for _, session := range value.Sessions {
		rows = append(rows, session.Metrics)
	}

	metrics := &value.Summary.Metrics
	aggregateMetrics(metrics, rows, "recorded-sessions", "session-timer-weighted", "session-max")

	for _, field := range []struct {
		name   string
		target **float64
		read   func(activity.Metrics) *float64
	}{
		{"moving", &metrics.Moving, func(m activity.Metrics) *float64 { return m.Moving }},
		{"ascent", &metrics.Ascent, func(m activity.Metrics) *float64 { return m.Ascent }},
		{"descent", &metrics.Descent, func(m activity.Metrics) *float64 { return m.Descent }},
	} {
		SetMetric(field.target, sumMetrics(rows, field.read), field.name, "recorded-sessions", metrics)
	}

	if value.Summary.StartedAt != nil && value.Summary.EndedAt != nil {
		SetMetric(&metrics.Elapsed, new(value.Summary.EndedAt.Sub(*value.Summary.StartedAt).Seconds()),
			"elapsed", "session-span", metrics)
	}
}
