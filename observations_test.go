package fred_test

import (
	"maps"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/talav/civil"

	"github.com/torhx/fred"
)

func TestClientObservations(t *testing.T) {
	t.Parallel()

	// A reported zero and a missing observation have distinct values.
	client := requestClient(t, "/fred/series/observations", url.Values{
		"series_id":         {"TEST"},
		"observation_start": {"2024-01-01"},
		"observation_end":   {"2024-02-29"},
		"vintage_dates":     {"2024-02-15,2024-03-15"},
		"offset":            {"0"},
	}, http.StatusOK, `{"count":3,"observations":[
		{"date":"2024-01-01","realtime_start":"2024-02-15","realtime_end":"2024-03-15","value":"."},
		{"date":"2024-02-01","realtime_start":"2024-02-15","realtime_end":"2024-03-14","value":"0.0"},
		{"date":"2024-02-01","realtime_start":"2024-03-15","realtime_end":"2024-03-15","value":"-2.75"}
	]}`)

	january, february := date(t, "2024-01-01"), date(t, "2024-02-01")
	first, second := date(t, "2024-02-15"), date(t, "2024-03-15")
	rows, err := client.Observations(t.Context(), " TEST ", fred.ObservationsParams{
		ObservationPeriod: new(dateRange(t, january, date(t, "2024-03-01"))),
		VintageDates:      []civil.Date{first, second},
	})
	require.NoError(t, err)
	end := second.AddDays(1)
	assert.Equal(t, []fred.Observation{
		{Date: january, RealTimePeriod: dateRange(t, first, end), Value: nil},
		{Date: february, RealTimePeriod: dateRange(t, first, second), Value: new(0.0)},
		{Date: february, RealTimePeriod: dateRange(t, second, end), Value: new(-2.75)},
	}, rows)
}

func TestClientObservationsPeriods(t *testing.T) {
	t.Parallel()

	day := date(t, "2025-12-31")
	period := dateRange(t, day, day.AddDays(1))
	for _, tc := range []struct {
		// name describes which dates the caller limits.
		name string

		// params apply to a single observations request.
		params fred.ObservationsParams

		// filters are the expected FRED parameters beyond the defaults.
		filters url.Values
	}{
		{name: "defaults"},
		{
			name: "observation and vintage periods",
			params: fred.ObservationsParams{
				ObservationPeriod: new(dateRange(t, date(t, "2025-01-01"), date(t, "2025-02-01"))),
				RealTimePeriod:    &period,
			},
			filters: url.Values{
				"observation_start": {"2025-01-01"},
				"observation_end":   {"2025-01-31"},
				"realtime_start":    {"2025-12-31"},
				"realtime_end":      {"2025-12-31"},
			},
		},
		{
			name:    "single vintage",
			params:  fred.ObservationsParams{VintageDates: []civil.Date{day}},
			filters: url.Values{"vintage_dates": {"2025-12-31"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			want := url.Values{"series_id": {"DGS10"}, "offset": {"0"}}
			maps.Copy(want, tc.filters)
			client := requestClient(t, "/fred/series/observations", want, http.StatusOK, `{"count":0,"observations":[]}`)

			rows, err := client.Observations(t.Context(), "DGS10", tc.params)
			require.NoError(t, err)
			assert.Empty(t, rows)
		})
	}
}

func TestClientObservationResponses(t *testing.T) {
	t.Parallel()

	const openEnded = `{"count":1,"observations":[
		{"date":"2025-02-01","realtime_start":"2025-03-01","realtime_end":"9999-12-31","value":"4.25"}
	]}`
	for _, tc := range []struct {
		// name describes the response.
		name string

		// status is the HTTP response status.
		status int

		// body is the response returned by FRED.
		body string

		// wantError is empty for a valid response.
		wantError string
	}{
		{"open ended", http.StatusOK, openEnded, ""},
		{"HTTP error", http.StatusBadRequest, "", "HTTP 400"},
		{"invalid JSON", http.StatusOK, `{"observations":[`, "decode page"},
		{"invalid value", http.StatusOK, `{"observations":[{"date":"2025-03-01","realtime_start":"2025-04-01","realtime_end":"2025-04-02","value":"bad"}]}`, "value"},
		{"invalid period", http.StatusOK, `{"observations":[{"date":"2025-03-01","realtime_start":"2025-04-02","realtime_end":"2025-04-01","value":"1"}]}`, "real-time period"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := requestClient(t, "/fred/series/observations", url.Values{
				"series_id": {"TEST"}, "offset": {"0"},
			}, tc.status, tc.body)

			rows, err := client.Observations(t.Context(), "TEST", fred.ObservationsParams{})
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				assert.Nil(t, rows)

				return
			}

			require.NoError(t, err)
			require.Len(t, rows, 1)
			assert.Equal(t, date(t, "9999-12-31").AddDays(1), rows[0].RealTimePeriod.End())
			assert.Equal(t, new(4.25), rows[0].Value)
		})
	}
}

