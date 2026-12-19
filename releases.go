package fred

import (
	"context"
	"fmt"
	"net/url"

	"github.com/talav/civil"
)

// Releases returns today's catalog in ascending release ID order by default.
// A historical query can return multiple versions of a release.
func (c *Client) Releases(ctx context.Context, params ReleasesParams) ([]Release, error) {
	query := url.Values{}
	if err := setRealTimePeriod(query, params.RealTimePeriod); err != nil {
		return nil, err
	}
	setOrder(query, params.OrderBy, params.SortOrder)

	rows, err := c.getPages[releasePage](ctx, "releases", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("release catalog: %w", err)
	}

	return rows, nil
}

// ReleasesParams configures [Client.Releases]. The zero value uses FRED's defaults.
type ReleasesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange

	// OrderBy selects the attribute to sort by.
	OrderBy *ReleaseOrderBy

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}

// ReleaseOrderBy selects the ordering attribute for [Client.Releases].
type ReleaseOrderBy string

const (
	// ReleaseOrderByID orders releases by catalog ID.
	ReleaseOrderByID ReleaseOrderBy = "release_id"
	// ReleaseOrderByName orders releases by title.
	ReleaseOrderByName ReleaseOrderBy = "name"
	// ReleaseOrderByPressRelease groups releases by press release status.
	ReleaseOrderByPressRelease ReleaseOrderBy = "press_release"
	// ReleaseOrderByRealTimeStart orders versions by their first real-time date.
	ReleaseOrderByRealTimeStart ReleaseOrderBy = "realtime_start"
	// ReleaseOrderByRealTimeEnd orders versions by their last real-time date.
	ReleaseOrderByRealTimeEnd ReleaseOrderBy = "realtime_end"
)

// Release is one version of a FRED release catalog entry.
type Release struct {
	// ID identifies the release for [Client.ReleaseDates].
	ID int64

	// Name is the title FRED lists for the release.
	Name string

	// PressRelease reports whether FRED classifies the entry as a press release.
	PressRelease bool

	// Link is the publisher's URL when available.
	Link *string

	// Notes contains FRED's description when available.
	Notes *string

	// RealTimePeriod covers the days this entry was current in the response.
	// Its start is inclusive and its end is exclusive.
	RealTimePeriod civil.DateRange
}

type releasePage struct {
	// Count is the number of catalog entries across all pages.
	Count int `json:"count"`

	// Releases contains one page of catalog entries in FRED's response order.
	Releases []struct {
		// realTimeBounds identifies the version of this catalog entry.
		realTimeBounds

		// ID is FRED's catalog identifier.
		ID int64 `json:"id"`

		// Name is the release title for this period.
		Name string `json:"name"`

		// PressRelease is FRED's press release classification.
		PressRelease bool `json:"press_release"`

		// Link is the optional source URL.
		Link *string `json:"link"`

		// Notes holds the optional release description.
		Notes *string `json:"notes"`
	} `json:"releases"`
}

func (p releasePage) rows() ([]Release, int, error) {
	rows := make([]Release, len(p.Releases))
	for i, raw := range p.Releases {
		period, err := raw.period()
		if err != nil {
			return nil, 0, fmt.Errorf("release %d real-time period: %w", raw.ID, err)
		}

		rows[i] = Release{
			ID:             raw.ID,
			Name:           raw.Name,
			PressRelease:   raw.PressRelease,
			Link:           raw.Link,
			Notes:          raw.Notes,
			RealTimePeriod: period,
		}
	}

	return rows, p.Count, nil
}
