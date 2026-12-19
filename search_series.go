package fred

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/talav/civil"
)

// SearchSeries matches series by full text or ID pattern. FRED ranks
// full-text matches by relevance by default.
func (c *Client) SearchSeries(ctx context.Context, text string, params SearchSeriesParams) ([]Series, error) {
	query, err := newSearchSeriesQuery(text, params)
	if err != nil {
		return nil, err
	}

	rows, err := c.getPages[seriesPage](ctx, "series/search", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("series/search: %w", err)
	}

	return rows, nil
}

// SearchSeriesParams configures [Client.SearchSeries]. The zero value uses FRED’s defaults.
type SearchSeriesParams struct {
	// SearchType selects full-text matching or an ID pattern.
	SearchType *SeriesSearchType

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

// SeriesSearchType selects how FRED matches a series search.
type SeriesSearchType string

const (
	// SearchFullText matches words in the series metadata.
	SearchFullText SeriesSearchType = "full_text"
	// SearchSeriesID matches a series ID pattern.
	SearchSeriesID SeriesSearchType = "series_id"
)

func newSearchQuery(key, text string, period *civil.DateRange) (url.Values, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, errors.New("series search text is required")
	}
	query := url.Values{key: {text}}
	if err := setRealTimePeriod(query, period); err != nil {
		return nil, err
	}

	return query, nil
}

func newSearchSeriesQuery(text string, p SearchSeriesParams) (url.Values, error) {
	query, err := newSearchQuery("search_text", text, p.RealTimePeriod)
	if err != nil {
		return nil, err
	}
	filters := seriesFilters{filter: p.Filter, tags: p.TagNames, excluded: p.ExcludeTagNames}
	if err := filters.validate(); err != nil {
		return nil, err
	}
	if p.SearchType != nil {
		query.Set("search_type", string(*p.SearchType))
	}
	setOrder(query, p.OrderBy, p.SortOrder)
	filters.set(query)

	return query, nil
}