func TestClientObservationsInvalidRequest(t *testing.T) {
	t.Parallel()

	day := date(t, "2025-01-01")
	period := dateRange(t, day, day.AddDays(1))
	for _, tc := range []struct {
		// name describes the invalid input.
		name string

		// seriesID selects the requested series.
		seriesID string

		// params supply the observation and vintage filters.
		params fred.ObservationsParams
	}{
		{"blank series", " ", fred.ObservationsParams{}},
		{"explicit empty vintages", "TEST", fred.ObservationsParams{VintageDates: []civil.Date{}}},
		{"zero observation period", "TEST", fred.ObservationsParams{ObservationPeriod: &civil.DateRange{}}},
		{"zero vintage period", "TEST", fred.ObservationsParams{RealTimePeriod: &civil.DateRange{}}},
		{"zero vintage date", "TEST", fred.ObservationsParams{VintageDates: []civil.Date{day, {}}}},
		{"conflicting vintages", "TEST", fred.ObservationsParams{RealTimePeriod: &period, VintageDates: []civil.Date{day}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := noRequestClient(t)

			rows, err := client.Observations(t.Context(), tc.seriesID, tc.params)
			require.Error(t, err)
			assert.Nil(t, rows)
		})
	}
}

func TestClientObservationPage(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/series/observations", url.Values{
		"series_id":  {"JOBS"},
		"sort_order": {"desc"}, "limit": {"1"},
	}, http.StatusOK, `{"count":42,"observations":[{"date":"2025-01-01","value":"1",
		"realtime_start":"2025-02-01","realtime_end":"2025-02-01"}]}`)

	rows, err := client.Observations(t.Context(), "JOBS", fred.ObservationsParams{
		SortOrder: new(fred.SortDescending),
		Limit:     new(1),
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, date(t, "2025-01-01"), rows[0].Date)
}

