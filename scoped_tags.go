package fred

import "context"

// CategoryTags lists tags on series in one category.
func (c *Client) CategoryTags(ctx context.Context, categoryID int64, params CategoryTagsParams) ([]Tag, error) {
	query, err := newCategoryQuery(categoryID, nil)
	if err != nil {
		return nil, err
	}

	return c.tags(ctx, "category/tags", query, TagsParams(params))
}

// CategoryRelatedTags lists related tags on series in one category.
func (c *Client) CategoryRelatedTags(ctx context.Context, categoryID int64, names []string, params CategoryRelatedTagsParams) ([]Tag, error) {
	query, err := newCategoryQuery(categoryID, nil)
	if err != nil {
		return nil, err
	}

	return c.relatedTags(ctx, "category/related_tags", query, names, RelatedTagsParams(params))
}

// ReleaseTags lists tags on series in one release.
func (c *Client) ReleaseTags(ctx context.Context, releaseID int64, params ReleaseTagsParams) ([]Tag, error) {
	query, err := newReleaseQuery(releaseID, nil)
	if err != nil {
		return nil, err
	}

	return c.tags(ctx, "release/tags", query, TagsParams(params))
}

// ReleaseRelatedTags lists related tags on series in one release.
func (c *Client) ReleaseRelatedTags(ctx context.Context, releaseID int64, names []string, params ReleaseRelatedTagsParams) ([]Tag, error) {
	query, err := newReleaseQuery(releaseID, nil)
	if err != nil {
		return nil, err
	}

	return c.relatedTags(ctx, "release/related_tags", query, names, RelatedTagsParams(params))
}

// SeriesSearchTags lists tags on series matching the search text.
func (c *Client) SeriesSearchTags(ctx context.Context, text string, params SeriesSearchTagsParams) ([]Tag, error) {
	query, err := newSearchQuery("series_search_text", text, nil)
	if err != nil {
		return nil, err
	}

	return c.tags(ctx, "series/search/tags", query, TagsParams(params))
}

// SeriesSearchRelatedTags lists related tags on series matching the search text.
func (c *Client) SeriesSearchRelatedTags(ctx context.Context, text string, names []string, params SeriesSearchRelatedTagsParams) ([]Tag, error) {
	query, err := newSearchQuery("series_search_text", text, nil)
	if err != nil {
		return nil, err
	}

	return c.relatedTags(ctx, "series/search/related_tags", query, names, RelatedTagsParams(params))
}

// CategoryTagsParams configures [Client.CategoryTags] with the filters in [TagsParams].
type CategoryTagsParams TagsParams

// CategoryRelatedTagsParams configures [Client.CategoryRelatedTags] with the filters in [RelatedTagsParams].
type CategoryRelatedTagsParams RelatedTagsParams

// ReleaseTagsParams configures [Client.ReleaseTags] with the filters in [TagsParams].
type ReleaseTagsParams TagsParams

// ReleaseRelatedTagsParams configures [Client.ReleaseRelatedTags] with the filters in [RelatedTagsParams].
type ReleaseRelatedTagsParams RelatedTagsParams

// SeriesSearchTagsParams configures [Client.SeriesSearchTags] with the filters in [TagsParams].
type SeriesSearchTagsParams TagsParams

// SeriesSearchRelatedTagsParams configures [Client.SeriesSearchRelatedTags] with the filters in [RelatedTagsParams].
type SeriesSearchRelatedTagsParams RelatedTagsParams
