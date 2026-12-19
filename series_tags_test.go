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

func TestClientSeriesTags(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/series/tags", url.Values{
		"series_id":      {"JOBS"},
		"realtime_start": {"2025-01-01"}, "realtime_end": {"2025-01-31"},
		"order_by": {"popularity"}, "sort_order": {"asc"},
	}, http.StatusOK, `{"tags":[{"name":"labor","created":"2024-04-01 12:00:00-05"}]}`)
	_, err := client.SeriesTags(t.Context(), " ", fred.SeriesTagsParams{})
	require.ErrorContains(t, err, "series ID")
	_, err = client.SeriesTags(t.Context(), "JOBS", fred.SeriesTagsParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	period := dateRange(t, date(t, "2025-01-01"), date(t, "2025-02-01"))
	rows, err := client.SeriesTags(t.Context(), " JOBS ", fred.SeriesTagsParams{
		RealTimePeriod: &period, OrderBy: new(fred.TagOrderByPopularity), SortOrder: new(fred.SortAscending),
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "labor", rows[0].Name)
	assert.Nil(t, rows[0].Notes)

	broken := requestClient(t, "/fred/series/tags", url.Values{"series_id": {"JOBS"}}, http.StatusBadRequest, "")
	_, err = broken.SeriesTags(t.Context(), "JOBS", fred.SeriesTagsParams{})
	require.ErrorContains(t, err, "series JOBS tags")
}
