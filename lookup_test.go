package fred_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/talav/civil"

	"github.com/torhx/fred"
)

func TestClientRelease(t *testing.T) {
	t.Parallel()

	const body = `{"releases":[
		{"id":42,"name":"Old title","realtime_start":"2024-01-01","realtime_end":"2024-02-29"},
		{"id":42,"name":"New title","realtime_start":"2024-03-01","realtime_end":"2024-03-31"}
	]}`
	client := requestClient(t, "/fred/release", url.Values{
		"release_id":     {"42"},
		"realtime_start": {"2024-01-01"},
		"realtime_end":   {"2024-03-31"},
	}, http.StatusOK, body)

	start, change, end := date(t, "2024-01-01"), date(t, "2024-03-01"), date(t, "2024-04-01")
	entries, err := client.Release(t.Context(), 42, fred.ReleaseParams{RealTimePeriod: new(dateRange(t, start, end))})
	require.NoError(t, err)
	assert.Equal(t, []fred.Release{
		{ID: 42, Name: "Old title", RealTimePeriod: dateRange(t, start, change)},
		{ID: 42, Name: "New title", RealTimePeriod: dateRange(t, change, end)},
	}, entries)
}

func TestClientSeries(t *testing.T) {
	t.Parallel()

	const series = `{"seriess":[{
		"id":"JOBS","title":"Job openings",
		"realtime_start":"2024-04-02","realtime_end":"2024-04-02",
		"observation_start":"2024-01-01","observation_end":"2024-02-29",
		"last_updated":"2024-04-02 09:15:00-05"
	}]}`
	client := requestClient(t, "/fred/series", url.Values{"series_id": {"JOBS"}}, http.StatusOK, series)

	rows, err := client.Series(t.Context(), " JOBS ", fred.SeriesParams{})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "Job openings", rows[0].Title)
	assert.Equal(t, dateRange(t, date(t, "2024-01-01"), date(t, "2024-03-01")), rows[0].ObservationPeriod)
}

func TestClientSeriesRelease(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/series/release", url.Values{
		"series_id": {"JOBS"}, "realtime_start": {"2024-04-02"}, "realtime_end": {"2024-04-02"},
	}, http.StatusOK, `{"releases":[{"id":42,"name":"Jobs survey","realtime_start":"2024-04-02","realtime_end":"2024-04-02"}]}`)
	day := date(t, "2024-04-02")
	period := dateRange(t, day, day.AddDays(1))
	entries, err := client.SeriesRelease(t.Context(), "JOBS", fred.SeriesReleaseParams{RealTimePeriod: &period})
	require.NoError(t, err)
	assert.Equal(t, []fred.Release{{ID: 42, Name: "Jobs survey", RealTimePeriod: period}}, entries)
}

func TestClientLookupInvalidRequest(t *testing.T) {
	t.Parallel()

	client := noRequestClient(t)

	releases, err := client.Release(t.Context(), 0, fred.ReleaseParams{})
	require.ErrorContains(t, err, "release ID must be positive")
	assert.Nil(t, releases)

	series, err := client.Series(t.Context(), "  ", fred.SeriesParams{})
	require.ErrorContains(t, err, "series ID is required")
	assert.Nil(t, series)

	releases, err = client.SeriesRelease(t.Context(), "JOBS", fred.SeriesReleaseParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	assert.Nil(t, releases)
}

func TestClientLookupResponse(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name describes the lookup outcome.
		name string

		// status is the HTTP status returned by FRED.
		status int

		// body is the complete lookup response.
		body string

		// wantError is empty for successful lookups.
		wantError string
	}{
		{"no entries", http.StatusOK, `{"releases":[]}`, ""},
		{"invalid JSON", http.StatusOK, `{"releases":[`, "decode page"},
		{"request failed", http.StatusBadRequest, "", "HTTP 400"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := requestClient(t, "/fred/series/release", url.Values{"series_id": {"JOBS"}}, tc.status, tc.body)
			rows, err := client.SeriesRelease(t.Context(), "JOBS", fred.SeriesReleaseParams{})
			if tc.wantError == "" {
				require.NoError(t, err)
				assert.Empty(t, rows)

				return
			}
			require.ErrorContains(t, err, tc.wantError)
			assert.ErrorContains(t, err, "series/release")
			assert.Nil(t, rows)
		})
	}
}

func TestClientLookupHTTPError(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/release", url.Values{"release_id": {"42"}}, http.StatusBadRequest, "")

	_, err := client.Release(t.Context(), 42, fred.ReleaseParams{})
	require.ErrorContains(t, err, "release 42: FRED returned HTTP 400")
	client = requestClient(t, "/fred/series", url.Values{"series_id": {"JOBS"}}, http.StatusBadRequest, "")
	_, err = client.Series(t.Context(), "JOBS", fred.SeriesParams{})
	require.ErrorContains(t, err, "series: FRED returned HTTP 400")
}
