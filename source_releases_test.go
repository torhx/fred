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

func TestClientSourceReleases(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/source/releases", url.Values{
		"source_id":      {"7"},
		"realtime_start": {"2025-01-01"}, "realtime_end": {"2025-01-01"},
		"order_by": {"name"}, "sort_order": {"desc"}, "offset": {"5"}, "limit": {"1"},
	}, http.StatusOK, `{"count":99,"releases":[{"id":42,"realtime_start":"2025-01-01","realtime_end":"2025-01-01"}]}`)

	_, err := client.SourceReleases(t.Context(), -1, fred.SourceReleasesParams{})
	require.ErrorContains(t, err, "source ID must be positive")
	_, err = client.SourceReleases(t.Context(), 7, fred.SourceReleasesParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	period := dateRange(t, date(t, "2025-01-01"), date(t, "2025-01-02"))
	rows, err := client.SourceReleases(t.Context(), 7, fred.SourceReleasesParams{
		RealTimePeriod: &period, OrderBy: new(fred.ReleaseOrderByName), SortOrder: new(fred.SortDescending),
		Offset: new(5), Limit: new(1),
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(42), rows[0].ID)
}
