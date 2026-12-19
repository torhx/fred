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

func TestClientVintageDates(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/series/vintagedates", url.Values{
		"series_id": {"JOBS"}, "realtime_start": {"2024-02-01"}, "realtime_end": {"2024-02-29"},
		"offset": {"1"}, "limit": {"2"}, "sort_order": {"desc"},
	}, http.StatusOK, `{"count":5,"vintage_dates":["2024-02-29","2024-02-02"]}`)

	period := dateRange(t, date(t, "2024-02-01"), date(t, "2024-03-01"))
	rows, err := client.VintageDates(t.Context(), " JOBS ", fred.VintageDatesParams{
		RealTimePeriod: &period, SortOrder: new(fred.SortDescending), Offset: new(1), Limit: new(2),
	})
	require.NoError(t, err)
	assert.Equal(t, []civil.Date{date(t, "2024-02-29"), date(t, "2024-02-02")}, rows)
}

func TestClientVintageDateErrors(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/series/vintagedates", url.Values{"offset": {"0"}, "series_id": {"JOBS"}}, http.StatusOK,
		`{"vintage_dates":["invalid"]}`)

	_, err := client.VintageDates(t.Context(), " ", fred.VintageDatesParams{})
	require.ErrorContains(t, err, "series ID")
	_, err = client.VintageDates(t.Context(), "JOBS", fred.VintageDatesParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	rows, err := client.VintageDates(t.Context(), "JOBS", fred.VintageDatesParams{})
	require.ErrorContains(t, err, "series JOBS vintage dates: offset 0")
	assert.Nil(t, rows)
}
