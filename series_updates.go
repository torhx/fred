package fred

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/talav/civil"
)

// SeriesUpdates lists series updated in the past two weeks, most recent first.
func (c *Client) SeriesUpdates(ctx context.Context, params SeriesUpdatesParams) ([]Series, error) {
	query, err := newSeriesUpdatesQuery(params)
	if err != nil {
		return nil, err
	}

	rows, err := c.getPages[seriesPage](ctx, "series/updates", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("series updates: %w", err)
	}

	return rows, nil
}

// SeriesUpdatesParams configures [Client.SeriesUpdates]. The zero value uses FRED’s defaults.
type SeriesUpdatesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// Window limits updates to two wall-clock times at minute precision.
	Window *UpdateWindow

	// Filter restricts the geographic scope of the series.
	Filter *UpdateFilter

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}

func newSeriesUpdatesQuery(p SeriesUpdatesParams) (url.Values, error) {
	query := url.Values{}
	if err := setRealTimePeriod(query, p.RealTimePeriod); err != nil {
		return nil, err
	}
	if p.Window != nil {
		const layout = "200601021504"
		query.Set("start_time", p.Window.Start.Format(layout))
		query.Set("end_time", p.Window.End.Format(layout))
	}
	if p.Filter != nil {
		query.Set("filter_value", string(*p.Filter))
	}

	return query, nil
}

// UpdateWindow supplies the two bounds FRED requires together.
// FRED accepts wall-clock minutes without a time zone.
type UpdateWindow struct {
	// Start is the lower bound on update times.
	Start time.Time

	// End is the upper bound on update times.
	End time.Time
}

// UpdateFilter selects the geographic scope for [Client.SeriesUpdates].
type UpdateFilter string

const (
	// UpdatesAll includes all updated series.
	UpdatesAll UpdateFilter = "all"
	// UpdatesMacro selects macroeconomic series.
	UpdatesMacro UpdateFilter = "macro"
	// UpdatesRegional selects regional series.
	UpdatesRegional UpdateFilter = "regional"
)
