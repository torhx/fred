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

func TestClientSeriesUpdates(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/series/updates", url.Values{
		"realtime_start": {"2025-01-01"}, "realtime_end": {"2025-01-31"},
		"filter_value": {"regional"}, "offset": {"2"}, "limit": {"1"},
		"start_time": {"202501310907"}, "end_time": {"202501311507"},
	}, http.StatusOK, `{"count":4,"seriess":[{"id":"CITY","realtime_start":"2025-01-31","realtime_end":"2025-01-31",
			"observation_start":"2024-01-01","observation_end":"2024-12-01","last_updated":"2025-01-31 12:00:24-06"}]}`)

	start := time.Date(2025, time.January, 31, 9, 7, 32, 0, time.FixedZone("CST", -6*60*60))
	period := dateRange(t, date(t, "2025-01-01"), date(t, "2025-02-01"))
	rows, err := client.SeriesUpdates(t.Context(), fred.SeriesUpdatesParams{
		Window:         &fred.UpdateWindow{Start: start, End: start.Add(6 * time.Hour)},
		RealTimePeriod: &period, Filter: new(fred.UpdatesRegional), Offset: new(2), Limit: new(1),
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "CITY", rows[0].ID)
}

func TestClientSeriesUpdateErrors(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/series/updates", url.Values{"offset": {"0"}}, http.StatusBadRequest, "")
	_, err := client.SeriesUpdates(t.Context(), fred.SeriesUpdatesParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	_, err = client.SeriesUpdates(t.Context(), fred.SeriesUpdatesParams{})
	require.ErrorContains(t, err, "series updates")
}
