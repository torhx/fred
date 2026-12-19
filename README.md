# fred

[![tag](https://img.shields.io/github/tag/torhx/fred.svg)](https://github.com/torhx/fred/tags)
[![Go Reference](https://pkg.go.dev/badge/github.com/torhx/fred.svg)](https://pkg.go.dev/github.com/torhx/fred)
[![CI](https://github.com/torhx/fred/workflows/FRED%20CI/badge.svg)](https://github.com/torhx/fred/actions)
[![codecov](https://codecov.io/gh/torhx/fred/graph/badge.svg)](https://codecov.io/gh/torhx/fred)
[![License](https://img.shields.io/github/license/torhx/fred)](./LICENSE)

A Go client for [Federal Reserve Economic Data (FRED)](https://fred.stlouisfed.org/docs/api/fred/). Look up series and releases, browse publication calendars and fetch current or historical observations. See [API coverage](#api-coverage) for supported endpoints and options.

## Features

- **Release catalog** entries give you the IDs to pass to `ReleaseDates` and `ReleaseSeries`.
- **Calendar dates** use [`civil.Date`](https://pkg.go.dev/github.com/talav/civil#Date) and can include scheduled releases with no observations yet.
- **Series observations** preserve revisions and distinguish missing values from zero.
- **Automatic pagination** combines v1 list pages into a single slice by default.
- **Bulk observations** let you iterate over every series in a [v2 release](#bulk-release-observations) or resume from a saved cursor.
- **Rate limiting and retries** share a request budget across both versions and retry only the failed request.

## Installation

Requires Go 1.27 or later.

```bash
go get github.com/torhx/fred
```

## Quick Start

Set `FRED_API_KEY` to your [FRED API key](https://fred.stlouisfed.org/docs/api/api_key.html). This program prints the 2026 release dates for the [Job Openings and Labor Turnover Survey (JOLTS)](https://fred.stlouisfed.org/release?rid=192).

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/talav/civil"
	"github.com/torhx/fred"
)

func main() {
	client, err := fred.NewClient(os.Getenv("FRED_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	period, err := civil.NewDateRangeFromString("[2026-01-01,2027-01-01)")
	if err != nil {
		log.Fatal(err)
	}

	const jolts = 192
	dates, err := client.ReleaseDates(context.Background(), jolts, fred.ReleaseDatesParams{
		RealTimePeriod: &period,
		IncludeNoData:  new(true),
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, release := range dates {
		fmt.Println(release.Date)
	}
}
```

## Usage

For methods with optional inputs, pass a params struct after the required arguments. For example, `fred.ReleasesParams{}` uses FRED’s defaults. Use `&period` for a date range you already have or `new(10)` for an optional limit. A nil pointer leaves that parameter unset.

### Release catalog

Call `Releases` to list the [FRED release catalog](https://fred.stlouisfed.org/docs/api/fred/releases.html). Pass a release's `ID` to `ReleaseDates` to get its calendar.

```go
releases, err := client.Releases(ctx, fred.ReleasesParams{})
if err != nil {
	log.Fatal(err)
}
for _, release := range releases {
	fmt.Println(release.ID, release.Name)
}
```

The default is today's catalog, ordered by release ID. Set `ReleasesParams.RealTimePeriod` to `&period` for a `civil.DateRange` to include historical entries. If a release changed during that period, the same ID can appear more than once. Each entry's `RealTimePeriod` includes the first day and excludes the end date.

`Link` and `Notes` are nil when FRED omits them.

### Publishers and releases

Call [`Sources`](https://fred.stlouisfed.org/docs/api/fred/sources.html) with `fred.SourcesParams{}` to list publishers. [`SourceReleases`](https://fred.stlouisfed.org/docs/api/fred/source_releases.html) takes a source ID and `fred.SourceReleasesParams{}` to list releases from that publisher. Both lists accept `RealTimePeriod`, `OrderBy`, `SortOrder`, `Offset` and `Limit`.

### Look up metadata by ID

| If you have | Call | Result |
| --- | --- | --- |
| A release ID | [`client.Release(ctx, 192, fred.ReleaseParams{})`](https://fred.stlouisfed.org/docs/api/fred/release.html) | `[]fred.Release` for that release |
| A series ID | [`client.Series(ctx, "DGS10", fred.SeriesParams{})`](https://fred.stlouisfed.org/docs/api/fred/series.html) | `[]fred.Series` with units, frequency and observation dates |
| A series ID | [`client.SeriesRelease(ctx, "DGS10", fred.SeriesReleaseParams{})`](https://fred.stlouisfed.org/docs/api/fred/series_release.html) | `[]fred.Release` for the series |
| A source ID | [`client.Source(ctx, 1, fred.SourceParams{})`](https://fred.stlouisfed.org/docs/api/fred/source.html) | `[]fred.Source` for that publisher |
| A release ID | [`client.ReleaseSources(ctx, 192, fred.ReleaseSourcesParams{})`](https://fred.stlouisfed.org/docs/api/fred/release_sources.html) | `[]fred.Source` for the release |

Each lookup defaults to today's metadata. Set `RealTimePeriod` to see which entries were current during a [real-time period](https://fred.stlouisfed.org/docs/api/fred/realtime_period.html). A name can change during the period, so the slice preserves every version FRED returns.

For example, find the release for a series during the first quarter of 2025.

```go
period, err := civil.NewDateRangeFromString("[2025-01-01,2025-04-01)")
if err != nil {
	log.Fatal(err)
}
releases, err := client.SeriesRelease(ctx, "DGS10", fred.SeriesReleaseParams{RealTimePeriod: &period})
if err != nil {
	log.Fatal(err)
}
for _, release := range releases {
	fmt.Println(release.ID, release.Name, release.RealTimePeriod)
}
```

### Release dates

Both methods return `[]fred.ReleaseDate` and exclude dates without data by default. FRED lists the earliest dates first for `ReleaseDates` and the latest dates first for `AllReleaseDates`.

```go
dates, err := client.ReleaseDates(ctx, 192, fred.ReleaseDatesParams{})
```

[`ReleaseDates`](https://fred.stlouisfed.org/docs/api/fred/release_dates.html) searches the full real-time period for one release by default. [`AllReleaseDates`](https://fred.stlouisfed.org/docs/api/fred/releases_dates.html) searches across releases starting January 1 of the current year and includes release names when supplied.

Both params structs accept `RealTimePeriod`, `IncludeNoData`, `SortOrder`, `Offset` and `Limit`. The calendar also supports `OrderBy`. To get the earliest ten dates across releases, use `client.AllReleaseDates(ctx, fred.AllReleaseDatesParams{SortOrder: new(fred.SortAscending), Limit: new(10)})`.

Each result pairs the `ReleaseID` with a `civil.Date`. The date identifies a calendar day. When FRED supplies a catalog update timestamp, `ReleaseLastUpdated` holds a `*time.Time` with its UTC offset. Neither field guarantees when individual observations became available.

### Series in a release

Call `ReleaseSeries` with a release ID to find [the series in that release](https://fred.stlouisfed.org/docs/api/fred/release_series.html). The default is today's catalog in ascending series ID order. Use a returned `Series.ID` with `Observations`.

```go
series, err := client.ReleaseSeries(ctx, 192, fred.ReleaseSeriesParams{
	Filter:    &fred.SeriesFilter{Variable: fred.FilterFrequency, Value: "Monthly"},
	OrderBy:   new(fred.SeriesOrderByPopularity),
	SortOrder: new(fred.SortDescending),
	Limit:     new(10),
})
if err != nil {
	log.Fatal(err)
}
for _, s := range series {
	fmt.Println(s.ID, s.Title, s.Units)
}
```

Set `TagNames` to require every listed tag. To remove series carrying any unwanted tag, also set `ExcludeTagNames`. Use `Filter` to match one frequency, units or seasonal adjustment label.

`RealTimePeriod` describes when the catalog entry was current. `ObservationPeriod` spans its available data. Both exclude the end date. `LastUpdated` preserves FRED's UTC offset.

### Series observations

Call `Observations` with a series ID to get a slice of `fred.Observation` values. By default, [FRED](https://fred.stlouisfed.org/docs/api/fred/series_observations.html) returns today's vintage across all observation dates.

```go
rows, err := client.Observations(ctx, "DGS10", fred.ObservationsParams{})
```

An observation date identifies what was measured. A vintage date selects the version known on that day. For example, to see January 2025 Treasury yields as reported on February 5, 2025, use the two filters together.

```go
january, err := civil.NewDateRangeFromString("[2025-01-01,2025-02-01)")
if err != nil {
	log.Fatal(err)
}
asOf, err := civil.NewDateFromString("2025-02-05")
if err != nil {
	log.Fatal(err)
}

rows, err := client.Observations(ctx, "DGS10", fred.ObservationsParams{
	ObservationPeriod: &january,
	VintageDates:      []civil.Date{asOf},
})
if err != nil {
	log.Fatal(err)
}
for _, row := range rows {
	if row.Value != nil {
		fmt.Println(row.Date, *row.Value)
	}
}
```

Use `ObservationPeriod` for the dates being measured. Set either `VintageDates` for specific snapshots or `RealTimePeriod` for revisions current during a continuous [real-time period](https://fred.stlouisfed.org/docs/api/fred/realtime_period.html). A nil vintage slice leaves the selection to FRED. An explicitly empty slice returns an error.

FRED can return several rows for the same `Date`. Each row's `RealTimePeriod` records the interval FRED returned for that revision. All `civil.DateRange` values include the start and exclude the end. A missing value (`"."`) gives a nil `Value`. A reported zero gives a pointer to `0`.

### Transform observations

Use [FRED's transformations](https://fred.stlouisfed.org/docs/api/fred/series_observations.html) to request the ten latest quarterly values as percentage changes from a year earlier.

```go
rows, err := client.Observations(ctx, "DGS10", fred.ObservationsParams{
	Frequency:         new(fred.FrequencyQuarterly),
	AggregationMethod: new(fred.AggregationEndOfPeriod),
	Units:             new(fred.UnitsPercentChangeYearAgo),
	SortOrder:         new(fred.SortDescending),
	Limit:             new(10),
})
```

Omit `Frequency` to keep the native interval. When aggregating, FRED averages values by default. Choose `AggregationSum` or `AggregationEndOfPeriod` for a total or a closing value.

### Compare revisions

All four [observation output types](https://fred.stlouisfed.org/docs/api/fred/series_observations.html) accept `fred.ObservationsParams`. Choose the method by the data you need.

| Method | FRED output | Go result |
| --- | --- | --- |
| `Observations` | 1 · Values with their real-time periods | `[]fred.Observation` |
| `VintageObservations` | 2 · All values by vintage date | `[]fred.VintageObservation` |
| `RevisedObservations` | 3 · Only new or revised values by vintage date | `[]fred.VintageObservation` |
| `InitialObservations` | 4 · First reported values and release dates | `[]fred.InitialObservation` |

For example, compare two snapshots with `client.VintageObservations(ctx, "DGS10", fred.ObservationsParams{VintageDates: []civil.Date{first, second}})`, where `first` and `second` are `civil.Date` values. For each row, use `value, present := row.Values[second]`. An absent key means FRED omitted the vintage for this row. A present key with a nil value means FRED reported `"."`. A pointer to zero is a reported zero.

### Categories

Start at the root with [`client.Category(ctx, 0)`](https://fred.stlouisfed.org/docs/api/fred/category.html). This endpoint has no optional inputs. Use `CategoryChildren`, `RelatedCategories` and `SeriesCategories` to navigate the tree. Each list accepts `RealTimePeriod` in its own params struct.

### Find series

- [`SearchSeries`](https://fred.stlouisfed.org/docs/api/fred/series_search.html) ranks full-text results by relevance. Use `fred.SearchSeriesParams{SearchType: new(fred.SearchSeriesID)}` to match IDs such as `"DGS*"`.
- [`CategorySeries`](https://fred.stlouisfed.org/docs/api/fred/category_series.html) takes a category ID and `fred.CategorySeriesParams{}`. It supports the same filters as `ReleaseSeries`.
- [`SeriesByTags`](https://fred.stlouisfed.org/docs/api/fred/tags_series.html) takes required tag names and `fred.SeriesByTagsParams{}`. Use `ExcludeTagNames` to exclude series with any unwanted tag.

### Updates and revisions

[`SeriesUpdates`](https://fred.stlouisfed.org/docs/api/fred/series_updates.html) lists series updated in the last two weeks, newest first. Use `fred.SeriesUpdatesParams{Filter: new(fred.UpdatesMacro), Limit: new(20)}` for the first 20 macroeconomic series. Set `Window` to an `&fred.UpdateWindow{Start: start, End: end}` for a pair of wall-clock times at minute precision.

[`VintageDates`](https://fred.stlouisfed.org/docs/api/fred/series_vintagedates.html) takes a series ID and `fred.VintageDatesParams{}`. Use the returned `[]civil.Date` as `ObservationsParams.VintageDates` to select revisions.

### Tags

[`Tags`](https://fred.stlouisfed.org/docs/api/fred/tags.html) lists the catalog. For example, `fred.TagsParams{TagGroupID: new("geo"), OrderBy: new(fred.TagOrderByName)}` lists geographic tags by name. Use `RelatedTags(ctx, names, fred.RelatedTagsParams{})` to find tags on series that match all the supplied names. `SeriesTags(ctx, "GDP", fred.SeriesTagsParams{})` lists the tags on a single series.

### Tags by category, release or search

`CategoryTags`, `ReleaseTags` and `SeriesSearchTags` each take a required selector and their own params. For example, `SeriesSearchTags(ctx, "wages", fred.SeriesSearchTagsParams{SearchText: new("labor")})` searches series for “wages” and filters their tags by “labor”.

`CategoryRelatedTags`, `ReleaseRelatedTags` and `SeriesSearchRelatedTags` also take a required list of tag names before the params.

### Release tables

[`ReleaseTables`](https://fred.stlouisfed.org/docs/api/fred/release_tables.html) returns a release's table of contents. Select a subtree with `ElementID` in `fred.ReleaseTablesParams`. Set `IncludeObservationValues` to `new(true)` to include values and `ObservationDate` to select a day. Table dates and values retain their display formatting.

### Bulk release observations

Use [FRED v2](https://fred.stlouisfed.org/docs/api/fred/v2/release_observations.html) to read observations for every series in a release. `ReleaseObservations` fetches pages as you iterate and joins series that span multiple pages.

```go
for series, err := range client.ReleaseObservations(ctx, 52, fred.ReleaseObservationsParams{Limit: new(10000)}) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(series.ID, series.LastUpdated, len(series.Observations))
}
```

In v2, `Limit` sets the number of observations per request across all series. It ranges from 1 to 500,000 and defaults to 500,000. A smaller limit reduces memory use per page. Breaking the loop stops further requests.

A download can overlap a data update. If fragments of one series have different `LastUpdated` timestamps, the iterator returns an error before emitting that series. Series already delivered remain with the caller. Restart the download to get the updated data.

For release metadata or resumable downloads, call `ReleaseObservationsPage` to fetch one page. Start with a nil `NextCursor`. Pass the page’s `NextCursor` unchanged in the next request and stop when it is nil. The first or last series on a page can be incomplete. Starting the iterator at a saved cursor also omits observations before that cursor.

### V1 pagination

The client preserves FRED's row order. In list params, set `Offset`, `Limit`, or both to request one page. For example, `fred.ObservationsParams{Limit: new(10), SortOrder: new(fred.SortDescending)}` selects the latest ten observations. Omit both paging fields to fetch every page. Offsets must be nonnegative and limits must be positive.

ID lookups return a single response. For paginated endpoints, the client uses the first page's count and advances the offset by the number of rows received unless you request a single page. It keeps the rows even if FRED reports a different offset or changes the count.

An empty page ends pagination and returns the rows collected so far, even if the initial count was higher. If a request or decoding fails, the client returns an error and no partial results.

### Requests and retries

Reuse one client per API key. The default rate is [120 requests per minute](https://fred.stlouisfed.org/docs/api/fred/errors.html), with at least 500 ms between sends. Page requests, retries and redirects all go through the same [rate limiter](https://github.com/talav/httpretry#rate-limiting). Separate clients have independent budgets.

```go
client, err := fred.NewClient(apiKey,
	fred.WithRequestsPerMinute(60),
	fred.WithMaxRetries(2),
)
```

This client starts requests at least one second apart and allows up to two retries per request. `WithRequestsPerMinute` accepts 1 through 120. Use `WithRequestsPerMinute(0)` for external pacing. The client still observes server cooldowns.

The client follows Go's default redirect policy and retries HTTP 429, 500, 502, 503 and 504. By default, each request gets up to three retries after its first attempt. `WithMaxRetries(0)` disables retries. If the second page returns 429 and then succeeds, the client keeps the first page and repeats only the second page's offset.

- A valid `Retry-After` in seconds or HTTP date format sets the minimum retry delay. Otherwise, exponential backoff with jitter starts at one to two seconds.
- A retry delay longer than one minute or extending to the caller's deadline ends retries and returns the current HTTP error.
- HTTP 429 also pauses other calls on this client, even after the last attempt. The shared cooldown uses `Retry-After` or one second if the header is missing or invalid. Pacing and the cooldown overlap. A 5xx response delays only the affected request.

The caller's context controls the deadline for the entire download, including all pages, retries and waits. The client sets no additional timeout.

### Errors and credentials

For a final HTTP failure, use `var failure *fred.HTTPError` and `errors.As(err, &failure)` to inspect `failure.StatusCode` and `failure.Message`. The status comes from HTTP. The message comes from [v1 error details](https://fred.stlouisfed.org/docs/api/fred/errors.html) or [v2 error details](https://fred.stlouisfed.org/docs/api/fred/v2/errors.html) and is empty when unavailable. The wording can change, so branch on the status when possible.

The client wraps transport and response body read errors. Use `errors.Is` to check for cancellation, deadline expiry or an underlying failure.

FRED v1 takes the API key in the query string. [FRED v2](https://fred.stlouisfed.org/docs/api/fred/v2/api_key.html) uses the `Authorization` header. HTTP errors include only the status and FRED's description, with the configured key redacted. If you supply a custom `http.RoundTripper` with `fred.WithTransport(transport)`, it receives each attempt after pacing. Keep request URLs and authorization headers out of its errors and logs, and avoid adding a second retry loop.

## API coverage

The client supports JSON for all 31 core [FRED v1 endpoints](https://fred.stlouisfed.org/docs/api/fred/) and the [v2 release observations endpoint](https://fred.stlouisfed.org/docs/api/fred/v2/release_observations.html). The table counts endpoints separately from request parameters and file formats.

| API area | Supported | Client methods |
| --- | ---: | --- |
| v1 categories | 6 of 6 | `Category`, `CategoryChildren`, `RelatedCategories`, `CategorySeries`, `CategoryTags`, `CategoryRelatedTags` |
| v1 releases | 9 of 9 | `Releases`, `AllReleaseDates`, `Release`, `ReleaseDates`, `ReleaseSeries`, `ReleaseSources`, `ReleaseTags`, `ReleaseRelatedTags`, `ReleaseTables` |
| v1 series | 10 of 10 | `Series`, `SeriesCategories`, `Observations`, `SeriesRelease`, `SearchSeries`, `SeriesSearchTags`, `SeriesSearchRelatedTags`, `SeriesTags`, `SeriesUpdates`, `VintageDates` |
| v1 sources | 3 of 3 | `Sources`, `Source`, `SourceReleases` |
| v1 tags | 3 of 3 | `Tags`, `RelatedTags`, `SeriesByTags` |
| [Maps](https://fred.stlouisfed.org/docs/api/fred/) | 0 of 4 | — |
| [v2 bulk observations](https://fred.stlouisfed.org/docs/api/fred/v2/) | 1 of 1 | `ReleaseObservations`, `ReleaseObservationsPage` |

The v1 series observations endpoint has [four output methods](#compare-revisions) and counts once in this table. Both v2 methods use one endpoint. The client requests JSON. XML, spreadsheet and CSV downloads are outside this coverage.

## Testing

Tests run offline without an API key.

```bash
go test ./...
```

## License

MIT License. See [LICENSE](./LICENSE).
