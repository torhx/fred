package fred

import (
	"context"
	"fmt"

	"github.com/talav/civil"
)

// VintageDates lists the dates when FRED added or revised values for a series.
func (c *Client) VintageDates(ctx context.Context, seriesID string, params VintageDatesParams) ([]civil.Date, error) {
	query, err := newSeriesQuery(seriesID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}
	if params.SortOrder != nil {
		query.Set("sort_order", string(*params.SortOrder))
	}

	rows, err := c.getPages[vintageDatePage](ctx, "series/vintagedates", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("series %s vintage dates: %w", query.Get("series_id"), err)
	}

	return rows, nil
}

// VintageDatesParams configures [Client.VintageDates]. The zero value uses FRED’s defaults.
type VintageDatesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}

type vintageDatePage struct {
	// Count is the total number of vintage dates.
	Count int `json:"count"`

	// Dates are the days on which series values changed.
	Dates []civil.Date `json:"vintage_dates"`
}

//nolint:unparam // The page interface allows conversion errors. Dates decode directly.
func (p vintageDatePage) rows() ([]civil.Date, int, error) {
	return p.Dates, p.Count, nil
}
