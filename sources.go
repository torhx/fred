package fred

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/talav/civil"
)

// Sources lists FRED publishers in source ID order by default.
func (c *Client) Sources(ctx context.Context, params SourcesParams) ([]Source, error) {
	query := url.Values{}
	if err := setRealTimePeriod(query, params.RealTimePeriod); err != nil {
		return nil, err
	}
	setOrder(query, params.OrderBy, params.SortOrder)

	rows, err := c.getPages[sourcePage](ctx, "sources", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("sources: %w", err)
	}

	return rows, nil
}

// Source returns current or historical metadata for one publisher.
func (c *Client) Source(ctx context.Context, sourceID int64, params SourceParams) ([]Source, error) {
	query, err := newSourceQuery(sourceID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}

	rows, _, err := c.getPage[sourcePage](ctx, "source", query)
	if err != nil {
		return nil, fmt.Errorf("source %d: %w", sourceID, err)
	}

	return rows, nil
}

// ReleaseSources lists the publishers of a release.
func (c *Client) ReleaseSources(ctx context.Context, releaseID int64, params ReleaseSourcesParams) ([]Source, error) {
	query, err := newReleaseQuery(releaseID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}

	rows, _, err := c.getPage[sourcePage](ctx, "release/sources", query)
	if err != nil {
		return nil, fmt.Errorf("release %d sources: %w", releaseID, err)
	}

	return rows, nil
}

// SourcesParams configures [Client.Sources]. The zero value uses FRED’s defaults.
type SourcesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// OrderBy selects the attribute to sort by.
	OrderBy *SourceOrderBy

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}

// SourceParams configures [Client.Source]. The zero value uses FRED’s defaults.
type SourceParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange
}

// ReleaseSourcesParams configures [Client.ReleaseSources]. The zero value uses FRED’s defaults.
type ReleaseSourcesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange
}

// SourceOrderBy selects the ordering attribute for [Client.Sources].
type SourceOrderBy string

const (
	// SourceOrderByID orders publishers by ID.
	SourceOrderByID SourceOrderBy = "source_id"
	// SourceOrderByName orders publishers by name.
	SourceOrderByName SourceOrderBy = "name"
	// SourceOrderByRealTimeStart orders versions by their first real-time date.
	SourceOrderByRealTimeStart SourceOrderBy = "realtime_start"
	// SourceOrderByRealTimeEnd orders versions by their last real-time date.
	SourceOrderByRealTimeEnd SourceOrderBy = "realtime_end"
)

// Source is one version of a FRED data publisher's catalog entry.
type Source struct {
	// ID identifies the publisher for [Client.SourceReleases].
	ID int64 `json:"id"`

	// Name is the publisher's catalog name.
	Name string `json:"name"`

	// Link is the publisher's URL when available.
	Link *string `json:"link,omitempty"`

	// Notes contains FRED's description when available.
	Notes *string `json:"notes,omitempty"`

	// RealTimePeriod covers the days this entry was current, excluding the end date.
	RealTimePeriod civil.DateRange `json:"real_time_period"`
}

func newSourceQuery(id int64, period *civil.DateRange) (url.Values, error) {
	if id <= 0 {
		return nil, errors.New("source ID must be positive")
	}
	query := url.Values{"source_id": {strconv.FormatInt(id, 10)}}
	if err := setRealTimePeriod(query, period); err != nil {
		return nil, err
	}

	return query, nil
}

type sourcePage struct {
	// Count is the total number of entries for paginated requests.
	Count int `json:"count"`

	// Sources contains publishers in FRED's response order.
	Sources []struct {
		// Source receives the fields that require no conversion.
		Source

		// realTimeBounds identifies this catalog version.
		realTimeBounds
	} `json:"sources"`
}

func (p sourcePage) rows() ([]Source, int, error) {
	rows := make([]Source, len(p.Sources))
	for i, raw := range p.Sources {
		period, err := raw.period()
		if err != nil {
			return nil, 0, fmt.Errorf("source %d real-time period: %w", raw.ID, err)
		}
		rows[i] = raw.Source
		rows[i].RealTimePeriod = period
	}

	return rows, p.Count, nil
}
