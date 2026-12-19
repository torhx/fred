package fred

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"strconv"
	"time"

	"github.com/talav/civil"
)

// ReleaseObservations iterates over a release's series in FRED v2 order.
// It joins consecutive fragments of a series across pages. Limit controls
// the number of observations per request. Starting at a saved NextCursor
// omits any earlier observations of the first series.
//
// Breaking the loop stops further requests. A failure yields one error and
// ends iteration without emitting the unfinished series. A change to
// LastUpdated within one series is an error.
func (c *Client) ReleaseObservations(ctx context.Context, releaseID int64, params ReleaseObservationsParams) iter.Seq2[BulkSeries, error] {
	return func(yield func(BulkSeries, error) bool) {
		request := params
		var pending BulkSeries
		for {
			page, err := c.ReleaseObservationsPage(ctx, releaseID, request)
			if err != nil {
				yield(BulkSeries{}, err)

				return
			}

			// The last series on a page can continue on the next one.
			for _, series := range page.Series {
				if pending.ID == series.ID {
					if !pending.LastUpdated.Equal(series.LastUpdated) {
						yield(BulkSeries{}, fmt.Errorf("release %d series %s changed during download", releaseID, series.ID))

						return
					}
					pending.Observations = append(pending.Observations, series.Observations...)

					continue
				}
				if pending.ID != "" && !yield(pending, nil) {
					return
				}
				pending = series
			}
			if page.NextCursor == nil {
				if pending.ID != "" {
					yield(pending, nil)
				}

				return
			}
			request.NextCursor = page.NextCursor
		}
	}
}

