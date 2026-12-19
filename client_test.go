package fred_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/torhx/fred"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func testKey() string { return strings.Repeat("a1", 16) }

func newClient(t *testing.T, transport transportFunc, options ...fred.ClientOption) *fred.Client {
	t.Helper()

	options = append([]fred.ClientOption{fred.WithTransport(transport)}, options...)
	client, err := fred.NewClient(" "+testKey()+"\n", options...)
	require.NoError(t, err)

	return client
}

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}
}

func assertRequest(t *testing.T, req *http.Request, path string, params url.Values) {
	t.Helper()
	want := url.Values{"api_key": {testKey()}, "file_type": {"json"}}
	maps.Copy(want, params)
	assert.Equal(t, http.MethodGet, req.Method)
	assert.Equal(t, "https", req.URL.Scheme)
	assert.Equal(t, "api.stlouisfed.org", req.Host)
	assert.Equal(t, path, req.URL.Path)
	assert.Equal(t, want, req.URL.Query())
}

func requestClient(t *testing.T, path string, params url.Values, status int, body string) *fred.Client {
	t.Helper()
	called := false
	t.Cleanup(func() { assert.True(t, called, "expected a request to %s", path) })

	return newClient(t, func(req *http.Request) (*http.Response, error) {
		t.Helper()
		require.False(t, called, "unexpected extra request to %s", path)
		called = true
		assertRequest(t, req, path, params)

		return response(status, body), nil
	}, fred.WithRequestsPerMinute(0), fred.WithMaxRetries(0))
}

func noRequestClient(t *testing.T) *fred.Client {
	t.Helper()

	return newClient(t, func(*http.Request) (*http.Response, error) {
		t.Helper()
		assert.Fail(t, "invalid input reached the transport")

		return nil, errors.New("unexpected request")
	})
}

func TestNewClientInvalidAPIKey(t *testing.T) {
	t.Parallel()

	for name, key := range map[string]string{
		"blank":       " ",
		"short":       "abc",
		"uppercase":   strings.ToUpper(testKey()),
		"punctuation": testKey()[:31] + "&",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client, err := fred.NewClient(key)
			require.Error(t, err)
			assert.Nil(t, client)
			assert.EqualError(t, err, "FRED API key must contain 32 lowercase letters or digits")
		})
	}
}

func TestNewClientDefaultTransport(t *testing.T) {
	t.Parallel()

	for name, options := range map[string][]fred.ClientOption{
		"default":           nil,
		"omitted transport": {nil},
		"nil transport":     {fred.WithTransport(nil)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, err := fred.NewClient(testKey(), options...)
			require.NoError(t, err)
			assert.NotNil(t, client)
		})
	}
}

func TestNewClientInvalidOptions(t *testing.T) {
	t.Parallel()

	for name, option := range map[string]fred.ClientOption{
		"negative rate":    fred.WithRequestsPerMinute(-1),
		"above quota":      fred.WithRequestsPerMinute(121),
		"negative retries": fred.WithMaxRetries(-1),
		"attempt overflow": fred.WithMaxRetries(math.MaxInt),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client, err := fred.NewClient(testKey(), option)
			require.Error(t, err)
			assert.Nil(t, client)
		})
	}
}

func TestClientNonOKStatus(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name describes the response format.
		name string

		// status is the final status received by the transport.
		status int

		// body is the complete error response from FRED or a proxy.
		body string

		// message is the detail safe for callers to inspect.
		message string
	}{
		{"FRED detail", http.StatusBadRequest, `{"error_code":400,"error_message":"Unknown series"}`, "Unknown series"},
		{"HTTP status wins", http.StatusNotFound, `{"error_code":400,"error_message":"Missing"}`, "Missing"},
		{"echoed key", http.StatusBadRequest, `{"error_message":"Invalid key ` + testKey() + `"}`, "Invalid key [redacted]"},
		{"malformed", http.StatusBadRequest, `{"error_message":"incomplete"`, ""},
		{"non-JSON", http.StatusInternalServerError, "<html>" + testKey() + "</html>", ""},
		{"empty", http.StatusTooManyRequests, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			client := newClient(t, func(*http.Request) (*http.Response, error) {
				calls++

				return response(tc.status, tc.body), nil
			}, fred.WithMaxRetries(0))

			dates, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
			require.Error(t, err)
			var failure *fred.HTTPError
			require.ErrorAs(t, err, &failure)
			assert.Equal(t, tc.status, failure.StatusCode)
			assert.Equal(t, tc.message, failure.Message)
			assert.ErrorContains(t, err, fmt.Sprintf("FRED returned HTTP %d %s", tc.status, http.StatusText(tc.status)))
			if tc.message != "" {
				assert.ErrorContains(t, err, tc.message)
			}
			assert.NotContains(t, err.Error(), testKey())
			assert.Nil(t, dates)
			assert.Equal(t, 1, calls)
		})
	}
}

