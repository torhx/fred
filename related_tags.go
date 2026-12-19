package fred

import (
	"context"
	"net/url"
	"strings"

	"github.com/talav/civil"
)

// RelatedTags finds tags on series that carry all the supplied names.
func (c *Client) RelatedTags(ctx context.Context, names []string, params RelatedTagsParams) ([]Tag, error) {
	return c.relatedTags(ctx, "related_tags", url.Values{}, names, params)
}

func (c *Client) relatedTags(ctx context.Context, path string, query url.Values, names []string, p RelatedTagsParams) ([]Tag, error) {
	if err := validateTagNames(names); err != nil {
		return nil, err
	}
	if len(p.ExcludeTagNames) > 0 {
		query.Set("exclude_tag_names", strings.Join(p.ExcludeTagNames, ";"))
	}

	return c.tags(ctx, path, query, TagsParams{
		RealTimePeriod: p.RealTimePeriod,
		TagNames:       names,
		TagGroupID:     p.TagGroupID,
		SearchText:     p.SearchText,
		OrderBy:        p.OrderBy,
		SortOrder:      p.SortOrder,
		Offset:         p.Offset,
		Limit:          p.Limit,
	})
}

// RelatedTagsParams configures [Client.RelatedTags]. The zero value uses FRED’s defaults.
type RelatedTagsParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// ExcludeTagNames excludes series with any of these tags.
	ExcludeTagNames []string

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
