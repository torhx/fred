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

func TestClientCategory(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name identifies the expected lookup result.
		name string

		// body is FRED's response for the root category.
		body string

		// wantError is empty for a successful lookup.
		wantError string
	}{
		{"root", `{"categories":[{"id":0,"name":"Root","parent_id":0,"notes":"All series"}]}`, ""},
		{"missing", `{"categories":[]}`, "category 0 not found"},
		{"malformed", `{"categories":`, "decode page"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := requestClient(t, "/fred/category", url.Values{"category_id": {"0"}}, http.StatusOK, tc.body)
			root, err := client.Category(t.Context(), 0)
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)

				return
			}
			require.NoError(t, err)
			assert.Equal(t, fred.Category{Name: "Root", Notes: new("All series")}, root)
		})
	}
}

func TestClientCategoryLinks(t *testing.T) {
	t.Parallel()

	const body = `{"categories":[{"id":6,"name":"Survey","parent_id":5},{"id":7,"name":"Index","parent_id":5}]}`
	byCategory := url.Values{"category_id": {"5"}, "realtime_start": {"2024-02-01"}, "realtime_end": {"2024-02-29"}}
	client := requestClient(t, "/fred/category/children", byCategory, http.StatusOK, body)
	period := dateRange(t, date(t, "2024-02-01"), date(t, "2024-03-01"))
	_, err := client.CategoryChildren(t.Context(), -1, fred.CategoryChildrenParams{})
	require.ErrorContains(t, err, "category ID must be nonnegative")
	_, err = noRequestClient(t).RelatedCategories(t.Context(), 0, fred.RelatedCategoriesParams{RealTimePeriod: &civil.DateRange{}})
	require.ErrorContains(t, err, "invalid real-time period")
	want := []fred.Category{{ID: 6, Name: "Survey", ParentID: 5}, {ID: 7, Name: "Index", ParentID: 5}}
	children, err := client.CategoryChildren(t.Context(), 5, fred.CategoryChildrenParams{RealTimePeriod: &period})
	require.NoError(t, err)
	assert.Equal(t, want, children)
	client = requestClient(t, "/fred/category/related", byCategory, http.StatusOK, body)
	related, err := client.RelatedCategories(t.Context(), 5, fred.RelatedCategoriesParams{RealTimePeriod: &period})
	require.NoError(t, err)
	assert.Equal(t, want, related)
	client = requestClient(t, "/fred/series/categories", url.Values{
		"series_id": {"JOBS"}, "realtime_start": {"2024-02-01"}, "realtime_end": {"2024-02-29"},
	}, http.StatusOK, body)
	categories, err := client.SeriesCategories(t.Context(), " JOBS ", fred.SeriesCategoriesParams{RealTimePeriod: &period})
	require.NoError(t, err)
	assert.Equal(t, want, categories)
}
