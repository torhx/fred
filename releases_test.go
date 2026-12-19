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

func TestClientReleases(t *testing.T) {
	t.Parallel()

	const catalog = `{"count":2,"releases":[
		{"id":10,"name":"Price survey","press_release":false,
		 "realtime_start":"2026-02-03","realtime_end":"2026-02-03"},
		{"id":192,"name":"Jobs survey","press_release":true,
		 "realtime_start":"2026-02-03","realtime_end":"2026-02-03",
		 "link":"https://example.org/jobs","notes":"Monthly survey"}
	]}`
	client := requestClient(t, "/fred/releases", url.Values{"offset": {"0"}}, http.StatusOK, catalog)

	day := date(t, "2026-02-03")
	period := dateRange(t, day, day.AddDays(1))
	releases, err := client.Releases(t.Context(), fred.ReleasesParams{})
	require.NoError(t, err)
	require.Equal(t, []fred.Release{
		{ID: 10, Name: "Price survey", RealTimePeriod: period},
		{
			ID:             192,
			Name:           "Jobs survey",
			PressRelease:   true,
			Link:           new("https://example.org/jobs"),
			Notes:          new("Monthly survey"),
			RealTimePeriod: period,
		},
	}, releases)
}

func TestClientReleasesCatalogPeriod(t *testing.T) {
	t.Parallel()

	// The release changed names during the requested period.
	client := requestClient(t, "/fred/releases", url.Values{
		"realtime_start": {"2024-01-01"}, "realtime_end": {"2024-03-31"}, "offset": {"0"},
	}, http.StatusOK, `{"count":2,"releases":[
		{"id":42,"name":"First title","press_release":true,"realtime_start":"2024-01-01","realtime_end":"2024-02-29"},
		{"id":42,"name":"Second title","press_release":true,"realtime_start":"2024-03-01","realtime_end":"2024-03-31"}
	]}`)

	start, change, end := date(t, "2024-01-01"), date(t, "2024-03-01"), date(t, "2024-04-01")
	releases, err := client.Releases(t.Context(), fred.ReleasesParams{RealTimePeriod: new(dateRange(t, start, end))})
	require.NoError(t, err)
	assert.Equal(t, []fred.Release{
		{ID: 42, Name: "First title", PressRelease: true, RealTimePeriod: dateRange(t, start, change)},
		{ID: 42, Name: "Second title", PressRelease: true, RealTimePeriod: dateRange(t, change, end)},
	}, releases)
}

func TestClientReleaseInvalidPeriodResponse(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/releases", url.Values{"offset": {"0"}}, http.StatusOK,
		`{"releases":[{"id":43,"realtime_start":"2026-01-02","realtime_end":"2026-01-01"}]}`)
	rows, err := client.Releases(t.Context(), fred.ReleasesParams{})
	require.ErrorContains(t, err, "release 43 real-time period")
	assert.Nil(t, rows)
}

func TestClientReleasesInvalidPeriod(t *testing.T) {
	t.Parallel()

	client := noRequestClient(t)
	releases, err := client.Releases(t.Context(), fred.ReleasesParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	assert.Nil(t, releases)
}

func TestClientReleaseCatalogPage(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/releases", url.Values{
		"order_by":   {"name"},
		"sort_order": {"asc"}, "offset": {"7"},
	}, http.StatusOK, `{"count":42,"releases":[{"id":100,
		"realtime_start":"2025-01-01","realtime_end":"2025-01-01"}]}`)

	rows, err := client.Releases(t.Context(), fred.ReleasesParams{
		OrderBy:   new(fred.ReleaseOrderByName),
		SortOrder: new(fred.SortAscending),
		Offset:    new(7),
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(100), rows[0].ID)
}
