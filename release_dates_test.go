package fred_test

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/talav/civil"

	"github.com/torhx/fred"
)

func date(t *testing.T, value string) civil.Date {
	t.Helper()

	d, err := civil.NewDateFromString(value)
	require.NoError(t, err)

	return d
}

func dateRange(t *testing.T, start, end civil.Date) civil.DateRange {
	t.Helper()

	period, err := civil.NewDateRange(start, end)
	require.NoError(t, err)

	return period
}

func fixture(t *testing.T, offset int) string {
	t.Helper()

	body, err := os.ReadFile(fmt.Sprintf("testdata/release-dates-%d.json", offset))
	require.NoError(t, err)

	return string(body)
}

func TestClientReleaseDates(t *testing.T) {
	t.Parallel()

	bodies := []string{fixture(t, 0), fixture(t, 1)}
	synctest.Test(t, func(t *testing.T) {
		period := dateRange(t, date(t, "2026-01-01"), date(t, "2026-04-01"))
		calls := 0
		client := newClient(t, func(req *http.Request) (*http.Response, error) {
			require.Less(t, calls, len(bodies))
			assertRequest(t, req, "/fred/release/dates", url.Values{
				"release_id":                         {"192"},
				"realtime_start":                     {"2026-01-01"},
				"realtime_end":                       {"2026-03-31"},
				"include_release_dates_with_no_data": {"true"},
				"offset":                             {strconv.Itoa(calls)},
			})

			body := bodies[calls]
			calls++

			return response(http.StatusOK, body), nil
		})

		before := time.Now()
		dates, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{RealTimePeriod: &period, IncludeNoData: new(true)})
		require.NoError(t, err)
		assert.Equal(t, time.Minute/120, time.Since(before))
		assert.Equal(t, 2, calls)
		assert.Equal(t, []fred.ReleaseDate{
			{ReleaseID: 192, Date: date(t, "2026-01-06")},
			{ReleaseID: 192, Date: date(t, "2026-02-03")},
			{ReleaseID: 192, Date: date(t, "2026-03-31")},
		}, dates)
	})
}

func TestClientReleaseDatesEmpty(t *testing.T) {
	t.Parallel()

	full := dateRange(t, date(t, "1776-07-04"), date(t, "9999-12-31").AddDays(1))

	// A zero count completes the calendar even when FRED omits the array.
	const empty = `{"count":0,"offset":0}`
	for _, tc := range []struct {
		// name describes which filters are supplied.
		name string

		// params apply to this release only.
		params fred.ReleaseDatesParams

		// filters are the query parameters added by the caller.
		filters url.Values
	}{
		{name: "defaults"},
		{
			name:    "exclude dates without data",
			params:  fred.ReleaseDatesParams{IncludeNoData: new(false)},
			filters: url.Values{"include_release_dates_with_no_data": {"false"}},
		},
		{
			name:    "include scheduled dates",
			params:  fred.ReleaseDatesParams{IncludeNoData: new(true)},
			filters: url.Values{"include_release_dates_with_no_data": {"true"}},
		},
		{
			name:    "full FRED period",
			params:  fred.ReleaseDatesParams{RealTimePeriod: &full},
			filters: url.Values{"realtime_start": {"1776-07-04"}, "realtime_end": {"9999-12-31"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			want := url.Values{"release_id": {"192"}, "offset": {"0"}}
			maps.Copy(want, tc.filters)
			client := requestClient(t, "/fred/release/dates", want, http.StatusOK, empty)

			dates, err := client.ReleaseDates(t.Context(), 192, tc.params)
			require.NoError(t, err)
			assert.Empty(t, dates)
		})
	}
}

func TestClientReleaseDatesInvalidRequest(t *testing.T) {
	t.Parallel()

	day := date(t, "2026-01-01")
	for _, tc := range []struct {
		// name describes the invalid parameter.
		name string

		// releaseID identifies the requested release.
		releaseID int64

		// period is the caller's real-time period.
		period civil.DateRange
	}{
		{"release ID", 0, dateRange(t, day, day.AddDays(1))},
		{"zero range", 192, civil.DateRange{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := noRequestClient(t)
			dates, err := client.ReleaseDates(t.Context(), tc.releaseID, fred.ReleaseDatesParams{RealTimePeriod: &tc.period})
			require.Error(t, err)
			assert.Nil(t, dates)
		})
	}
}

func TestClientReleaseDatesProviderBounds(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/release/dates", url.Values{
		"release_id": {"192"}, "offset": {"0"},
		"realtime_start": {"1776-07-03"}, "realtime_end": {"10000-01-01"},
	}, http.StatusBadRequest, "")

	period := dateRange(t, date(t, "1776-07-03"), date(t, "9999-12-31").AddDays(2))
	dates, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{RealTimePeriod: &period})
	require.ErrorContains(t, err, "FRED returned HTTP 400 Bad Request")
	assert.Nil(t, dates)
}
