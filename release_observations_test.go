package fred_test

import (
	"context"
	"maps"
	"net/http"
	"net/url"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/torhx/fred"
)

func assertBulkRequest(t *testing.T, req *http.Request, params url.Values) {
	t.Helper()
	want := url.Values{"release_id": {"52"}, "format": {"json"}}
	maps.Copy(want, params)
	assert.Equal(t, http.MethodGet, req.Method)
	assert.Equal(t, "https", req.URL.Scheme)
	assert.Equal(t, "api.stlouisfed.org", req.Host)
	assert.Equal(t, "/fred/v2/release/observations", req.URL.Path)
	assert.Equal(t, want, req.URL.Query())
	assert.Equal(t, "Bearer "+testKey(), req.Header.Get("Authorization"))
}

func TestClientReleaseObservationsPage(t *testing.T) {
	t.Parallel()

	const cursor = "ABC+Q,2025-01-01"
	const body = `{
		"has_more":true, "next_cursor":"JOBS,2025-03-01",
		"release":{"release_id":52,"name":"Job survey","url":"https://example.org/jobs",
			"sources":[{"name":"Survey","url":"https://example.org","notes":"Monthly"},{"name":"Agency"}]},
		"series":[{"series_id":"JOBS","title":"Job openings","frequency":"Monthly",
			"units":"Thousands","seasonal_adjustment":"Adjusted","last_updated":"2025-04-02T15:00:00Z",
			"copyright_id":"public domain","notes":"Survey estimates",
			"observations":[{"date":"2025-02-01","value":"."},{"date":"2025-03-01","value":"0"}]}]
	}`
	calls := 0
	client := newClient(t, func(req *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, 1, calls)
		assertBulkRequest(t, req, url.Values{"limit": {"2"}, "next_cursor": {cursor}})

		return response(http.StatusOK, body), nil
	})

	page, err := client.ReleaseObservationsPage(t.Context(), 52, fred.ReleaseObservationsParams{
		Limit: new(2), NextCursor: new(cursor),
	})
	require.NoError(t, err)
	assert.Equal(t, fred.ReleaseObservationsPage{
		Release: fred.BulkRelease{
			ID: 52, Name: "Job survey", URL: "https://example.org/jobs",
			Sources: []fred.BulkSource{
				{Name: "Survey", URL: "https://example.org", Notes: new("Monthly")},
				{Name: "Agency"},
			},
		},
		Series: []fred.BulkSeries{{
			ID: "JOBS", Title: "Job openings", Frequency: "Monthly", Units: "Thousands",
			SeasonalAdjustment: "Adjusted", LastUpdated: time.Date(2025, time.April, 2, 15, 0, 0, 0, time.UTC),
			CopyrightID: "public domain", Notes: "Survey estimates",
			Observations: []fred.BulkObservation{
				{Date: date(t, "2025-02-01")},
				{Date: date(t, "2025-03-01"), Value: new(0.0)},
			},
		}},
		NextCursor: new("JOBS,2025-03-01"),
	}, page)
}

func TestClientReleaseObservations(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// B spans three pages. A retry of the middle page must preserve its cursor.
		pages := []struct {
			// cursor selects this page, with the empty string for the initial request.
			cursor string

			// status is the response to this attempt.
			status int

			// body holds the series fragments for one attempt.
			body string
		}{
			{"", http.StatusOK, `{"has_more":true,"next_cursor":"B,2024-01-01","series":[
				{"series_id":"A","observations":[{"date":"2024-01-01","value":"1"}]},
				{"series_id":"B","title":"Series B","observations":[{"date":"2024-01-01","value":"."}]}]}`},
			{"B,2024-01-01", http.StatusServiceUnavailable, `{"message":"busy"}`},
			{"B,2024-01-01", http.StatusOK, `{"has_more":true,"next_cursor":"B,2024-03-01","series":[
				{"series_id":"B","observations":[{"date":"2024-02-01","value":"0"},{"date":"2024-03-01","value":"-1.25"}]}]}`},
			{"B,2024-03-01", http.StatusOK, `{"has_more":true,"next_cursor":"C,2024-01-01","series":[
				{"series_id":"B","observations":[{"date":"2024-04-01","value":"2.5"}]},
				{"series_id":"C","observations":[{"date":"2024-01-01","value":"3"}]}]}`},
			{"C,2024-01-01", http.StatusOK, `{"has_more":false,"series":[
				{"series_id":"D","observations":[{"date":"2024-01-01","value":"4"}]}]}`},
		}
		client := newClient(t, func(req *http.Request) (*http.Response, error) {
			require.NotEmpty(t, pages)
			page := pages[0]
			pages = pages[1:]
			want := url.Values{"limit": {"2"}}
			if page.cursor != "" {
				want.Set("next_cursor", page.cursor)
			}
			assertBulkRequest(t, req, want)

			return response(page.status, page.body), nil
		})

		var series []fred.BulkSeries
		for row, err := range client.ReleaseObservations(t.Context(), 52, fred.ReleaseObservationsParams{Limit: new(2)}) {
			require.NoError(t, err)
			series = append(series, row)
		}
		assert.Empty(t, pages)
		require.Len(t, series, 4)
		assert.Equal(t, []string{"A", "B", "C", "D"}, []string{series[0].ID, series[1].ID, series[2].ID, series[3].ID})
		assert.Equal(t, "Series B", series[1].Title)
		assert.Equal(t, []fred.BulkObservation{
			{Date: date(t, "2024-01-01")},
			{Date: date(t, "2024-02-01"), Value: new(0.0)},
			{Date: date(t, "2024-03-01"), Value: new(-1.25)},
			{Date: date(t, "2024-04-01"), Value: new(2.5)},
		}, series[1].Observations)
	})
}

