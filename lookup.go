package fred

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/talav/civil"
)

// Release returns the catalog entries for one release ID. A historical
// lookup can return multiple versions of the same release.
func (c *Client) Release(ctx context.Context, releaseID int64, params ReleaseParams) ([]Release, error) {
	query, err := newReleaseQuery(releaseID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}

	rows, _, err := c.getPage[releasePage](ctx, "release", query)
	if err != nil {
		return nil, fmt.Errorf("release %d: %w", releaseID, err)
	}

	return rows, nil
}

// Series returns current or historical metadata for a series.
func (c *Client) Series(ctx context.Context, seriesID string, params SeriesParams) ([]Series, error) {
	query, err := newSeriesQuery(seriesID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}

	rows, _, err := c.getPage[seriesPage](ctx, "series", query)
	if err != nil {
		return nil, fmt.Errorf("series: %w", err)
	}

	return rows, nil
}

// SeriesRelease returns the release associated with a series. Pass its ID
// to [Client.ReleaseDates] to get the publication calendar.
func (c *Client) SeriesRelease(ctx context.Context, seriesID string, params SeriesReleaseParams) ([]Release, error) {
	query, err := newSeriesQuery(seriesID, params.RealTimePeriod)
	if err != nil {
		return nil, err
	}

	rows, _, err := c.getPage[releasePage](ctx, "series/release", query)
	if err != nil {
		return nil, fmt.Errorf("series/release: %w", err)
	}

	return rows, nil
}

// ReleaseParams configures [Client.Release]. The zero value uses FRED's defaults.
type ReleaseParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange
}

// SeriesParams configures [Client.Series]. The zero value uses FRED's defaults.
type SeriesParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange
}

// SeriesReleaseParams configures [Client.SeriesRelease]. The zero value uses FRED's defaults.
type SeriesReleaseParams struct {
	// RealTimePeriod selects the real-time interval, including its start and excluding its end.
	RealTimePeriod *civil.DateRange
}

func newReleaseQuery(id int64, period *civil.DateRange) (url.Values, error) {
	if id <= 0 {
		return nil, errors.New("release ID must be positive")
	}
	query := url.Values{"release_id": {strconv.FormatInt(id, 10)}}
	if err := setRealTimePeriod(query, period); err != nil {
		return nil, err
	}

	return query, nil
}

func newSeriesQuery(id string, period *civil.DateRange) (url.Values, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("series ID is required")
	}
	query := url.Values{"series_id": {id}}
	if err := setRealTimePeriod(query, period); err != nil {
		return nil, err
	}

	return query, nil
}
