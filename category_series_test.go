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

func TestClientCategorySeries(t *testing.T) {
	t.Parallel()
	client := requestClient(t, "/fred/category/series", url.Values{
		"category_id": {"0"},
		"tag_names":   {"labor;new york"}, "exclude_tag_names": {"county"},
		"filter_variable": {"frequency"}, "filter_value": {"Monthly"},
		"order_by": {"title"}, "sort_order": {"desc"}, "offset": {"2"}, "limit": {"1"},
		"realtime_start": {"2025-01-01"}, "realtime_end": {"2025-01-01"},
	}, http.StatusOK, `{"count":0,"seriess":[]}`)
	period := dateRange(t, date(t, "2025-01-01"), date(t, "2025-01-02"))
	rows, err := client.CategorySeries(t.Context(), 0, fred.CategorySeriesParams{
		RealTimePeriod: &period, TagNames: []string{"labor", "new york"}, ExcludeTagNames: []string{"county"},
		Filter: &fred.SeriesFilter{Variable: fred.FilterFrequency, Value: "Monthly"}, OrderBy: new(fred.SeriesOrderByTitle),
		SortOrder: new(fred.SortDescending), Offset: new(2), Limit: new(1),
	})
	require.NoError(t, err)
	assert.Empty(t, rows)
	_, err = client.CategorySeries(t.Context(), -1, fred.CategorySeriesParams{})
	require.ErrorContains(t, err, "category ID")
	_, err = client.CategorySeries(t.Context(), 0, fred.CategorySeriesParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
}
