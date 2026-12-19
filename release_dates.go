package fred

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/talav/civil"
)

// ReleaseDates returns dates for one release in FRED's response order,
// earliest first by default. FRED searches the full real-time period and
// excludes scheduled dates without data unless requested.
func (c *Client) ReleaseDates(ctx context.Context, releaseID int64, params ReleaseDatesParams) ([]ReleaseDate, error) {
	query, err := newReleaseQuery(releaseID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}
	if params.IncludeNoData != nil {
		query.Set("include_release_dates_with_no_data", strconv.FormatBool(*params.IncludeNoData))
	}
	if params.SortOrder != nil {
		query.Set("sort_order", string(*params.SortOrder))
	}

	dates, err := c.getPages[releaseDatePage](ctx, "release/dates", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("release %d dates: %w", releaseID, err)
	}

	return dates, nil
}

// ReleaseDatesParams configures [Client.ReleaseDates]. The zero value uses FRED's defaults.
type ReleaseDatesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// IncludeNoData includes scheduled dates without observations when true.
	IncludeNoData *bool

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}

// ReleaseDate is a publication day. The optional catalog update timestamp
// gives no guarantee of when individual observations became available.
type ReleaseDate struct {
	// ReleaseID identifies the release in FRED's catalog.
	ReleaseID int64 `json:"release_id"`

	// ReleaseName is supplied by [Client.AllReleaseDates].
	ReleaseName *string `json:"release_name,omitempty"`

	// ReleaseLastUpdated is the catalog update time, or nil if FRED omits it or leaves it blank.
	ReleaseLastUpdated *time.Time `json:"release_last_updated,omitempty"`

	// Date is the calendar day supplied by the publisher.
	Date civil.Date `json:"date"`
}

type releaseDatePage struct {
	// Count is the total number of dates reported by FRED.
	Count int `json:"count"`

	// Dates contains one page in FRED's response order.
	Dates []struct {
		// ReleaseDate holds the fields that decode directly.
		ReleaseDate

		// Updated overrides the embedded timestamp because FRED uses an hour-only offset.
		Updated string `json:"release_last_updated"`
	} `json:"release_dates"`
}

func (p releaseDatePage) rows() ([]ReleaseDate, int, error) {
	if p.Dates == nil {
		return nil, p.Count, nil
	}

	rows := make([]ReleaseDate, len(p.Dates))
	for i, raw := range p.Dates {
		rows[i] = raw.ReleaseDate
		if raw.Updated == "" {
			continue
		}
		updated, err := time.Parse(timestampLayout, raw.Updated)
		if err != nil {
			return nil, 0, fmt.Errorf("release %d last update: %w", raw.ReleaseID, err)
		}
		rows[i].ReleaseLastUpdated = &updated
	}

	return rows, p.Count, nil
}
