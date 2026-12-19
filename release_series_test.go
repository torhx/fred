package fred_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/talav/civil"

	"github.com/torhx/fred"
)

func TestClientReleaseSeries(t *testing.T) {
	t.Parallel()

	const catalog = `{"count":1,"seriess":[{
		"id":"JOBS","title":"Job openings",
		"realtime_start":"2024-04-02","realtime_end":"2024-04-02",
		"observation_start":"2024-01-01","observation_end":"2024-02-29",
		"frequency":"Monthly","frequency_short":"M",
		"units":"Thousands","units_short":"Thous.",
		"seasonal_adjustment":"Seasonally Adjusted","seasonal_adjustment_short":"SA",
		"last_updated":"2024-04-02 09:15:00-05",
		"popularity":42,"group_popularity":51,"notes":"Survey estimates."
	}]}`
	client := requestClient(t, "/fred/release/series", url.Values{"release_id": {"192"}, "offset": {"0"}}, http.StatusOK, catalog)

	series, err := client.ReleaseSeries(t.Context(), 192, fred.ReleaseSeriesParams{})
	require.NoError(t, err)
	require.Len(t, series, 1)
	s := series[0]
	assert.Equal(t, "JOBS", s.ID)
	assert.Equal(t, "Job openings", s.Title)
	day := date(t, "2024-04-02")
	assert.Equal(t, dateRange(t, day, day.AddDays(1)), s.RealTimePeriod)
	assert.Equal(t, dateRange(t, date(t, "2024-01-01"), date(t, "2024-03-01")), s.ObservationPeriod)
	assert.Equal(t, "Monthly", s.Frequency)
	assert.Equal(t, "M", s.FrequencyShort)
	assert.Equal(t, "Thousands", s.Units)
	assert.Equal(t, "Thous.", s.UnitsShort)
	assert.Equal(t, "Seasonally Adjusted", s.SeasonalAdjustment)
	assert.Equal(t, "SA", s.SeasonalAdjustmentShort)
	assert.Equal(t, "2024-04-02T09:15:00-05:00", s.LastUpdated.Format(time.RFC3339))
	assert.Equal(t, 42, s.Popularity)
	assert.Equal(t, 51, s.GroupPopularity)
	assert.Equal(t, new("Survey estimates."), s.Notes)
}

func TestClientReleaseSeriesFilters(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/release/series", url.Values{
		"release_id":        {"192"},
		"order_by":          {"title"},
		"sort_order":        {"desc"},
		"offset":            {"0"},
		"realtime_start":    {"2025-01-01"},
		"realtime_end":      {"2025-12-31"},
		"filter_variable":   {"frequency"},
		"filter_value":      {"Monthly"},
		"tag_names":         {"labor;new york"},
		"exclude_tag_names": {"county;discontinued"},
	}, http.StatusOK, `{"count":2,"seriess":[
		{"id":"B","title":"Second","realtime_start":"2025-01-01","realtime_end":"2025-12-31",
		 "observation_start":"2025-01-01","observation_end":"2025-11-01","last_updated":"2025-12-05 08:30:00-06"},
		{"id":"A","title":"First","realtime_start":"2025-01-01","realtime_end":"2025-12-31",
		 "observation_start":"2025-01-01","observation_end":"2025-12-01","last_updated":"2025-12-09 08:30:00-06"}
	]}`)

	period := dateRange(t, date(t, "2025-01-01"), date(t, "2026-01-01"))
	series, err := client.ReleaseSeries(t.Context(), 192, fred.ReleaseSeriesParams{
		RealTimePeriod: &period, OrderBy: new(fred.SeriesOrderByTitle), SortOrder: new(fred.SortDescending),
		Filter:   &fred.SeriesFilter{Variable: fred.FilterFrequency, Value: "Monthly"},
		TagNames: []string{"labor", "new york"}, ExcludeTagNames: []string{"county", "discontinued"},
	})
	require.NoError(t, err)
	require.Len(t, series, 2)
	assert.Equal(t, "B", series[0].ID)
	assert.Equal(t, "A", series[1].ID)
	assert.Equal(t, period, series[1].RealTimePeriod)
	assert.Nil(t, series[0].Notes)
}

