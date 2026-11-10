package models

import (
	"errors"
	"slices"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/reports"
)

var ErrReportFilter = errors.New("choose a supported report, activity type, grouping, time basis, timezone and date range")

type ReportRequest struct {
	PageRequest

	Report    string   `query:"report"         default:"summary"                                                                                              enum:"summary,average-heart-rate,max-heart-rate,total-activity-time,total-distance,cycling-activities,total-ascent"`
	Sports    []string `query:"sports,explode" doc:"Activity types; omit to include all. Cycling Activities always restricts the selection to cycling types."`
	StartDate string   `query:"start_date"`
	EndDate   string   `query:"end_date"       doc:"Inclusive local calendar date."`
	Timezone  string   `query:"timezone"       default:"UTC"                                                                                                  maxLength:"100"`
	Interval  string   `query:"interval"       default:"year"                                                                                                 enum:"day,month,year"`
	TimeBasis string   `query:"time_basis"     default:"moving"                                                                                               enum:"moving,timer,elapsed"`
}

func (request ReportRequest) defaults() ReportRequest {
	if request.Report == "" {
		request.Report = "summary"
	}

	if request.Interval == "" {
		request.Interval = "year"
	}

	if request.TimeBasis == "" {
		request.TimeBasis = "moving"
	}

	if request.Timezone == "" {
		request.Timezone = "UTC"
	}

	return request
}

func (request ReportRequest) valid() bool {
	if !slices.Contains([]string{"summary", "average-heart-rate", "max-heart-rate", "total-activity-time", "total-distance", "cycling-activities", "total-ascent"}, request.Report) ||
		!slices.Contains([]string{"day", "month", "year"}, request.Interval) || !slices.Contains([]string{"moving", "timer", "elapsed"}, request.TimeBasis) || len(request.Sports) > len(activity.Sports()) {
		return false
	}

	for _, sport := range request.Sports {
		if !slices.Contains(activity.Sports(), activity.Sport(sport)) {
			return false
		}
	}

	return true
}

func (request ReportRequest) Prepare() (ReportRequest, reports.Grouping, error) {
	request = request.defaults()

	page, err := request.PageRequest.Prepare()
	if err != nil {
		return request, reports.Grouping{}, err
	}

	request.PageRequest = page
	if !request.valid() {
		return request, reports.Grouping{}, ErrReportFilter
	}

	location, err := time.LoadLocation(request.Timezone)
	if err != nil {
		return request, reports.Grouping{}, ErrReportFilter
	}

	group, err := request.grouping(location)

	return request, group, err
}

func (request ReportRequest) grouping(location *time.Location) (reports.Grouping, error) {
	group := reports.Grouping{Report: request.Report, Interval: request.Interval, TimeBasis: request.TimeBasis, Location: location}

	start, err := reportDate(request.StartDate, location)
	if err != nil {
		return group, err
	}

	end, err := reportDate(request.EndDate, location)
	if err != nil {
		return group, err
	}

	if !end.IsZero() {
		end = end.AddDate(0, 0, 1)
	}

	if !start.IsZero() && !end.IsZero() && !start.Before(end) {
		return group, ErrReportFilter
	}

	group.Start, group.End = start, end

	return group, nil
}

func reportDate(value string, location *time.Location) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}

	date, err := time.ParseInLocation(time.DateOnly, value, location)
	if err != nil || date.Year() < 1900 || date.Year() > 2200 {
		return time.Time{}, ErrReportFilter
	}

	return date, nil
}

type ReportData struct {
	reports.Result
	Pagination

	Entries   []reports.Entry `json:"entries"    nullable:"false"`
	TimeBasis string          `json:"time_basis"`
	Timezone  string          `json:"timezone"`
	Interval  string          `json:"interval"`
}

type ReportResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         ReportData
}

type ReportExportResponse struct {
	CacheControl       string `header:"Cache-Control"`
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	Body               []byte
}
