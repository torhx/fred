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

func TestClientAllReleaseDates(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/releases/dates", url.Values{
		"offset":         {"0"},
		"realtime_start": {"2026-03-01"}, "realtime_end": {"2026-03-31"},
		"include_release_dates_with_no_data": {"true"},
	}, http.StatusOK, `{"count":4,"release_dates":[
		{"release_id":8,"release_name":"Survey","date":"2026-03-02","release_last_updated":"2026-03-02 10:00:00-06"},
		{"release_id":7,"release_name":"Index","date":"2026-03-01"},
		{"release_id":6,"date":"2026-03-01","release_last_updated":null},
		{"release_id":5,"date":"2026-03-01","release_last_updated":""}
	]}`)

	period := dateRange(t, date(t, "2026-03-01"), date(t, "2026-04-01"))
	dates, err := client.AllReleaseDates(t.Context(), fred.AllReleaseDatesParams{RealTimePeriod: &period, IncludeNoData: new(true)})
	require.NoError(t, err)
	require.Len(t, dates, 4)
	first := dates[0]
	assert.Equal(t, int64(8), first.ReleaseID)
	assert.Equal(t, new("Survey"), first.ReleaseName)
	assert.Equal(t, date(t, "2026-03-02"), first.Date)
	require.NotNil(t, first.ReleaseLastUpdated)
	assert.Equal(t, "2026-03-02T10:00:00-06:00", first.ReleaseLastUpdated.Format(time.RFC3339))
	assert.Equal(t, []fred.ReleaseDate{
		{ReleaseID: 7, ReleaseName: new("Index"), Date: date(t, "2026-03-01")},
		{ReleaseID: 6, Date: date(t, "2026-03-01")},
		{ReleaseID: 5, Date: date(t, "2026-03-01")},
	}, dates[1:])
}

func TestClientAllReleaseDatePage(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name describes the requested page.
		name string

		// params select a single page across releases.
		params fred.AllReleaseDatesParams

		// want contains the query values added by the caller.
		want url.Values
	}{
		{"zero offset only", fred.AllReleaseDatesParams{Offset: new(0)}, url.Values{"offset": {"0"}}},
		{"limit only", fred.AllReleaseDatesParams{Limit: new(1)}, url.Values{"limit": {"1"}}},
		{
			"offset and limit in ascending order",
			fred.AllReleaseDatesParams{
				Limit: new(1), Offset: new(2),
				OrderBy: new(fred.CalendarOrderByReleaseID), SortOrder: new(fred.SortAscending),
				IncludeNoData: new(false),
			},
			url.Values{
				"offset": {"2"}, "limit": {"1"},
				"order_by": {"release_id"}, "sort_order": {"asc"},
				"include_release_dates_with_no_data": {"false"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := requestClient(t, "/fred/releases/dates", tc.want, http.StatusOK,
				`{"count":7,"release_dates":[{"release_id":8,"date":"2026-03-01"}]}`)

			dates, err := client.AllReleaseDates(t.Context(), tc.params)
			require.NoError(t, err)
			assert.Len(t, dates, 1)
		})
	}
}

func TestClientAllReleaseDatesErrors(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/releases/dates", url.Values{"limit": {"1"}}, http.StatusBadRequest, "")
	_, err := client.AllReleaseDates(t.Context(), fred.AllReleaseDatesParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")

	rows, err := client.AllReleaseDates(t.Context(), fred.AllReleaseDatesParams{Limit: new(1)})
	require.ErrorContains(t, err, "release calendar: offset 0")
	assert.Nil(t, rows)
}
