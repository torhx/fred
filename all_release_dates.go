package fred

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/talav/civil"
)

// AllReleaseDates returns the calendar across releases. By default FRED
// lists the latest dates first, starting with the current year's calendar.
func (c *Client) AllReleaseDates(ctx context.Context, params AllReleaseDatesParams) ([]ReleaseDate, error) {
	query, err := newAllReleaseDatesQuery(params)
	if err != nil {
		return nil, err
	}

	rows, err := c.getPages[releaseDatePage](ctx, "releases/dates", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("release calendar: %w", err)
	}

	return rows, nil
}

// AllReleaseDatesParams configures [Client.AllReleaseDates]. The zero value uses FRED's defaults.
type AllReleaseDatesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// IncludeNoData includes scheduled dates without observations when true.
	IncludeNoData *bool

	// OrderBy selects the attribute to sort by.
	OrderBy *CalendarOrderBy

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}

func newAllReleaseDatesQuery(p AllReleaseDatesParams) (url.Values, error) {
	query := url.Values{}
	if err := setRealTimePeriod(query, p.RealTimePeriod); err != nil {
		return nil, err
	}
	if p.IncludeNoData != nil {
		query.Set("include_release_dates_with_no_data", strconv.FormatBool(*p.IncludeNoData))
	}
	setOrder(query, p.OrderBy, p.SortOrder)

	return query, nil
}

// CalendarOrderBy selects the ordering attribute for [Client.AllReleaseDates].
type CalendarOrderBy string

const (
	// CalendarOrderByReleaseDate orders the calendar by publication date.
	CalendarOrderByReleaseDate CalendarOrderBy = "release_date"
	// CalendarOrderByReleaseID orders the calendar by release ID.
	CalendarOrderByReleaseID CalendarOrderBy = "release_id"
	// CalendarOrderByReleaseName orders the calendar by release name.
	CalendarOrderByReleaseName CalendarOrderBy = "release_name"
)
