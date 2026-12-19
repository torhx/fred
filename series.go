package fred

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/talav/civil"
)

// Series describes one version of an economic data series.
type Series struct {
	// ID identifies the series for [Client.Observations].
	ID string `json:"id"`

	// Title is the series name in FRED's catalog.
	Title string `json:"title"`

	// RealTimePeriod covers the days this catalog entry was current, excluding the end date.
	RealTimePeriod civil.DateRange `json:"real_time_period"`

	// ObservationPeriod spans the first through last observation, excluding the end date.
	ObservationPeriod civil.DateRange `json:"observation_period"`

	// Frequency describes how often observations are recorded.
	Frequency string `json:"frequency"`

	// FrequencyShort is FRED's abbreviation for the frequency.
	FrequencyShort string `json:"frequency_short"`

	// Units describes the scale and unit of measurement.
	Units string `json:"units"`

	// UnitsShort is the abbreviated unit label.
	UnitsShort string `json:"units_short"`

	// SeasonalAdjustment describes how seasonal effects are handled.
	SeasonalAdjustment string `json:"seasonal_adjustment"`

	// SeasonalAdjustmentShort is the abbreviated adjustment label.
	SeasonalAdjustmentShort string `json:"seasonal_adjustment_short"`

	// LastUpdated is the last update time with the UTC offset reported by FRED.
	LastUpdated time.Time `json:"last_updated"`

	// Popularity is FRED's popularity score for the series.
	Popularity int `json:"popularity"`

	// GroupPopularity is FRED's popularity score for the series group.
	GroupPopularity int `json:"group_popularity"`

	// Notes contains the source's description when supplied.
	Notes *string `json:"notes,omitempty"`
}

// SeriesFilter selects one catalog attribute and the value to match.
type SeriesFilter struct {
	// Variable identifies the attribute, such as [FilterFrequency].
	Variable SeriesFilterVariable

	// Value is the label FRED uses for the attribute, such as "Monthly".
	Value string
}

// SeriesFilterVariable identifies a filterable series attribute.
type SeriesFilterVariable string

const (
	// FilterFrequency matches a series frequency label.
	FilterFrequency SeriesFilterVariable = "frequency"
	// FilterUnits matches a series units label.
	FilterUnits SeriesFilterVariable = "units"
	// FilterSeasonalAdjustment matches a seasonal adjustment label.
	FilterSeasonalAdjustment SeriesFilterVariable = "seasonal_adjustment"
)

// SeriesOrderBy identifies a series attribute used for sorting.
type SeriesOrderBy string

const (
	// SeriesOrderByID orders series by identifier.
	SeriesOrderByID SeriesOrderBy = "series_id"
	// SeriesOrderByTitle orders series by title.
	SeriesOrderByTitle SeriesOrderBy = "title"
	// SeriesOrderByUnits orders series by units.
	SeriesOrderByUnits SeriesOrderBy = "units"
	// SeriesOrderByFrequency orders series by observation frequency.
	SeriesOrderByFrequency SeriesOrderBy = "frequency"
	// SeriesOrderBySeasonalAdjustment orders series by seasonal adjustment.
	SeriesOrderBySeasonalAdjustment SeriesOrderBy = "seasonal_adjustment"
	// SeriesOrderByRealTimeStart orders series by first real-time date.
	SeriesOrderByRealTimeStart SeriesOrderBy = "realtime_start"
	// SeriesOrderByRealTimeEnd orders series by last real-time date.
	SeriesOrderByRealTimeEnd SeriesOrderBy = "realtime_end"
	// SeriesOrderByLastUpdated orders series by update time.
	SeriesOrderByLastUpdated SeriesOrderBy = "last_updated"
	// SeriesOrderByObservationStart orders series by the first observation date.
	SeriesOrderByObservationStart SeriesOrderBy = "observation_start"
	// SeriesOrderByObservationEnd orders series by the last observation date.
	SeriesOrderByObservationEnd SeriesOrderBy = "observation_end"
	// SeriesOrderByPopularity orders series by popularity.
	SeriesOrderByPopularity SeriesOrderBy = "popularity"
	// SeriesOrderByGroupPopularity orders series by group popularity.
	SeriesOrderByGroupPopularity SeriesOrderBy = "group_popularity"
)

// SeriesOrderBySearchRank orders full-text search results by relevance.
const SeriesOrderBySearchRank SeriesOrderBy = "search_rank"

type seriesFilters struct {
	// filter matches a catalog attribute.
	filter *SeriesFilter

	// tags must all be present on each series.
	tags []string

	// excluded disqualifies series that carry any of these tags.
	excluded []string
}

func (p seriesFilters) validate() error {
	if len(p.excluded) > 0 && len(p.tags) == 0 {
		return errors.New("excluded tags require tag names")
	}
	if p.filter != nil {
		switch p.filter.Variable {
		case FilterFrequency, FilterUnits, FilterSeasonalAdjustment:
		default:
			return errors.New("invalid series filter variable")
		}
		if p.filter.Value == "" {
			return errors.New("series filter value is required")
		}
	}

	return nil
}

func (p seriesFilters) set(query url.Values) {
	if p.filter != nil {
		query.Set("filter_variable", string(p.filter.Variable))
		query.Set("filter_value", p.filter.Value)
	}
	if len(p.tags) > 0 {
		query.Set("tag_names", strings.Join(p.tags, ";"))
	}
	if len(p.excluded) > 0 {
		query.Set("exclude_tag_names", strings.Join(p.excluded, ";"))
	}
}

type seriesPage struct {
	// Count is the total series count across all pages.
	Count int `json:"count"`

	// Series uses FRED's spelling of the JSON collection key.
	Series []struct {
		// Series receives the metadata fields that require no conversion.
		Series

		// realTimeBounds identifies the catalog version.
		realTimeBounds

		// ObservationStart is the first observation date.
		ObservationStart civil.Date `json:"observation_start"`

		// ObservationEnd is the last included observation date.
		ObservationEnd civil.Date `json:"observation_end"`

		// LastUpdated overrides the embedded time.Time because FRED uses an hour-only offset.
		LastUpdated string `json:"last_updated"`
	} `json:"seriess"`
}

func (p seriesPage) rows() ([]Series, int, error) {
	rows := make([]Series, len(p.Series))
	for i := range p.Series {
		raw := &p.Series[i]
		period, err := raw.period()
		if err != nil {
			return nil, 0, fmt.Errorf("series %s real-time period: %w", raw.ID, err)
		}
		observations, err := civil.NewDateRange(raw.ObservationStart, raw.ObservationEnd.AddDays(1))
		if err != nil {
			return nil, 0, fmt.Errorf("series %s observation period: %w", raw.ID, err)
		}
		if raw.LastUpdated == "" {
			return nil, 0, fmt.Errorf("series %s last update is missing", raw.ID)
		}
		updated, err := time.Parse(timestampLayout, raw.LastUpdated)
		if err != nil {
			return nil, 0, fmt.Errorf("series %s last update: %w", raw.ID, err)
		}

		rows[i] = raw.Series
		rows[i].RealTimePeriod = period
		rows[i].ObservationPeriod = observations
		rows[i].LastUpdated = updated
	}

	return rows, p.Count, nil
}
