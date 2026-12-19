package fred

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/talav/civil"
)

// Observations returns the values of one series in FRED's response order.
// By default FRED supplies today's vintage for all observation dates.
// Historical queries can return several revisions for the same date.
func (c *Client) Observations(ctx context.Context, seriesID string, params ObservationsParams) ([]Observation, error) {
	return c.fetchObservations[observationPage](ctx, seriesID, "", params)
}

// VintageObservations groups all available values by observation date and
// vintage date (FRED output type 2). Use [ObservationsParams.VintageDates] to compare snapshots.
func (c *Client) VintageObservations(ctx context.Context, seriesID string, params ObservationsParams) ([]VintageObservation, error) {
	return c.fetchObservations[vintageObservationPage](ctx, seriesID, "2", params)
}

// RevisedObservations groups only new or changed values by observation date
// and vintage date (FRED output type 3).
func (c *Client) RevisedObservations(ctx context.Context, seriesID string, params ObservationsParams) ([]VintageObservation, error) {
	return c.fetchObservations[vintageObservationPage](ctx, seriesID, "3", params)
}

// InitialObservations returns the first published values and their release
// dates (FRED output type 4).
func (c *Client) InitialObservations(ctx context.Context, seriesID string, params ObservationsParams) ([]InitialObservation, error) {
	return c.fetchObservations[initialObservationPage](ctx, seriesID, "4", params)
}

func (c *Client) fetchObservations[P page[T], T any](ctx context.Context, seriesID, outputType string, params ObservationsParams) ([]T, error) {
	query, err := newObservationsQuery(seriesID, params)
	if err != nil {
		return nil, err
	}

	if outputType != "" {
		query.Set("output_type", outputType)
	}

	rows, err := c.getPages[P](ctx, "series/observations", query, params.Offset, params.Limit)
	if err != nil {
		return nil, fmt.Errorf("series %s observations: %w", query.Get("series_id"), err)
	}

	return rows, nil
}

// ObservationsParams configures [Client.Observations], [Client.VintageObservations],
// [Client.RevisedObservations] and [Client.InitialObservations]. The zero value uses FRED's defaults.
type ObservationsParams struct {
	// RealTimePeriod selects revisions current during this interval, excluding its end.
	RealTimePeriod *civil.DateRange

	// ObservationPeriod selects dates being measured, excluding the end date.
	ObservationPeriod *civil.DateRange

	// VintageDates selects specific revisions. It must be nil when RealTimePeriod
	// is set. A non-nil slice must contain at least one date.
	VintageDates []civil.Date

	// Units selects a transformation, defaulting to the original values.
	Units *ObservationUnits

	// Frequency requests aggregation to a lower frequency.
	Frequency *ObservationFrequency

	// AggregationMethod overrides averaging when Frequency is set.
	AggregationMethod *AggregationMethod

	// SortOrder overrides FRED's default sort direction.
	SortOrder *SortOrder

	// Offset requests one page starting at this zero-based row.
	Offset *int

	// Limit requests one page with at most this many rows.
	Limit *int
}

func newObservationsQuery(seriesID string, p ObservationsParams) (url.Values, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	query, err := newSeriesQuery(seriesID, p.RealTimePeriod)
	if err != nil {
		return nil, err
	}
	setPeriod(query, "observation_start", "observation_end", p.ObservationPeriod)
	if len(p.VintageDates) > 0 {
		dates := make([]string, len(p.VintageDates))
		for i, date := range p.VintageDates {
			dates[i] = date.String()
		}
		query.Set("vintage_dates", strings.Join(dates, ","))
	}
	if p.Units != nil {
		query.Set("units", string(*p.Units))
	}
	if p.Frequency != nil {
		query.Set("frequency", string(*p.Frequency))
	}
	if p.AggregationMethod != nil {
		query.Set("aggregation_method", string(*p.AggregationMethod))
	}
	if p.SortOrder != nil {
		query.Set("sort_order", string(*p.SortOrder))
	}

	return query, nil
}

func (p ObservationsParams) validate() error {
	switch {
	case p.ObservationPeriod != nil && !p.ObservationPeriod.IsValid():
		return errors.New("invalid observation period")
	case p.VintageDates != nil && len(p.VintageDates) == 0:
		return errors.New("vintage dates must not be empty")
	case p.RealTimePeriod != nil && p.VintageDates != nil:
		return errors.New("specify either a real-time period or vintage dates")
	}
	for _, date := range p.VintageDates {
		if !date.IsValid() {
			return errors.New("invalid vintage date")
		}
	}

	return nil
}

