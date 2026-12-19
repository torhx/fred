package fred

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/talav/civil"
)

// Tags lists the FRED tag catalog, optionally restricted to named tags.
func (c *Client) Tags(ctx context.Context, params TagsParams) ([]Tag, error) {
	return c.tags(ctx, "tags", url.Values{}, params)
}

func (c *Client) tags(ctx context.Context, path string, query url.Values, p TagsParams) ([]Tag, error) {
	if err := setRealTimePeriod(query, p.RealTimePeriod); err != nil {
		return nil, err
	}
	if len(p.TagNames) > 0 {
		query.Set("tag_names", strings.Join(p.TagNames, ";"))
	}
	if p.TagGroupID != nil {
		query.Set("tag_group_id", *p.TagGroupID)
	}
	if p.SearchText != nil {
		// Series searches carry independent filters for series and tag text.
		key := "search_text"
		if strings.HasPrefix(path, "series/search/") {
			key = "tag_search_text"
		}
		query.Set(key, *p.SearchText)
	}
	setOrder(query, p.OrderBy, p.SortOrder)

	rows, err := c.getPages[tagPage](ctx, path, query, p.Offset, p.Limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return rows, nil
}

// Tag describes a FRED classification attached to economic data series.
type Tag struct {
	// Name identifies the tag for [Client.SeriesByTags].
	Name string `json:"name"`

	// GroupID identifies the tag group, such as "geo" for geography.
	GroupID string `json:"group_id"`

	// Notes is the optional description supplied by FRED.
	Notes *string `json:"notes,omitempty"`

	// Created is the creation time with FRED's UTC offset.
	Created time.Time `json:"created"`

	// Popularity is FRED's popularity score for the tag.
	Popularity int `json:"popularity"`

	// SeriesCount counts series associated with this tag.
	SeriesCount int `json:"series_count"`
}

// TagsParams configures [Client.Tags]. The zero value uses FRED’s defaults.
type TagsParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// TagNames limits the results to the listed names.
	TagNames []string

	// TagGroupID restricts matches to a group such as geo.
	TagGroupID *string

	// SearchText matches words in the tag labels.
	SearchText *string

	// OrderBy selects the attribute to sort by.
	OrderBy *TagOrderBy

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}

// TagOrderBy identifies an attribute for sorting tags.
type TagOrderBy string

const (
	// TagOrderBySeriesCount orders by number of associated series.
	TagOrderBySeriesCount TagOrderBy = "series_count"
	// TagOrderByPopularity orders by popularity score.
	TagOrderByPopularity TagOrderBy = "popularity"
	// TagOrderByCreated orders by creation time.
	TagOrderByCreated TagOrderBy = "created"
	// TagOrderByName orders by tag name.
	TagOrderByName TagOrderBy = "name"
	// TagOrderByGroupID orders by group identifier.
	TagOrderByGroupID TagOrderBy = "group_id"
)

type tagPage struct {
	// Count is the number of tags across pages.
	Count int `json:"count"`

	// Tags contains one batch of matching tags.
	Tags []struct {
		// Tag holds the fields that decode directly.
		Tag

		// Created carries FRED's timestamp with an hour-only UTC offset.
		Created string `json:"created"`
	} `json:"tags"`
}

func (p tagPage) rows() ([]Tag, int, error) {
	rows := make([]Tag, len(p.Tags))
	for i, raw := range p.Tags {
		if raw.Created == "" {
			return nil, 0, fmt.Errorf("tag %s creation time is missing", raw.Name)
		}
		created, err := time.Parse(timestampLayout, raw.Created)
		if err != nil {
			return nil, 0, fmt.Errorf("tag %s creation time: %w", raw.Name, err)
		}
		rows[i] = raw.Tag
		rows[i].Created = created
	}

	return rows, p.Count, nil
}
