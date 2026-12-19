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

func TestClientSearchSeries(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name describes the matching and ordering rules.
		name string

		// text is the user's search expression.
		text string

		// params override the default full-text search.
		params fred.SearchSeriesParams

		// query contains the expected search parameters.
		query url.Values
	}{
		{
			"tags and filter", "prices",
			fred.SearchSeriesParams{
				RealTimePeriod: new(dateRange(t, date(t, "2025-02-01"), date(t, "2025-03-01"))),
				TagNames:       []string{"usa", "monthly"}, ExcludeTagNames: []string{"county"},
				Filter: &fred.SeriesFilter{Variable: fred.FilterFrequency, Value: "Monthly"}, Limit: new(10),
			},
			url.Values{
				"search_text": {"prices"}, "tag_names": {"usa;monthly"}, "exclude_tag_names": {"county"}, "limit": {"10"},
				"filter_variable": {"frequency"}, "filter_value": {"Monthly"}, "realtime_start": {"2025-02-01"}, "realtime_end": {"2025-02-28"},
			},
		},
		{"rank", " jobs & wages ", fred.SearchSeriesParams{}, url.Values{"search_text": {"jobs & wages"}, "offset": {"0"}}},
		{
			"ID", "JOB*",
			fred.SearchSeriesParams{SearchType: new(fred.SearchSeriesID)},
			url.Values{"search_text": {"JOB*"}, "search_type": {"series_id"}, "offset": {"0"}},
		},
		{
			"custom", "jobs",
			fred.SearchSeriesParams{
				OrderBy: new(fred.SeriesOrderByTitle), SortOrder: new(fred.SortAscending), Offset: new(4), Limit: new(1),
			},
			url.Values{"search_text": {"jobs"}, "order_by": {"title"}, "sort_order": {"asc"}, "offset": {"4"}, "limit": {"1"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := requestClient(t, "/fred/series/search", tc.query, http.StatusOK, `{"count":1,"seriess":[{"id":"JOBS","realtime_start":"2025-01-01","realtime_end":"2025-01-01",
					"observation_start":"2024-01-01","observation_end":"2024-12-01","last_updated":"2025-01-01 10:00:00-06"}]}`)
			rows, err := client.SearchSeries(t.Context(), tc.text, tc.params)
			require.NoError(t, err)
			require.Len(t, rows, 1)
			assert.Equal(t, "JOBS", rows[0].ID)
		})
	}
}

func TestClientSearchSeriesErrors(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/series/search", url.Values{"search_text": {"jobs"}, "offset": {"0"}}, http.StatusBadRequest, "")
	_, err := client.SearchSeries(t.Context(), " ", fred.SearchSeriesParams{})
	require.ErrorContains(t, err, "series search text")
	_, err = client.SearchSeries(t.Context(), "jobs", fred.SearchSeriesParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	_, err = client.SearchSeries(t.Context(), "jobs", fred.SearchSeriesParams{})
	require.ErrorContains(t, err, "series/search")
}