func TestClientFollowsRedirect(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var paths []string
		client := newClient(t, func(req *http.Request) (*http.Response, error) {
			paths = append(paths, req.URL.Path)
			if len(paths) == 1 {
				resp := response(http.StatusTemporaryRedirect, "")
				resp.Header = http.Header{"Location": {"/calendar"}}

				return resp, nil
			}

			return response(http.StatusOK, `{"count":0,"offset":0,"release_dates":[]}`), nil
		}, fred.WithMaxRetries(0))

		start := time.Now()
		_, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
		require.NoError(t, err)
		assert.Equal(t, []string{"/fred/release/dates", "/calendar"}, paths)
		assert.Equal(t, time.Minute/120, time.Since(start))
	})
}

func TestClientRetryLimit(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name identifies the rate and retry settings.
		name string

		// options override the client defaults.
		options []fred.ClientOption

		// attempts includes the initial request.
		attempts int

		// elapsed is the expected time on the simulated clock.
		elapsed time.Duration
	}{
		{"defaults", nil, 4, 1500 * time.Millisecond},
		{"slower rate", []fred.ClientOption{fred.WithRequestsPerMinute(30), fred.WithMaxRetries(1)}, 2, 2 * time.Second},
		{"round up", []fred.ClientOption{fred.WithRequestsPerMinute(7), fred.WithMaxRetries(1)}, 2, time.Minute/7 + time.Nanosecond},
		{"external pacing", []fred.ClientOption{fred.WithRequestsPerMinute(0)}, 4, 0},
		{"no retries", []fred.ClientOption{fred.WithMaxRetries(0)}, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				calls := 0
				client := newClient(t, func(req *http.Request) (*http.Response, error) {
					calls++
					resp := response(http.StatusTooManyRequests, req.URL.String())
					resp.Header = http.Header{"Retry-After": {"0"}}

					return resp, nil
				}, tc.options...)

				start := time.Now()
				dates, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
				require.ErrorContains(t, err, "HTTP 429 Too Many Requests")
				assert.NotContains(t, err.Error(), testKey())
				assert.Nil(t, dates)
				assert.Equal(t, tc.attempts, calls)
				assert.Equal(t, tc.elapsed, time.Since(start))
			})
		})
	}
}

func TestClientRetryAfter(t *testing.T) {
	t.Parallel()

	first, second := fixture(t, 0), fixture(t, 1)
	for _, format := range []string{"seconds", "date"} {
		t.Run(format, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				var offsets []string
				client := newClient(t, func(req *http.Request) (*http.Response, error) {
					offsets = append(offsets, req.URL.Query().Get("offset"))
					switch len(offsets) {
					case 1:
						return response(http.StatusOK, first), nil
					case 2:
						header := "5"
						if format == "date" {
							header = time.Now().UTC().Add(5 * time.Second).Format(http.TimeFormat)
						}

						resp := response(http.StatusTooManyRequests, "")
						resp.Header = http.Header{"Retry-After": {header}}

						return resp, nil
					default:
						return response(http.StatusOK, second), nil
					}
				}, fred.WithRequestsPerMinute(0))

				start := time.Now()
				dates, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
				require.NoError(t, err)
				assert.Equal(t, []string{"0", "1", "1"}, offsets)
				assert.Equal(t, 5*time.Second, time.Since(start))
				assert.Equal(t, []fred.ReleaseDate{
					{ReleaseID: 192, Date: date(t, "2026-01-06")},
					{ReleaseID: 192, Date: date(t, "2026-02-03")},
					{ReleaseID: 192, Date: date(t, "2026-03-31")},
				}, dates)
			})
		})
	}
}