func TestClientReleaseObservationsStop(t *testing.T) {
	t.Parallel()

	calls := 0
	client := newClient(t, func(req *http.Request) (*http.Response, error) {
		calls++
		assertBulkRequest(t, req, nil)

		return response(http.StatusOK, `{"has_more":true,"next_cursor":"B,2024-01-01",
			"series":[{"series_id":"A"},{"series_id":"B"}]}`), nil
	}, fred.WithRequestsPerMinute(0))
	all := client.ReleaseObservations(t.Context(), 52, fred.ReleaseObservationsParams{})
	assert.Zero(t, calls)
	for i := 1; i <= 2; i++ {
		for series, err := range all {
			require.NoError(t, err)
			assert.Equal(t, "A", series.ID)

			break
		}
		assert.Equal(t, i, calls)
	}
}

func TestClientReleaseObservationsPageErrors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name describes the second request.
		name string

		// status is the final HTTP status.
		status int

		// body is the second page or FRED's JSON error.
		body string

		// want identifies the failure the caller should receive.
		want string
	}{
		{"v2 error", http.StatusBadRequest, `{"code":400,"message":"unknown cursor"}`, "unknown cursor"},
		{"missing cursor", http.StatusOK, `{"has_more":true}`, "cursor did not advance"},
		{"empty cursor", http.StatusOK, `{"has_more":true,"next_cursor":""}`, "cursor did not advance"},
		{"same cursor", http.StatusOK, `{"has_more":true,"next_cursor":"B,2024-01-01"}`, "cursor did not advance"},
		{"missing ID", http.StatusOK, `{"series":[{}]}`, "missing series ID"},
		{"invalid value", http.StatusOK, `{"series":[{"series_id":"B","observations":[{"date":"2024-02-01","value":"bad"}]}]}`, "series B: observation 0 value"},
		{"invalid timestamp", http.StatusOK, `{"series":[{"series_id":"B","last_updated":"bad"}]}`, "decode release 52 observations"},
		{"invalid date", http.StatusOK, `{"series":[{"series_id":"B","observations":[{"date":"bad","value":"1"}]}]}`, "decode release 52 observations"},
		{"changed series", http.StatusOK, `{"series":[{"series_id":"B","last_updated":"2025-01-02T15:00:00Z"}]}`, "series B changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			client := newClient(t, func(req *http.Request) (*http.Response, error) {
				calls++
				require.LessOrEqual(t, calls, 2)
				if calls == 1 {
					assertBulkRequest(t, req, nil)

					return response(http.StatusOK, `{"has_more":true,"next_cursor":"B,2024-01-01",
						"series":[{"series_id":"A"},{"series_id":"B","last_updated":"2025-01-01T15:00:00Z"}]}`), nil
				}
				assertBulkRequest(t, req, url.Values{"next_cursor": {"B,2024-01-01"}})

				return response(tc.status, tc.body), nil
			}, fred.WithRequestsPerMinute(0))
			var ids []string
			var failures []error
			for row, err := range client.ReleaseObservations(t.Context(), 52, fred.ReleaseObservationsParams{}) {
				if err != nil {
					assert.Zero(t, row)
					failures = append(failures, err)

					continue
				}
				ids = append(ids, row.ID)
			}
			assert.Equal(t, []string{"A"}, ids)
			require.Len(t, failures, 1)
			require.ErrorContains(t, failures[0], tc.want)
			if tc.status != http.StatusOK {
				var failure *fred.HTTPError
				require.ErrorAs(t, failures[0], &failure)
				assert.Equal(t, tc.status, failure.StatusCode)
				assert.Equal(t, tc.want, failure.Message)
			}
		})
	}
}

func TestClientReleaseObservationsInvalidRequest(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name identifies the invalid request.
		name string

		// releaseID selects the release.
		releaseID int64

		// limit caps the number of observations in each response.
		limit int
	}{
		{"release ID", 0, 1},
		{"zero limit", 52, 0},
		{"excessive limit", 52, 500_001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := noRequestClient(t)
			_, err := client.ReleaseObservationsPage(t.Context(), tc.releaseID, fred.ReleaseObservationsParams{Limit: new(tc.limit)})
			require.Error(t, err)
		})
	}
}

func TestClientReleaseObservationsEmpty(t *testing.T) {
	t.Parallel()

	client := newClient(t, func(req *http.Request) (*http.Response, error) {
		assertBulkRequest(t, req, url.Values{"limit": {"500000"}})

		return response(http.StatusOK, `{"has_more":false,"series":[]}`), nil
	})
	for _, err := range client.ReleaseObservations(t.Context(), 52, fred.ReleaseObservationsParams{Limit: new(500_000)}) {
		require.NoError(t, err)
		assert.Fail(t, "unexpected series")
	}
}

func TestClientReleaseObservationsCanceled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client := newClient(t, func(req *http.Request) (*http.Response, error) {
		assertBulkRequest(t, req, nil)

		return response(http.StatusOK, `{"has_more":true,"next_cursor":"B,2024-01-01",
			"series":[{"series_id":"A"},{"series_id":"B"}]}`), nil
	})
	var results int
	for series, err := range client.ReleaseObservations(ctx, 52, fred.ReleaseObservationsParams{}) {
		results++
		if results == 1 {
			require.NoError(t, err)
			assert.Equal(t, "A", series.ID)
			cancel()

			continue
		}
		require.ErrorIs(t, err, context.Canceled)
	}
	assert.Equal(t, 2, results)
}
