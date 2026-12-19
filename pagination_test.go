package fred_test

import (
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/torhx/fred"
)

func TestClientInvalidPagination(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// params exercise pagination shared by the list methods.
		params fred.ReleasesParams

		// wantError identifies the invalid bound.
		wantError string
	}{
		{fred.ReleasesParams{Offset: new(-1)}, "offset must be nonnegative"},
		{fred.ReleasesParams{Limit: new(0)}, "limit must be positive"},
	} {
		t.Run(tc.wantError, func(t *testing.T) {
			t.Parallel()
			client := noRequestClient(t)
			rows, err := client.Releases(t.Context(), tc.params)
			require.ErrorContains(t, err, tc.wantError)
			assert.Nil(t, rows)
		})
	}
}

func TestClientAutomaticPagination(t *testing.T) {
	t.Parallel()

	// The response to offset 1 reports offset 2 and a different count.
	// Its two rows still advance the next request to offset 3.
	bodies := map[string]string{
		"0": `{"count":4,"offset":0,"release_dates":[{"release_id":192,"date":"2026-01-07"}]}`,
		"1": `{"count":3,"offset":2,"limit":1,"release_dates":[
			{"release_id":192,"date":"2026-01-06"},
			{"release_id":193,"date":"2026-01-06"}
		]}`,
		"3": `{"release_dates":[{"release_id":192,"date":"2026-01-05"}]}`,
	}
	offsets := []string{"0", "1", "3"}
	client := newClient(t, func(req *http.Request) (*http.Response, error) {
		require.NotEmpty(t, offsets)
		offset := offsets[0]
		offsets = offsets[1:]
		assertRequest(t, req, "/fred/release/dates", url.Values{
			"release_id": {"192"}, "realtime_start": {"2026-01-06"}, "realtime_end": {"2026-01-06"}, "offset": {offset},
		})

		return response(http.StatusOK, bodies[offset]), nil
	}, fred.WithRequestsPerMinute(0))

	day := date(t, "2026-01-06")
	period := dateRange(t, day, day.AddDays(1))
	dates, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{RealTimePeriod: &period})
	require.NoError(t, err)
	assert.Empty(t, offsets)
	assert.Equal(t, []fred.ReleaseDate{
		{ReleaseID: 192, Date: date(t, "2026-01-07")},
		{ReleaseID: 192, Date: day},
		{ReleaseID: 193, Date: day},
		{ReleaseID: 192, Date: date(t, "2026-01-05")},
	}, dates)
}

func TestClientPaginationSecondPage(t *testing.T) {
	t.Parallel()

	first := fixture(t, 0)
	received := []fred.ReleaseDate{{ReleaseID: 192, Date: date(t, "2026-01-06")}}
	for _, tc := range []struct {
		// name describes the second response.
		name string

		// status is the HTTP status at offset 1.
		status int

		// body is the response at offset 1.
		body string

		// want holds the dates to keep, or nil on failure.
		want []fred.ReleaseDate
	}{
		{"HTTP error", http.StatusBadRequest, "", nil},
		{"early empty", http.StatusOK, `{"release_dates":[]}`, received},
		{"missing dates", http.StatusOK, `{}`, received},
		{"invalid timestamp", http.StatusOK, `{"release_dates":[{"release_id":192,"date":"2026-01-06","release_last_updated":"bad"}]}`, nil},
		{"invalid day", http.StatusOK, `{"release_dates":[{"release_id":192,"date":"2026-02-30"}]}`, nil},
		{"trailing bytes", http.StatusOK, fixture(t, 1) + "{}", nil},
		{"truncated", http.StatusOK, `{"release_dates":[`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			client := newClient(t, func(req *http.Request) (*http.Response, error) {
				require.Less(t, calls, 2)
				assertRequest(t, req, "/fred/release/dates", url.Values{
					"release_id": {"192"}, "offset": {strconv.Itoa(calls)},
				})
				calls++
				if calls == 1 {
					return response(http.StatusOK, first), nil
				}

				return response(tc.status, tc.body), nil
			}, fred.WithRequestsPerMinute(0))

			dates, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
			if tc.want == nil {
				require.ErrorContains(t, err, "offset 1")
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.want, dates)
			assert.Equal(t, 2, calls)
		})
	}
}

func TestClientRequestedPage(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name describes the requested page.
		name string

		// params select a single page for one release.
		params fred.ReleaseDatesParams

		// page contains only the paging parameters supplied by the caller.
		page url.Values
	}{
		{"offset only", fred.ReleaseDatesParams{Offset: new(2)}, url.Values{"offset": {"2"}}},
		{"limit only", fred.ReleaseDatesParams{Limit: new(1)}, url.Values{"limit": {"1"}}},
		{
			"offset and limit",
			fred.ReleaseDatesParams{Offset: new(2), Limit: new(1)},
			url.Values{"offset": {"2"}, "limit": {"1"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			want := url.Values{"release_id": {"8"}, "sort_order": {"desc"}}
			maps.Copy(want, tc.page)
			client := requestClient(t, "/fred/release/dates", want, http.StatusOK,
				`{"count":7,"release_dates":[{"release_id":8,"date":"2026-03-01"}]}`)

			tc.params.SortOrder = new(fred.SortDescending)
			dates, err := client.ReleaseDates(t.Context(), 8, tc.params)
			require.NoError(t, err)
			assert.Len(t, dates, 1)
		})
	}
}
