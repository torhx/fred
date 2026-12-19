package fred

import (
	"context"
	"fmt"
	"net/url"

	"github.com/talav/civil"
)

// ReleaseSeriesParams configures [Client.ReleaseSeries]. The zero value uses FRED's defaults.
type ReleaseSeriesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// Filter matches one metadata attribute and its published value.
	Filter *SeriesFilter

	// TagNames requires each series to have every listed tag.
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

// ReleaseSeries lists the series in a release. By default FRED returns
// today's catalog in ascending series ID order.
func (c *Client) ReleaseSeries(ctx context.Context, releaseID int64, params ReleaseSeriesParams) ([]Series, error) {
	query, err := newReleaseSeriesQuery(releaseID, params)
	if err != nil {
		return nil, err
	}

	rows, err := c.getPages[seriesPage](ctx, "release/series", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("release %d series: %w", releaseID, err)
	}

	return rows, nil
}

func newReleaseSeriesQuery(releaseID int64, p ReleaseSeriesParams) (url.Values, error) {
	filters := seriesFilters{filter: p.Filter, tags: p.TagNames, excluded: p.ExcludeTagNames}
	if err := filters.validate(); err != nil {
		return nil, err
	}
	query, err := newReleaseQuery(releaseID, p.RealTimePeriod)
	if err != nil {
		return nil, err
	}
	setOrder(query, p.OrderBy, p.SortOrder)
	filters.set(query)

	return query, nil
}