// ObservationUnits selects a transformation of the published values.
type ObservationUnits string

const (
	// UnitsLevels keeps the reported values.
	UnitsLevels ObservationUnits = "lin"
	// UnitsChange returns the difference from the previous period.
	UnitsChange ObservationUnits = "chg"
	// UnitsChangeYearAgo returns the difference from a year earlier.
	UnitsChangeYearAgo ObservationUnits = "ch1"
	// UnitsPercentChange returns the percentage change since the previous period.
	UnitsPercentChange ObservationUnits = "pch"
	// UnitsPercentChangeYearAgo returns the percentage change since a year earlier.
	UnitsPercentChangeYearAgo ObservationUnits = "pc1"
	// UnitsCompoundedAnnualRate returns the annualized compound growth rate.
	UnitsCompoundedAnnualRate ObservationUnits = "pca"
	// UnitsContinuousRate returns the continuously compounded growth rate.
	UnitsContinuousRate ObservationUnits = "cch"
	// UnitsContinuousAnnualRate annualizes the continuously compounded rate.
	UnitsContinuousAnnualRate ObservationUnits = "cca"
	// UnitsNaturalLog takes the natural logarithm.
	UnitsNaturalLog ObservationUnits = "log"
)

// ObservationFrequency selects the observation interval used for aggregation.
type ObservationFrequency string

const (
	// FrequencyDaily requests daily observations.
	FrequencyDaily ObservationFrequency = "d"
	// FrequencyWeekly requests weekly observations.
	FrequencyWeekly ObservationFrequency = "w"
	// FrequencyBiweekly requests biweekly observations.
	FrequencyBiweekly ObservationFrequency = "bw"
	// FrequencyMonthly requests monthly observations.
	FrequencyMonthly ObservationFrequency = "m"
	// FrequencyQuarterly requests quarterly observations.
	FrequencyQuarterly ObservationFrequency = "q"
	// FrequencySemiannual requests semiannual observations.
	FrequencySemiannual ObservationFrequency = "sa"
	// FrequencyAnnual requests annual observations.
	FrequencyAnnual ObservationFrequency = "a"
	// FrequencyWeeklyEndingFriday ends each week on Friday.
	FrequencyWeeklyEndingFriday ObservationFrequency = "wef"
	// FrequencyWeeklyEndingThursday ends each week on Thursday.
	FrequencyWeeklyEndingThursday ObservationFrequency = "weth"
	// FrequencyWeeklyEndingWednesday ends each week on Wednesday.
	FrequencyWeeklyEndingWednesday ObservationFrequency = "wew"
	// FrequencyWeeklyEndingTuesday ends each week on Tuesday.
	FrequencyWeeklyEndingTuesday ObservationFrequency = "wetu"
	// FrequencyWeeklyEndingMonday ends each week on Monday.
	FrequencyWeeklyEndingMonday ObservationFrequency = "wem"
	// FrequencyWeeklyEndingSunday ends each week on Sunday.
	FrequencyWeeklyEndingSunday ObservationFrequency = "wesu"
	// FrequencyWeeklyEndingSaturday ends each week on Saturday.
	FrequencyWeeklyEndingSaturday ObservationFrequency = "wesa"
	// FrequencyBiweeklyEndingWednesday ends each two-week period on Wednesday.
	FrequencyBiweeklyEndingWednesday ObservationFrequency = "bwew"
	// FrequencyBiweeklyEndingMonday ends each two-week period on Monday.
	FrequencyBiweeklyEndingMonday ObservationFrequency = "bwem"
)

// AggregationMethod specifies how to combine values within a lower-frequency period.
type AggregationMethod string

const (
	// AggregationAverage uses the arithmetic mean.
	AggregationAverage AggregationMethod = "avg"
	// AggregationSum adds the values in the period.
	AggregationSum AggregationMethod = "sum"
	// AggregationEndOfPeriod uses the end-of-period value.
	AggregationEndOfPeriod AggregationMethod = "eop"
)

// Observation is one revision of a value in a FRED series.
type Observation struct {
	// Date identifies the period being measured.
	Date civil.Date

	// RealTimePeriod covers the days this revision was current in FRED's
	// response. Its start is inclusive and its end is exclusive.
	RealTimePeriod civil.DateRange

	// Value is nil when FRED reports a missing observation as ".".
	Value *float64
}

