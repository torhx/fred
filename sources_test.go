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

func TestClientSources(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/sources", url.Values{
		"realtime_start": {"2025-01-01"}, "realtime_end": {"2025-03-31"}, "offset": {"0"},
	}, http.StatusOK, `{"count":2,"sources":[
		{"id":2,"name":"Agency","link":"https://example.org","notes":"Survey","realtime_start":"2025-01-01","realtime_end":"2025-03-31"},
		{"id":3,"name":"Bank","realtime_start":"2025-01-01","realtime_end":"2025-03-31"}
	]}`)

	period := dateRange(t, date(t, "2025-01-01"), date(t, "2025-04-01"))
	rows, err := client.Sources(t.Context(), fred.SourcesParams{RealTimePeriod: &period})
	require.NoError(t, err)
	assert.Equal(t, []fred.Source{
		{ID: 2, Name: "Agency", Link: new("https://example.org"), Notes: new("Survey"), RealTimePeriod: period},
		{ID: 3, Name: "Bank", RealTimePeriod: period},
	}, rows)
}

func TestClientReleaseSources(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/release/sources", url.Values{"release_id": {"35"}}, http.StatusOK,
		`{"sources":[{"id":2,"name":"Agency","realtime_start":"2025-01-01","realtime_end":"2025-01-01"}]}`)
	rows, err := client.ReleaseSources(t.Context(), 35, fred.ReleaseSourcesParams{})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(2), rows[0].ID)
}

func TestClientSource(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/source", url.Values{
		"source_id": {"2"}, "realtime_start": {"2025-01-01"}, "realtime_end": {"2025-01-01"},
	}, http.StatusOK, `{"sources":[{"id":2,"name":"Agency","realtime_start":"2025-01-01","realtime_end":"2025-01-01"}]}`)
	day := date(t, "2025-01-01")
	period := dateRange(t, day, day.AddDays(1))
	publisher, err := client.Source(t.Context(), 2, fred.SourceParams{RealTimePeriod: &period})
	require.NoError(t, err)
	assert.Equal(t, []fred.Source{{ID: 2, Name: "Agency", RealTimePeriod: period}}, publisher)
}

func TestClientSourceErrors(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/source", url.Values{"source_id": {"2"}}, http.StatusOK,
		`{"sources":[{"id":2,"realtime_start":"2025-02-01","realtime_end":"2025-01-01"}]}`)

	_, err := client.Sources(t.Context(), fred.SourcesParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	_, err = client.Source(t.Context(), 2, fred.SourceParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	_, err = client.Source(t.Context(), 0, fred.SourceParams{})
	require.ErrorContains(t, err, "source ID must be positive")
	rows, err := client.Source(t.Context(), 2, fred.SourceParams{})
	require.ErrorContains(t, err, "source 2 real-time period")
	assert.Nil(t, rows)
}

func TestClientSourcePages(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name identifies which independent params are supplied.
		name string

		// params select one page and its order.
		params fred.SourcesParams

		// want holds the query parameters specific to this case.
		want url.Values
	}{
		{"offset only", fred.SourcesParams{Offset: new(0), OrderBy: new(fred.SourceOrderByName)}, url.Values{"offset": {"0"}, "order_by": {"name"}}},
		{"limit only", fred.SourcesParams{Limit: new(1), SortOrder: new(fred.SortDescending)}, url.Values{"limit": {"1"}, "sort_order": {"desc"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := requestClient(t, "/fred/sources", tc.want, http.StatusOK, `{"count":3,"sources":[{"id":2,"realtime_start":"2025-01-01","realtime_end":"2025-01-01"}]}`)
			rows, err := client.Sources(t.Context(), tc.params)
			require.NoError(t, err)
			assert.Len(t, rows, 1)
		})
	}
}
