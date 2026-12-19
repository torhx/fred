package fred

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/talav/civil"
)

// ReleaseTables returns the root of a release's tables or the subtree selected
// by [ReleaseTablesParams.ElementID]. The response also indexes elements by ID.
func (c *Client) ReleaseTables(ctx context.Context, releaseID int64, params ReleaseTablesParams) (ReleaseTable, error) {
	query, err := newReleaseTablesQuery(releaseID, params)
	if err != nil {
		return ReleaseTable{}, err
	}

	body, err := c.get(ctx, "release/tables", query)
	if err != nil {
		return ReleaseTable{}, fmt.Errorf("release %d tables: %w", releaseID, err)
	}

	var table ReleaseTable
	if err := json.Unmarshal(body, &table); err != nil {
		return ReleaseTable{}, fmt.Errorf("decode release %d tables: %w", releaseID, err)
	}

	return table, nil
}

// ReleaseTable represents a release's table of contents or one selected subtree.
type ReleaseTable struct {
	// ReleaseID identifies the release. FRED quotes the ID at the top level.
	ReleaseID int64 `json:"release_id,string"`

	// ElementID identifies the selected parent when supplied.
	ElementID *int64 `json:"element_id,omitempty"`

	// Name is the title of the selected parent when supplied.
	Name *string `json:"name,omitempty"`

	// Elements indexes the returned rows by element ID. An indexed row
	// can also appear under its parent's Children.
	Elements map[int64]ReleaseTableElement `json:"elements"`
}

// ReleaseTableElement is a heading or data row within a release table.
type ReleaseTableElement struct {
	// ElementID identifies this row for [ReleaseTablesParams.ElementID].
	ElementID int64 `json:"element_id"`

	// ReleaseID identifies the release containing this element.
	ReleaseID int64 `json:"release_id"`

	// ParentID identifies the enclosing element.
	ParentID int64 `json:"parent_id"`

	// SeriesID identifies a series when the row is linked to one.
	SeriesID *string `json:"series_id,omitempty"`

	// Type is the row classification supplied by FRED.
	Type string `json:"type"`

	// Name is the display label.
	Name string `json:"name"`

	// Line is the publisher's line label when available.
	Line *string `json:"line,omitempty"`

	// Level is the nesting depth within the table.
	Level int `json:"level,string"`

	// ObservationDate is the period label as displayed, which can be a month or quarter.
	ObservationDate *string `json:"observation_date,omitempty"`

	// ObservationValue preserves the table's displayed precision and missing markers.
	ObservationValue *string `json:"observation_value,omitempty"`

	// Children are nested rows in FRED's response order.
	Children []ReleaseTableElement `json:"children"`
}

// ReleaseTablesParams configures [Client.ReleaseTables]. The zero value uses FRED’s defaults.
type ReleaseTablesParams struct {
	// ElementID selects the parent of the subtree to fetch.
	ElementID *int64

	// IncludeObservationValues includes observation values on series rows when true.
	IncludeObservationValues *bool

	// ObservationDate overrides the latest available observation date.
	ObservationDate *civil.Date
}

func newReleaseTablesQuery(releaseID int64, p ReleaseTablesParams) (url.Values, error) {
	query, err := newReleaseQuery(releaseID, nil)
	if err != nil {
		return nil, err
	}
	if err := p.validate(); err != nil {
		return nil, err
	}

	if p.ElementID != nil {
		query.Set("element_id", strconv.FormatInt(*p.ElementID, 10))
	}
	if p.IncludeObservationValues != nil {
		query.Set("include_observation_values", strconv.FormatBool(*p.IncludeObservationValues))
	}
	if p.ObservationDate != nil {
		query.Set("observation_date", p.ObservationDate.String())
	}

	return query, nil
}

func (p ReleaseTablesParams) validate() error {
	if p.ObservationDate != nil && !p.ObservationDate.IsValid() {
		return errors.New("invalid observation date")
	}

	return nil
}