func TestClientReleaseSeriesPage(t *testing.T) {
	t.Parallel()

	const valid = `{"count":45,"seriess":[{"id":"TEST",
		"realtime_start":"2025-03-10","realtime_end":"2025-03-10",
		"observation_start":"2025-03-01","observation_end":"2025-03-01",
		"last_updated":"2025-03-10 10:00:00-05"}]}`
	for _, tc := range []struct {
		// name describes the page returned at the requested offset.
		name string

		// body is a single FRED response.
		body string

		// wantError identifies the field that failed to decode.
		wantError string
	}{
		{"one page", valid, ""},
		{"invalid JSON", `{"seriess":[`, "decode page"},
		{"invalid real-time period", `{"seriess":[{"id":"A","realtime_start":"2024-02-02","realtime_end":"2024-02-01"}]}`, "real-time period"},
		{"invalid observation period", `{"seriess":[{"id":"B","realtime_start":"2024-03-02","realtime_end":"2024-03-02",
			"observation_start":"2024-02-02","observation_end":"2024-02-01"}]}`, "observation period"},
		{"missing last update", `{"seriess":[{"id":"C","realtime_start":"2024-03-02","realtime_end":"2024-03-02",
			"observation_start":"2024-02-01","observation_end":"2024-02-29"}]}`, "series C last update is missing"},
		{"invalid last update", `{"seriess":[{"id":"C","realtime_start":"2024-03-02","realtime_end":"2024-03-02",
			"observation_start":"2024-02-01","observation_end":"2024-02-29","last_updated":"invalid"}]}`, "series C last update"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := requestClient(t, "/fred/release/series", url.Values{
				"release_id": {"192"}, "offset": {"10"}, "limit": {"1"},
				"order_by": {"popularity"}, "sort_order": {"asc"},
			}, http.StatusOK, tc.body)

			series, err := client.ReleaseSeries(t.Context(), 192, fred.ReleaseSeriesParams{
				OrderBy: new(fred.SeriesOrderByPopularity), SortOrder: new(fred.SortAscending), Offset: new(10), Limit: new(1),
			})
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				assert.ErrorContains(t, err, "offset 10")
				assert.Nil(t, series)

				return
			}

			require.NoError(t, err)
			require.Len(t, series, 1)
			assert.Equal(t, "TEST", series[0].ID)
		})
	}
}

func TestClientReleaseSeriesInvalidRequest(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// releaseID selects the release.
		releaseID int64

		// params supply any additional input for this case.
		params fred.ReleaseSeriesParams

		// wantError identifies the invalid request field.
		wantError string
	}{
		{0, fred.ReleaseSeriesParams{}, "release ID must be positive"},
		{192, fred.ReleaseSeriesParams{ExcludeTagNames: []string{"county"}}, "excluded tags require tag names"},
		{192, fred.ReleaseSeriesParams{Filter: &fred.SeriesFilter{Variable: "frequncy", Value: "Monthly"}}, "invalid series filter variable"},
		{192, fred.ReleaseSeriesParams{Filter: &fred.SeriesFilter{Variable: fred.FilterUnits}}, "series filter value is required"},
		{192, fred.ReleaseSeriesParams{RealTimePeriod: &civil.DateRange{}}, "invalid real-time period"},
	} {
		t.Run(tc.wantError, func(t *testing.T) {
			t.Parallel()

			client := noRequestClient(t)

			series, err := client.ReleaseSeries(t.Context(), tc.releaseID, tc.params)
			require.ErrorContains(t, err, tc.wantError)
			assert.Nil(t, series)
		})
	}
}
