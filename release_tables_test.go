package fred_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/talav/civil"

	"github.com/torhx/fred"
)

func TestClientReleaseTables(t *testing.T) {
	t.Parallel()

	const body = `{"name":"Product","element_id":20,"release_id":"42","elements":{
		"21":{"element_id":21,"release_id":42,"parent_id":20,"type":"header","name":"Goods","level":"0","children":[
			{"element_id":22,"release_id":42,"parent_id":21,"series_id":"SALES","type":"series","name":"Sales",
			 "line":"4a","level":"1","observation_date":"Feb 2024","observation_value":"21.400","children":[]}
		]}
	}}`
	client := requestClient(t, "/fred/release/tables", url.Values{
		"release_id": {"42"}, "element_id": {"20"},
		"include_observation_values": {"true"}, "observation_date": {"2024-02-01"},
	}, http.StatusOK, body)

	table, err := client.ReleaseTables(t.Context(), 42, fred.ReleaseTablesParams{
		ElementID: new(int64(20)), IncludeObservationValues: new(true), ObservationDate: new(date(t, "2024-02-01")),
	})
	require.NoError(t, err)
	assert.Equal(t, int64(42), table.ReleaseID)
	assert.Equal(t, new(int64(20)), table.ElementID)
	assert.Equal(t, new("Product"), table.Name)
	parent := table.Elements[21]
	assert.Nil(t, parent.SeriesID)
	assert.Nil(t, parent.ObservationValue)
	require.Len(t, parent.Children, 1)
	row := parent.Children[0]
	assert.Equal(t, parent.ElementID, row.ParentID)
	assert.Equal(t, 1, row.Level)
	assert.Equal(t, new("4a"), row.Line)
	assert.Equal(t, new("SALES"), row.SeriesID)
	assert.Equal(t, new("Feb 2024"), row.ObservationDate)
	assert.Equal(t, new("21.400"), row.ObservationValue)
}

func TestClientReleaseTableRoot(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name describes the root lookup.
		name string

		// status is the HTTP status returned by FRED.
		status int

		// body is the root element index.
		body string

		// wantError identifies an expected failure.
		wantError string
	}{
		{"empty table", http.StatusOK, `{"release_id":"42","elements":{}}`, ""},
		{"broken element", http.StatusOK, `{"release_id":"42","elements":{"1":{"level":"bad"}}}`, "decode release 42 tables"},
		{"unknown release", http.StatusBadRequest, "", "release 42 tables"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := requestClient(t, "/fred/release/tables", url.Values{
				"release_id": {"42"}, "include_observation_values": {"true"},
			}, tc.status, tc.body)

			table, err := client.ReleaseTables(t.Context(), 42, fred.ReleaseTablesParams{IncludeObservationValues: new(true)})
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				assert.Zero(t, table)

				return
			}
			require.NoError(t, err)
			assert.Nil(t, table.ElementID)
			assert.Empty(t, table.Elements)
		})
	}
}

func TestClientInvalidReleaseTableRequest(t *testing.T) {
	t.Parallel()

	client := noRequestClient(t)
	_, err := client.ReleaseTables(t.Context(), 0, fred.ReleaseTablesParams{})
	require.ErrorContains(t, err, "release ID")
	_, err = client.ReleaseTables(t.Context(), 42, fred.ReleaseTablesParams{ObservationDate: &civil.Date{}})
	require.ErrorContains(t, err, "invalid observation date")
}

func TestClientReleaseTableDefaults(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		// name describes the requested parameters.
		name string

		// params selects the optional table fields.
		params fred.ReleaseTablesParams

		// want holds the expected query parameters.
		want url.Values
	}{
		{"defaults", fred.ReleaseTablesParams{}, url.Values{}},
		{"date only", fred.ReleaseTablesParams{ObservationDate: new(date(t, "2024-02-01"))}, url.Values{"observation_date": {"2024-02-01"}}},
		{"values disabled", fred.ReleaseTablesParams{IncludeObservationValues: new(false)}, url.Values{"include_observation_values": {"false"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.want.Set("release_id", "42")
			client := requestClient(t, "/fred/release/tables", tc.want, http.StatusOK, `{"release_id":"42","elements":{}}`)
			_, err := client.ReleaseTables(t.Context(), 42, tc.params)
			require.NoError(t, err)
		})
	}
}
