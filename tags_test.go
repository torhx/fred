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

func TestClientTags(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/tags", url.Values{
		"realtime_start": {"2025-01-01"}, "realtime_end": {"2025-03-31"},
		"tag_names": {"usa;new york"}, "tag_group_id": {"geo"}, "search_text": {"york"},
		"order_by": {"name"}, "sort_order": {"desc"}, "offset": {"1"}, "limit": {"1"},
	}, http.StatusOK, `{"count":3,"tags":[{"name":"new york","group_id":"geo","created":"2024-01-01 12:34:56-06",
			"popularity":32,"series_count":77,"notes":"NY"}]}`)

	period := dateRange(t, date(t, "2025-01-01"), date(t, "2025-04-01"))
	_, err := client.Tags(t.Context(), fred.TagsParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	rows, err := client.Tags(t.Context(), fred.TagsParams{
		RealTimePeriod: &period, TagNames: []string{"usa", "new york"}, TagGroupID: new("geo"),
		SearchText: new("york"), OrderBy: new(fred.TagOrderByName), SortOrder: new(fred.SortDescending),
		Offset: new(1), Limit: new(1),
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	tag := rows[0]
	assert.Equal(t, "new york", tag.Name)
	assert.Equal(t, "geo", tag.GroupID)
	assert.Equal(t, new("NY"), tag.Notes)
	assert.Equal(t, 32, tag.Popularity)
	assert.Equal(t, 77, tag.SeriesCount)
	assert.Equal(t, "2024-01-01T12:34:56-06:00", tag.Created.Format(time.RFC3339))
}

func TestClientTagMissingCreationTime(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/tags", url.Values{"offset": {"0"}}, http.StatusOK,
		`{"count":1,"tags":[{"name":"jobs"}]}`)
	rows, err := client.Tags(t.Context(), fred.TagsParams{})
	require.ErrorContains(t, err, "tag jobs creation time is missing")
	assert.Nil(t, rows)
}
