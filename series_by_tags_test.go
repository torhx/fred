package fred_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/talav/civil"

	"github.com/torhx/fred"
)

func TestClientSeriesByTags(t *testing.T) {
	t.Parallel()
	client := requestClient(t, "/fred/tags/series", url.Values{
		"tag_names": {"labor;new york"}, "exclude_tag_names": {"discontinued"},
		"realtime_start": {"2025-01-01"}, "realtime_end": {"2025-01-01"},
		"order_by": {"title"}, "sort_order": {"asc"}, "limit": {"10"}, "offset": {"5"},
	}, http.StatusBadRequest, "")
	names := []string{"labor", "new york"}
	_, err := client.SeriesByTags(t.Context(), nil, fred.SeriesByTagsParams{})
	require.ErrorContains(t, err, "at least one tag")
	_, err = client.SeriesByTags(t.Context(), names, fred.SeriesByTagsParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	period := dateRange(t, date(t, "2025-01-01"), date(t, "2025-01-02"))
	_, err = client.SeriesByTags(t.Context(), names, fred.SeriesByTagsParams{
		RealTimePeriod: &period, ExcludeTagNames: []string{"discontinued"}, OrderBy: new(fred.SeriesOrderByTitle),
		SortOrder: new(fred.SortAscending), Limit: new(10), Offset: new(5),
	})
	require.ErrorContains(t, err, "tags/series")
}
