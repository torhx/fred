package fred_test

import (
	"maps"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/talav/civil"

	"github.com/torhx/fred"
)

func TestClientScopedTags(t *testing.T) {
	t.Parallel()

	const body = `{"count":1,"tags":[{"name":"labor","created":"2025-01-01 10:00:00-06"}]}`
	category := url.Values{"category_id": {"0"}, "search_text": {"work"}, "offset": {"0"}}
	release := url.Values{"release_id": {"42"}, "search_text": {"work"}, "offset": {"0"}}
	search := url.Values{"series_search_text": {"jobs & wages"}, "tag_search_text": {"work"}, "offset": {"0"}}
	related := func(scope url.Values) url.Values {
		query := maps.Clone(scope)
		query.Set("tag_names", "usa;monthly")
		query.Set("exclude_tag_names", "county")

		return query
	}

	filter := new("work")
	names := []string{"usa", "monthly"}
	exclude := []string{"county"}
	check := func(rows []fred.Tag, err error) {
		t.Helper()
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, "labor", rows[0].Name)
	}
	client := requestClient(t, "/fred/category/tags", category, http.StatusOK, body)
	check(client.CategoryTags(t.Context(), 0, fred.CategoryTagsParams{SearchText: filter}))
	client = requestClient(t, "/fred/category/related_tags", related(category), http.StatusOK, body)
	check(client.CategoryRelatedTags(t.Context(), 0, names, fred.CategoryRelatedTagsParams{SearchText: filter, ExcludeTagNames: exclude}))
	client = requestClient(t, "/fred/release/tags", release, http.StatusOK, body)
	check(client.ReleaseTags(t.Context(), 42, fred.ReleaseTagsParams{SearchText: filter}))
	client = requestClient(t, "/fred/release/related_tags", related(release), http.StatusOK, body)
	check(client.ReleaseRelatedTags(t.Context(), 42, names, fred.ReleaseRelatedTagsParams{SearchText: filter, ExcludeTagNames: exclude}))
	client = requestClient(t, "/fred/series/search/tags", search, http.StatusOK, body)
	check(client.SeriesSearchTags(t.Context(), " jobs & wages ", fred.SeriesSearchTagsParams{SearchText: filter}))
	client = requestClient(t, "/fred/series/search/related_tags", related(search), http.StatusOK, body)
	check(client.SeriesSearchRelatedTags(t.Context(), "jobs & wages", names, fred.SeriesSearchRelatedTagsParams{SearchText: filter, ExcludeTagNames: exclude}))
}

func TestClientInvalidTagScope(t *testing.T) {
	t.Parallel()

	client := noRequestClient(t)
	_, err := client.CategoryTags(t.Context(), -1, fred.CategoryTagsParams{})
	require.ErrorContains(t, err, "category ID")
	_, err = client.ReleaseTags(t.Context(), 0, fred.ReleaseTagsParams{})
	require.ErrorContains(t, err, "release ID")
	_, err = client.SeriesSearchTags(t.Context(), " ", fred.SeriesSearchTagsParams{})
	require.ErrorContains(t, err, "series search text")

	invalid := &civil.DateRange{}
	_, err = client.CategoryTags(t.Context(), 0, fred.CategoryTagsParams{RealTimePeriod: invalid})
	require.ErrorContains(t, err, "invalid real-time period")
	_, err = client.ReleaseTags(t.Context(), 1, fred.ReleaseTagsParams{RealTimePeriod: invalid})
	require.ErrorContains(t, err, "invalid real-time period")
	_, err = client.SeriesSearchTags(t.Context(), "jobs", fred.SeriesSearchTagsParams{RealTimePeriod: invalid})
	require.ErrorContains(t, err, "invalid real-time period")
	_, err = client.CategoryRelatedTags(t.Context(), 1, nil, fred.CategoryRelatedTagsParams{})
	require.ErrorContains(t, err, "at least one tag")
	_, err = client.ReleaseRelatedTags(t.Context(), 1, nil, fred.ReleaseRelatedTagsParams{})
	require.ErrorContains(t, err, "at least one tag")
	_, err = client.SeriesSearchRelatedTags(t.Context(), "jobs", nil, fred.SeriesSearchRelatedTagsParams{})
	require.ErrorContains(t, err, "at least one tag")
}
