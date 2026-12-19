package fred

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/talav/civil"
)

// Category returns one node in FRED's category tree. ID zero is the root.
func (c *Client) Category(ctx context.Context, categoryID int64) (Category, error) {
	rows, err := c.categories(ctx, "category", categoryID, nil)
	if err != nil {
		return Category{}, err
	}
	if len(rows) == 0 {
		return Category{}, fmt.Errorf("category %d not found", categoryID)
	}

	return rows[0], nil
}

// CategoryChildren lists the immediate children of a category.
func (c *Client) CategoryChildren(ctx context.Context, categoryID int64, params CategoryChildrenParams) ([]Category, error) {
	return c.categories(ctx, "category/children", categoryID, params.RealTimePeriod)
}

// RelatedCategories follows category links across branches of the tree.
func (c *Client) RelatedCategories(ctx context.Context, categoryID int64, params RelatedCategoriesParams) ([]Category, error) {
	return c.categories(ctx, "category/related", categoryID, params.RealTimePeriod)
}

// SeriesCategories lists the categories containing a series.
func (c *Client) SeriesCategories(ctx context.Context, seriesID string, params SeriesCategoriesParams) ([]Category, error) {
	query, err := newSeriesQuery(seriesID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}

	rows, _, err := c.getPage[categoryPage](ctx, "series/categories", query)
	if err != nil {
		return nil, fmt.Errorf("series categories: %w", err)
	}

	return rows, nil
}

func (c *Client) categories(ctx context.Context, path string, categoryID int64, period *civil.DateRange) ([]Category, error) {
	query, err := newCategoryQuery(categoryID, period)
	if err != nil {
		return nil, err
	}

	rows, _, err := c.getPage[categoryPage](ctx, path, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return rows, nil
}

// CategoryChildrenParams configures [Client.CategoryChildren]. The zero value uses FRED’s defaults.
type CategoryChildrenParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange
}

// RelatedCategoriesParams configures [Client.RelatedCategories]. The zero value uses FRED’s defaults.
type RelatedCategoriesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange
}

// SeriesCategoriesParams configures [Client.SeriesCategories]. The zero value uses FRED’s defaults.
type SeriesCategoriesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange
}

// Category is a node in FRED's classification of economic data.
type Category struct {
	// ID identifies this node for [Client.CategoryChildren].
	ID int64 `json:"id"`

	// Name is the category label in the catalog.
	Name string `json:"name"`

	// ParentID identifies the next node toward the root.
	ParentID int64 `json:"parent_id"`

	// Notes contains the optional category description.
	Notes *string `json:"notes,omitempty"`
}

func newCategoryQuery(id int64, period *civil.DateRange) (url.Values, error) {
	if id < 0 {
		return nil, errors.New("category ID must be nonnegative")
	}
	query := url.Values{"category_id": {strconv.FormatInt(id, 10)}}
	if err := setRealTimePeriod(query, period); err != nil {
		return nil, err
	}

	return query, nil
}

type categoryPage struct {
	// Categories contains all matching nodes in FRED's response order.
	Categories []Category `json:"categories"`
}

//nolint:unparam // The page interface allows conversion errors. Categories decode directly.
func (p categoryPage) rows() ([]Category, int, error) {
	return p.Categories, len(p.Categories), nil
}
