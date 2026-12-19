package fred

import (
	"context"
	"fmt"
	"net/url"

	"github.com/talav/civil"
)

// CategorySeries lists series in a category. ID zero selects the root.
func (c *Client) CategorySeries(ctx context.Context, categoryID int64, params CategorySeriesParams) ([]Series, error) {
	query, err := newCategorySeriesQuery(categoryID, params)
	if err != nil {
		return nil, err
	}

	rows, err := c.getPages[seriesPage](ctx, "category/series", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("category %d series: %w", categoryID, err)
	}

	return rows, nil
}

// CategorySeriesParams configures [Client.CategorySeries]. The zero value uses FRED’s defaults.
type CategorySeriesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// Filter matches one published catalog attribute.
	Filter *SeriesFilter

	// TagNames requires all these tags on each series.
	TagNames []string

	// ExcludeTagNames excludes series with any of these tags and requires TagNames.
	ExcludeTagNames []string

	// OrderBy selects the attribute to sort by.
	OrderBy *SeriesOrderBy

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}

func newCategorySeriesQuery(categoryID int64, p CategorySeriesParams) (url.Values, error) {
	filters := seriesFilters{filter: p.Filter, tags: p.TagNames, excluded: p.ExcludeTagNames}
	if err := filters.validate(); err != nil {
		return nil, err
	}
	query, err := newCategoryQuery(categoryID, p.RealTimePeriod)
	if err != nil {
		return nil, err
	}
	setOrder(query, p.OrderBy, p.SortOrder)
	filters.set(query)

	return query, nil
}
