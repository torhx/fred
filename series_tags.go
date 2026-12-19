package fred

import (
	"context"
	"fmt"

	"github.com/talav/civil"
)

// SeriesTags lists the tags on one series in a single response.
func (c *Client) SeriesTags(ctx context.Context, seriesID string, params SeriesTagsParams) ([]Tag, error) {
	query, err := newSeriesQuery(seriesID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}
	setOrder(query, params.OrderBy, params.SortOrder)

	rows, _, err := c.getPage[tagPage](ctx, "series/tags", query)
	if err != nil {
		return nil, fmt.Errorf("series %s tags: %w", query.Get("series_id"), err)
	}

	return rows, nil
}

// SeriesTagsParams configures [Client.SeriesTags]. The zero value uses FRED’s defaults.
type SeriesTagsParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// OrderBy selects the attribute to sort by.
	OrderBy *TagOrderBy

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder
}