func TestClientObservationTransformations(t *testing.T) {
	t.Parallel()

	client := requestClient(t, "/fred/series/observations", url.Values{
		"series_id": {"JOBS"}, "units": {"pc1"}, "frequency": {"q"}, "aggregation_method": {"eop"},
		"offset": {"1"}, "limit": {"1"}, "sort_order": {"desc"}, "vintage_dates": {"2025-02-01"},
	}, http.StatusOK, `{"count":2,"observations":[{"date":"2024-07-01",
		"realtime_start":"2025-02-01","realtime_end":"2025-02-01","value":"-2.75"}]}`)

	rows, err := client.Observations(t.Context(), "JOBS", fred.ObservationsParams{
		Offset: new(1), Limit: new(1),
		Units:             new(fred.UnitsPercentChangeYearAgo),
		Frequency:         new(fred.FrequencyQuarterly),
		AggregationMethod: new(fred.AggregationEndOfPeriod),
		VintageDates:      []civil.Date{date(t, "2025-02-01")},
		SortOrder:         new(fred.SortDescending),
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, new(-2.75), rows[0].Value)
}

func TestClientVintageObservations(t *testing.T) {
	t.Parallel()

	const body = `{"count":2,"observations":[
		{"date":"2024-01-01","LABOR_US_PC1_20240229":"0","LABOR_US_PC1_20240331":"-1.25"},
		{"date":"2024-02-01","LABOR_US_PC1_20240331":"."}
	]}`
	client := requestClient(t, "/fred/series/observations", url.Values{
		"series_id": {"LABOR_US"}, "output_type": {"2"},
		"vintage_dates": {"2024-02-29,2024-03-31"}, "units": {"pc1"}, "offset": {"0"},
	}, http.StatusOK, body)

	first, second := date(t, "2024-02-29"), date(t, "2024-03-31")
	rows, err := client.VintageObservations(t.Context(), "LABOR_US", fred.ObservationsParams{
		VintageDates: []civil.Date{first, second}, Units: new(fred.UnitsPercentChangeYearAgo),
	})
	require.NoError(t, err)
	assert.Equal(t, []fred.VintageObservation{
		{Date: date(t, "2024-01-01"), Values: map[civil.Date]*float64{first: new(0.0), second: new(-1.25)}},
		{Date: date(t, "2024-02-01"), Values: map[civil.Date]*float64{second: nil}},
	}, rows)
}

func TestClientRevisedObservations(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name describes the response from FRED.
		name string

		// body is the revisions response.
		body string

		// wantError is empty for valid revisions.
		wantError string
	}{
		{"revision", `{"count":2,"observations":[{"date":"2024-01-01","JOBS_20240208":"1.5"},{"date":"2024-02-01","JOBS_20240319":"4.5"}]}`, ""},
		{"invalid date", `{"observations":[{"date":"invalid"}]}`, "observation 0 date"},
		{"invalid vintage", `{"observations":[{"date":"2024-02-01","JOBS_20240230":"4"}]}`, "vintage column"},
		{"invalid value", `{"observations":[{"date":"2024-02-01","JOBS_20240319":"bad"}]}`, "observation 0 column"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := requestClient(t, "/fred/series/observations", url.Values{
				"series_id": {"JOBS"}, "offset": {"0"}, "output_type": {"3"},
				"realtime_start": {"2024-02-01"}, "realtime_end": {"2024-03-31"},
			}, http.StatusOK, tc.body)

			period := dateRange(t, date(t, "2024-02-01"), date(t, "2024-04-01"))
			rows, err := client.RevisedObservations(t.Context(), "JOBS", fred.ObservationsParams{RealTimePeriod: &period})
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				assert.Nil(t, rows)

				return
			}
			require.NoError(t, err)
			require.Len(t, rows, 2)
			assert.Equal(t, new(1.5), rows[0].Values[date(t, "2024-02-08")])
			assert.Equal(t, new(4.5), rows[1].Values[date(t, "2024-03-19")])
		})
	}
}

func TestClientInitialObservations(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// value is the first value as reported by FRED.
		value string

		// want is nil for missing values.
		want *float64

		// wantError identifies malformed input.
		wantError string
	}{
		{"0", new(0.0), ""},
		{".", nil, ""},
		{"bad", nil, "initial observation 0 value"},
	} {
		t.Run("value "+tc.value, func(t *testing.T) {
			t.Parallel()

			client := requestClient(t, "/fred/series/observations", url.Values{
				"series_id": {"JOBS"}, "offset": {"0"}, "limit": {"1"}, "output_type": {"4"}, "sort_order": {"desc"},
			}, http.StatusOK, `{"count":12,"observations":[{"date":"2025-01-01",
					"realtime_start":"2025-02-07","value":"`+tc.value+`"}]}`)

			rows, err := client.InitialObservations(t.Context(), "JOBS", fred.ObservationsParams{
				SortOrder: new(fred.SortDescending), Offset: new(0), Limit: new(1),
			})
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				assert.Nil(t, rows)

				return
			}
			require.NoError(t, err)
			assert.Equal(t, []fred.InitialObservation{
				{Date: date(t, "2025-01-01"), ReleaseDate: date(t, "2025-02-07"), Value: tc.want},
			}, rows)
		})
	}
}
