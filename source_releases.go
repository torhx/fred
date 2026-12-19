package fred

import (
	"context"
	"fmt"

	"github.com/talav/civil"
)

// SourceReleases lists the releases published by a source.
func (c *Client) SourceReleases(ctx context.Context, sourceID int64, params SourceReleasesParams) ([]Release, error) {
	query, err := newSourceQuery(sourceID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}
	setOrder(query, params.OrderBy, params.SortOrder)

	rows, err := c.getPages[releasePage](ctx, "source/releases", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("source %d releases: %w", sourceID, err)
	}

	return rows, nil
}

// SourceReleasesParams configures [Client.SourceReleases]. The zero value uses FRED’s defaults.
type SourceReleasesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// OrderBy selects the attribute to sort by.
	OrderBy *ReleaseOrderBy

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}
