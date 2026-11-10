package reports

func sum(metric *Metric, value *float64) {
	if value == nil {
		return
	}

	if metric.Value == nil {
		metric.Value = new(float64)
	}

	*metric.Value += *value
	metric.Known++
}

func add(totals *Totals, entry Entry, basis string) {
	totals.Activities++
	sum(&totals.Distance, entry.Distance)
	sum(&totals.Ascent, entry.Ascent)
	sum(&totals.Time, entry.Duration(basis))
	sum(&totals.AverageHR, entry.AverageHR)

	if entry.MaxHR != nil {
		if totals.MaxHR.Value == nil || *entry.MaxHR > *totals.MaxHR.Value {
			totals.MaxHR.Value = new(*entry.MaxHR)
		}

		totals.MaxHR.Known++
	}
}

func mean(metric Metric) Metric {
	if metric.Known == 0 {
		return Metric{}
	}

	return Metric{Value: new(*metric.Value / float64(metric.Known)), Known: metric.Known}
}

func (totals Totals) Finish() Totals {
	totals.AverageDistance = mean(totals.Distance)
	totals.AverageHR = mean(totals.AverageHR)

	return totals
}