func TestClientServerRetries(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name describes the retry outcome.
		name string

		// statuses lists the response to each expected attempt.
		statuses []int

		// retries is the maximum number of additional attempts.
		retries int
	}{
		{"internal error", []int{500, 200}, 1},
		{"bad gateway", []int{502, 200}, 1},
		{"unavailable", []int{503, 200}, 1},
		{"gateway timeout", []int{504, 200}, 1},
		{"shared budget", []int{429, 503, 502}, 2},
		{"disabled", []int{503}, 0},
		{"permanent server error", []int{501}, 3},
		{"invalid request", []int{400}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				calls := 0
				client := newClient(t, func(req *http.Request) (*http.Response, error) {
					require.Less(t, calls, len(tc.statuses))
					assert.Equal(t, "7", req.URL.Query().Get("offset"))
					status := tc.statuses[calls]
					calls++
					if status == http.StatusOK {
						return response(status, `{"releases":[]}`), nil
					}
					resp := response(status, fmt.Sprintf(`{"error_message":"attempt %d"}`, calls))
					resp.Header = http.Header{"Retry-After": {"2"}}

					return resp, nil
				}, fred.WithMaxRetries(tc.retries))

				start := time.Now()
				_, err := client.Releases(t.Context(), fred.ReleasesParams{Offset: new(7)})
				require.Equal(t, len(tc.statuses), calls)
				assert.Equal(t, time.Duration(calls-1)*2*time.Second, time.Since(start))
				final := tc.statuses[calls-1]
				if final == http.StatusOK {
					require.NoError(t, err)

					return
				}
				var failure *fred.HTTPError
				require.ErrorAs(t, err, &failure)
				assert.Equal(t, final, failure.StatusCode)
				assert.Equal(t, fmt.Sprintf("attempt %d", calls), failure.Message)
			})
		})
	}
}

func TestClientRetryBackoff(t *testing.T) {
	t.Parallel()

	for _, header := range []string{"", "invalid", "-1"} {
		t.Run("header="+header, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				var attempts []time.Time
				client := newClient(t, func(*http.Request) (*http.Response, error) {
					attempts = append(attempts, time.Now())
					resp := response(http.StatusTooManyRequests, "")
					if header != "" {
						resp.Header = http.Header{"Retry-After": {header}}
					}

					return resp, nil
				}, fred.WithMaxRetries(6))

				_, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
				require.Error(t, err)
				require.Len(t, attempts, 7)
				for i, seconds := range []int{1, 2, 4, 8, 16, 30} {
					delay := attempts[i+1].Sub(attempts[i])
					base := time.Duration(seconds) * time.Second
					assert.GreaterOrEqual(t, delay, base)
					assert.LessOrEqual(t, delay, 2*base)
				}
			})
		})
	}
}

func TestClientRetryAfterTooLong(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// name identifies the limit that stops the retry.
		name string

		// header is the server's Retry-After value in seconds.
		header string

		// timeout bounds the complete download.
		timeout time.Duration
	}{
		{"equals remaining time", "5", 5 * time.Second},
		{"exceeds remaining time", "6", 5 * time.Second},
		{"exceeds maximum wait", "61", 2 * time.Minute},
		{"overflows duration", "999999999999", 2 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				calls := 0
				client := newClient(t, func(*http.Request) (*http.Response, error) {
					calls++
					resp := response(http.StatusTooManyRequests, "")
					resp.Header = http.Header{"Retry-After": {tc.header}}

					return resp, nil
				})

				ctx, cancel := context.WithTimeout(t.Context(), tc.timeout)
				defer cancel()
				start := time.Now()
				dates, err := client.ReleaseDates(ctx, 192, fred.ReleaseDatesParams{})

				require.ErrorContains(t, err, "HTTP 429 Too Many Requests")
				assert.Nil(t, dates)
				assert.Equal(t, 1, calls)
				assert.Equal(t, time.Duration(0), time.Since(start))
			})
		})
	}
}

func TestClientSharedRetryAfter(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		// header is the cooldown sent with a final 429.
		header string

		// delay is the minimum wait for a different release on the same client.
		delay time.Duration
	}{
		{"90", 90 * time.Second},
		{"invalid", time.Second},
		{"", time.Second},
	} {
		t.Run("header="+tc.header, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				calls := 0
				client := newClient(t, func(*http.Request) (*http.Response, error) {
					calls++
					resp := response(http.StatusTooManyRequests, "")
					resp.Header = http.Header{"Retry-After": {tc.header}}

					return resp, nil
				}, fred.WithRequestsPerMinute(0), fred.WithMaxRetries(0))

				start := time.Now()
				_, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
				require.ErrorContains(t, err, "HTTP 429 Too Many Requests")
				assert.Equal(t, 1, calls)

				ctx, cancel := context.WithTimeout(t.Context(), tc.delay/2)
				defer cancel()
				_, err = client.ReleaseDates(ctx, 193, fred.ReleaseDatesParams{})
				require.ErrorIs(t, err, context.DeadlineExceeded)
				assert.Equal(t, 1, calls)

				_, err = client.ReleaseDates(t.Context(), 194, fred.ReleaseDatesParams{})
				require.ErrorContains(t, err, "HTTP 429 Too Many Requests")
				assert.Equal(t, 2, calls)
				assert.Equal(t, tc.delay, time.Since(start))
			})
		})
	}
}