// VintageObservation compares values reported for the same observation date.
type VintageObservation struct {
	// Date identifies the period being measured.
	Date civil.Date

	// Values maps each returned vintage to its value. A nil value means "."
	// and an absent key means FRED supplied no column for that vintage.
	Values map[civil.Date]*float64
}

// InitialObservation is the first report for an observation date.
type InitialObservation struct {
	// Date identifies the period being measured.
	Date civil.Date

	// ReleaseDate is the day FRED first reported the value.
	ReleaseDate civil.Date

	// Value is nil when FRED reports a missing observation as ".".
	Value *float64
}

type observationPage struct {
	// Count is the total number of observations reported by FRED.
	Count int `json:"count"`

	// Observations contains the rows in FRED's real-time period format.
	Observations []struct {
		// Date is the observation date.
		Date civil.Date `json:"date"`

		// realTimeBounds identifies the vintage of this value.
		realTimeBounds

		// Value holds a number as text or the missing-value marker.
		Value string `json:"value"`
	} `json:"observations"`
}

func (p observationPage) rows() ([]Observation, int, error) {
	rows := make([]Observation, len(p.Observations))
	// Back the optional values with one allocation per page.
	values := make([]float64, len(rows))
	for i, raw := range p.Observations {
		period, err := raw.period()
		if err != nil {
			return nil, 0, fmt.Errorf("observation %d real-time period: %w", i, err)
		}

		value, err := observationValue(&values[i], raw.Value)
		if err != nil {
			return nil, 0, fmt.Errorf("observation %d value: %w", i, err)
		}
		rows[i] = Observation{Date: raw.Date, RealTimePeriod: period, Value: value}
	}

	return rows, p.Count, nil
}

type vintageObservationPage struct {
	// Count is the number of observation dates across pages.
	Count int `json:"count"`

	// Observations use dynamic keys ending in a vintage date, such as GDP_20240125.
	Observations []map[string]string `json:"observations"`
}

func (p vintageObservationPage) rows() ([]VintageObservation, int, error) {
	rows := make([]VintageObservation, len(p.Observations))
	// FRED repeats the column names on each row. Parse each vintage once per page.
	vintages := make(map[string]civil.Date)
	for i, raw := range p.Observations {
		date, err := civil.NewDateFromString(raw["date"])
		if err != nil {
			return nil, 0, fmt.Errorf("observation %d date: %w", i, err)
		}

		values := make(map[civil.Date]*float64, len(raw)-1)
		numbers := make([]float64, len(raw)-1)
		for column, text := range raw {
			if column == "date" {
				continue
			}
			vintage, ok := vintages[column]
			if !ok {
				// Series IDs and transformations can themselves contain underscores.
				suffix := column[strings.LastIndexByte(column, '_')+1:]
				day, err := time.Parse("20060102", suffix)
				if err != nil {
					return nil, 0, fmt.Errorf("vintage column %q: %w", column, err)
				}
				vintage = civil.NewDateFromTime(day)
				vintages[column] = vintage
			}
			values[vintage], err = observationValue(&numbers[0], text)
			if err != nil {
				return nil, 0, fmt.Errorf("observation %d column %q: %w", i, column, err)
			}
			numbers = numbers[1:]
		}
		rows[i] = VintageObservation{Date: date, Values: values}
	}

	return rows, p.Count, nil
}

type initialObservationPage struct {
	// Count is the number of first releases across pages.
	Count int `json:"count"`

	// Observations report the initial publication day without requiring an end date.
	Observations []struct {
		// Date identifies the measured period.
		Date civil.Date `json:"date"`

		// ReleaseDate is the first real-time date for this observation.
		ReleaseDate civil.Date `json:"realtime_start"`

		// Value is the first published number or missing-value marker.
		Value string `json:"value"`
	} `json:"observations"`
}

func (p initialObservationPage) rows() ([]InitialObservation, int, error) {
	rows := make([]InitialObservation, len(p.Observations))
	values := make([]float64, len(rows))
	for i, raw := range p.Observations {
		value, err := observationValue(&values[i], raw.Value)
		if err != nil {
			return nil, 0, fmt.Errorf("initial observation %d value: %w", i, err)
		}
		rows[i] = InitialObservation{Date: raw.Date, ReleaseDate: raw.ReleaseDate, Value: value}
	}

	return rows, p.Count, nil
}

// Callers supply storage so each reported number needs no separate allocation.
func observationValue(dst *float64, text string) (*float64, error) {
	if text == "." {
		return nil, nil //nolint:nilnil // FRED reports missing data as a valid observation.
	}

	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil, err
	}
	*dst = value

	return dst, nil
}