// ReleaseObservationsPage fetches one FRED v2 page with release metadata.
// Use this method to save a cursor or process individual page fragments.
func (c *Client) ReleaseObservationsPage(ctx context.Context, releaseID int64, params ReleaseObservationsParams) (ReleaseObservationsPage, error) {
	query, err := newReleaseQuery(releaseID, nil)
	if err != nil {
		return ReleaseObservationsPage{}, err
	}
	query.Set("format", "json")
	if params.Limit != nil {
		if *params.Limit < 1 || *params.Limit > 500_000 {
			return ReleaseObservationsPage{}, errors.New("observation limit must be between 1 and 500000")
		}
		query.Set("limit", strconv.Itoa(*params.Limit))
	}
	if params.NextCursor != nil {
		query.Set("next_cursor", *params.NextCursor)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+"v2/release/observations", nil)
	if err != nil {
		return ReleaseObservationsPage{}, fmt.Errorf("build release observations request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.URL.RawQuery = query.Encode()

	body, err := c.do(req)
	if err != nil {
		return ReleaseObservationsPage{}, fmt.Errorf("release %d observations: %w", releaseID, err)
	}

	page, err := decodeReleaseObservationsPage(body, params.NextCursor)
	if err != nil {
		return ReleaseObservationsPage{}, fmt.Errorf("decode release %d observations: %w", releaseID, err)
	}

	return page, nil
}

// ReleaseObservationsParams selects observations from one FRED v2 release.
type ReleaseObservationsParams struct {
	// Limit caps observations per page across all series, from 1 to 500,000.
	// The default is 500,000.
	Limit *int

	// NextCursor continues after the previous page. Leave it nil for the first request.
	NextCursor *string
}

// ReleaseObservationsPage contains one response from [Client.ReleaseObservationsPage].
type ReleaseObservationsPage struct {
	// Release describes the dataset and its publishers.
	Release BulkRelease

	// Series contains the series fragments in this page, in response order.
	Series []BulkSeries

	// NextCursor is the opaque continuation token, nil on the last page.
	NextCursor *string
}

// BulkRelease describes a release in FRED v2.
type BulkRelease struct {
	// ID identifies the release in FRED's catalog.
	ID int64

	// Name is the release title.
	Name string

	// URL points to the release at its publisher.
	URL string

	// Sources lists the agencies publishing the release.
	Sources []BulkSource
}

// BulkSource describes a FRED v2 release publisher.
type BulkSource struct {
	// Name is the publishing agency's name.
	Name string

	// URL points to the agency.
	URL string

	// Notes contains additional information when supplied.
	Notes *string
}

// BulkSeries holds a series and the observations retrieved from a FRED v2 release.
type BulkSeries struct {
	// ID identifies the series in FRED's catalog.
	ID string

	// Title is the series name.
	Title string

	// Frequency describes how often observations are recorded.
	Frequency string

	// Units describes the scale and unit of measurement.
	Units string

	// SeasonalAdjustment describes how seasonal effects are handled.
	SeasonalAdjustment string

	// LastUpdated records when FRED last updated the series, in UTC.
	LastUpdated time.Time

	// CopyrightID describes restrictions on reuse of the data.
	CopyrightID string

	// Notes contains the source's description, which may be empty.
	Notes string

	// Observations contains values in FRED's response order.
	Observations []BulkObservation
}

// BulkObservation is one point in a FRED v2 series.
type BulkObservation struct {
	// Date is the day associated with the value.
	Date civil.Date

	// Value is nil for a missing observation and non-nil for a reported zero.
	Value *float64
}

type bulkResponse struct {
	// HasMore indicates that FRED has another page.
	HasMore bool `json:"has_more"`

	// NextCursor identifies the next page when HasMore is true.
	NextCursor *string `json:"next_cursor"`

	// Release is the metadata repeated on each page.
	Release bulkReleaseResponse `json:"release"`

	// Series holds the fragments returned for this cursor.
	Series []bulkSeriesResponse `json:"series"`
}

func decodeReleaseObservationsPage(body []byte, cursor *string) (ReleaseObservationsPage, error) {
	var r bulkResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return ReleaseObservationsPage{}, err
	}

	var page ReleaseObservationsPage
	if r.HasMore {
		if r.NextCursor == nil || *r.NextCursor == "" || (cursor != nil && *cursor == *r.NextCursor) {
			return ReleaseObservationsPage{}, errors.New("release observations cursor did not advance")
		}
		page.NextCursor = r.NextCursor
	}

	page.Release = r.Release.release()
	page.Series = make([]BulkSeries, len(r.Series))
	for i, raw := range r.Series {
		if raw.ID == "" {
			return ReleaseObservationsPage{}, fmt.Errorf("missing series ID at index %d", i)
		}
		series, err := raw.series()
		if err != nil {
			return ReleaseObservationsPage{}, fmt.Errorf("series %s: %w", raw.ID, err)
		}
		page.Series[i] = series
	}

	return page, nil
}

type bulkReleaseResponse struct {
	// ID identifies the release.
	ID int64 `json:"release_id"`

	// Name is the release title.
	Name string `json:"name"`

	// URL is the release's original location.
	URL string `json:"url"`

	// Sources lists the publishing agencies.
	Sources []struct {
		// Name identifies the publisher.
		Name string `json:"name"`

		// URL points to the publisher's site.
		URL string `json:"url"`

		// Notes describes the publisher when available.
		Notes *string `json:"notes"`
	} `json:"sources"`
}

func (r bulkReleaseResponse) release() BulkRelease {
	release := BulkRelease{
		ID:      r.ID,
		Name:    r.Name,
		URL:     r.URL,
		Sources: make([]BulkSource, len(r.Sources)),
	}
	for i, source := range r.Sources {
		release.Sources[i] = BulkSource(source)
	}

	return release
}

type bulkSeriesResponse struct {
	// ID identifies the series across pages.
	ID string `json:"series_id"`

	// Title is the series name.
	Title string `json:"title"`

	// Frequency is the interval between observations.
	Frequency string `json:"frequency"`

	// Units describes the observation scale.
	Units string `json:"units"`

	// SeasonalAdjustment is the adjustment label.
	SeasonalAdjustment string `json:"seasonal_adjustment"`

	// LastUpdated is the series timestamp in RFC 3339 format.
	LastUpdated time.Time `json:"last_updated"`

	// CopyrightID describes data use restrictions.
	CopyrightID string `json:"copyright_id"`

	// Notes contains the series description.
	Notes string `json:"notes"`

	// Observations holds the points on this page only.
	Observations []struct {
		// Date is the observation day.
		Date civil.Date `json:"date"`

		// Value is a numeric string or a period for missing data.
		Value string `json:"value"`
	} `json:"observations"`
}

func (r bulkSeriesResponse) series() (BulkSeries, error) {
	observations := make([]BulkObservation, len(r.Observations))
	values := make([]float64, len(observations))
	for i, raw := range r.Observations {
		value, err := observationValue(&values[i], raw.Value)
		if err != nil {
			return BulkSeries{}, fmt.Errorf("observation %d value: %w", i, err)
		}
		observations[i] = BulkObservation{Date: raw.Date, Value: value}
	}

	return BulkSeries{
		ID:                 r.ID,
		Title:              r.Title,
		Frequency:          r.Frequency,
		Units:              r.Units,
		SeasonalAdjustment: r.SeasonalAdjustment,
		LastUpdated:        r.LastUpdated,
		CopyrightID:        r.CopyrightID,
		Notes:              r.Notes,
		Observations:       observations,
	}, nil
}