func TestClientConcurrentRetryAfter(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		client := newClient(t, func(req *http.Request) (*http.Response, error) {
			resp := response(http.StatusTooManyRequests, "")
			switch req.URL.Query().Get("release_id") {
			case "192":
				// The first 429 arrives after the second request has started.
				time.Sleep(1500 * time.Millisecond)
				resp.Header = http.Header{"Retry-After": {"5"}}
			case "193":
				// This later response cannot shorten the existing cooldown.
				time.Sleep(750 * time.Millisecond)
				resp.Header = http.Header{"Retry-After": {"1"}}
			}

			return resp, nil
		}, fred.WithRequestsPerMinute(60), fred.WithMaxRetries(0))

		// Start the downloads in order and bound their waits with one deadline.
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		start := time.Now()
		var wg sync.WaitGroup
		var failures [3]error
		for i, releaseID := range []int64{192, 193, 194} {
			wg.Go(func() {
				_, failures[i] = client.ReleaseDates(ctx, releaseID, fred.ReleaseDatesParams{})
			})
			synctest.Wait()
		}
		wg.Wait()

		for _, err := range failures {
			require.ErrorContains(t, err, "HTTP 429 Too Many Requests")
		}
		assert.Equal(t, 6500*time.Millisecond, time.Since(start))
	})
}

func TestClientCallerDeadline(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		deadline := time.Now().Add(2 * time.Minute)
		ctx, cancel := context.WithDeadline(t.Context(), deadline)
		defer cancel()

		calls := 0
		client := newClient(t, func(req *http.Request) (*http.Response, error) {
			calls++
			got, ok := req.Context().Deadline()
			require.True(t, ok)
			assert.Equal(t, deadline, got)

			time.Sleep(40 * time.Second)
			if calls == 1 {
				resp := response(http.StatusTooManyRequests, "")
				resp.Header = http.Header{"Retry-After": {"30"}}

				return resp, nil
			}

			return response(http.StatusOK, `{"realtime_start":"2026-01-01","realtime_end":"2026-01-01","count":0,"offset":0,"limit":1,"release_dates":[]}`), nil
		})

		start := time.Now()
		dates, err := client.ReleaseDates(ctx, 192, fred.ReleaseDatesParams{})
		require.NoError(t, err)
		assert.Empty(t, dates)
		assert.Equal(t, 2, calls)
		assert.Equal(t, 110*time.Second, time.Since(start))
	})
}

func TestClientTransportErrors(t *testing.T) {
	t.Parallel()

	for name, transport := range map[string]transportFunc{
		"send": func(*http.Request) (*http.Response, error) {
			return nil, io.ErrUnexpectedEOF
		},
		"read": func(*http.Request) (*http.Response, error) {
			body := iotest.ErrReader(io.ErrUnexpectedEOF)

			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body)}, nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dates, err := newClient(t, transport).ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
			require.ErrorIs(t, err, io.ErrUnexpectedEOF)
			var failure *fred.HTTPError
			assert.False(t, errors.As(err, &failure))
			assert.ErrorContains(t, err, io.ErrUnexpectedEOF.Error())
			assert.NotContains(t, err.Error(), testKey())
			assert.Nil(t, dates)
		})
	}
}

func TestClientLargeResponse(t *testing.T) {
	t.Parallel()

	body := strings.Repeat(" ", 4<<20) + `{"realtime_start":"2026-01-01","realtime_end":"2026-01-01",
		"count":1,"offset":0,"limit":1,"release_dates":[{"release_id":192,"date":"2026-01-01"}]}`
	client := newClient(t, func(*http.Request) (*http.Response, error) {
		return response(http.StatusOK, body), nil
	})

	dates, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
	require.NoError(t, err)
	assert.Equal(t, []fred.ReleaseDate{{ReleaseID: 192, Date: date(t, "2026-01-01")}}, dates)
}

func TestClientContextErrors(t *testing.T) {
	t.Parallel()

	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		t.Run(cause.Error(), func(t *testing.T) {
			t.Parallel()

			client := newClient(t, func(*http.Request) (*http.Response, error) {
				return nil, fmt.Errorf("transport: %w", cause)
			})
			_, err := client.ReleaseDates(t.Context(), 192, fred.ReleaseDatesParams{})
			require.ErrorIs(t, err, cause)
			assert.NotContains(t, err.Error(), testKey())
		})
	}
}

func TestClientCanceledBeforeRequest(t *testing.T) {
	t.Parallel()

	client := newClient(t, func(*http.Request) (*http.Response, error) {
		return nil, errors.New("unexpected request")
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := client.ReleaseDates(ctx, 192, fred.ReleaseDatesParams{})
	assert.ErrorIs(t, err, context.Canceled)
}
