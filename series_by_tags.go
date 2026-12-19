package fred

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/talav/civil"
)

// SeriesByTags lists the series that carry every supplied tag.
func (c *Client) SeriesByTags(ctx context.Context, names []string, params SeriesByTagsParams) ([]Series, error) {
	query, err := newSeriesByTagsQuery(names, params)
	if err != nil {
		return nil, err
	}

	rows, err := c.getPages[seriesPage](ctx, "tags/series", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("tags/series: %w", err)
	}

	return rows, nil
}

// SeriesByTagsParams configures [Client.SeriesByTags]. The zero value uses FRED’s defaults.
type SeriesByTagsParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// ExcludeTagNames excludes series with any of these tags.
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

func newSeriesByTagsQuery(names []string, p SeriesByTagsParams) (url.Values, error) {
	if err := validateTagNames(names); err != nil {
		return nil, err
	}
	query := url.Values{"tag_names": {strings.Join(names, ";")}}
	if len(p.ExcludeTagNames) > 0 {
		query.Set("exclude_tag_names", strings.Join(p.ExcludeTagNames, ";"))
	}
	if err := setRealTimePeriod(query, p.RealTimePeriod); err != nil {
		return nil, err
	}
	setOrder(query, p.OrderBy, p.SortOrder)

	return query, nil
}

func validateTagNames(names []string) error {
	if len(names) == 0 || len(names) == 1 && names[0] == "" {
		return errors.New("at least one tag is required")
	}

	return nil
}
