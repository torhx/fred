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

func TestClientRelatedTags(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/related_tags", url.Values{
		"offset": {"0"}, "tag_names": {"usa;monthly"}, "exclude_tag_names": {"county;city"},
	}, http.StatusOK, `{"tags":[{"name":"b","created":"invalid"}]}`)

	_, err := client.RelatedTags(t.Context(), nil, fred.RelatedTagsParams{})
	require.ErrorContains(t, err, "at least one tag")
	_, err = client.RelatedTags(t.Context(), []string{"usa"}, fred.RelatedTagsParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	rows, err := client.RelatedTags(t.Context(), []string{"usa", "monthly"}, fred.RelatedTagsParams{ExcludeTagNames: []string{"county", "city"}})
	require.ErrorContains(t, err, "offset 0: tag b creation time")
	assert.Nil(t, rows)
}

func TestClientRelatedTagPage(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/related_tags", url.Values{
		"tag_names":      {"usa"},
		"realtime_start": {"2024-01-01"}, "realtime_end": {"2024-01-31"},
		"tag_group_id": {"geo"}, "search_text": {"new"}, "sort_order": {"desc"},
		"order_by": {"name"}, "offset": {"2"}, "limit": {"1"},
	}, http.StatusOK, `{"count":0,"tags":[]}`)
	period := dateRange(t, date(t, "2024-01-01"), date(t, "2024-02-01"))
	rows, err := client.RelatedTags(t.Context(), []string{"usa"}, fred.RelatedTagsParams{
		RealTimePeriod: &period, TagGroupID: new("geo"), SearchText: new("new"),
		SortOrder: new(fred.SortDescending), OrderBy: new(fred.TagOrderByName), Offset: new(2), Limit: new(1),
	})
	require.NoError(t, err)
	assert.Empty(t, rows)
}
