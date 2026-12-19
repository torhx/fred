package fred

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/talav/civil"
	"github.com/talav/httpretry"
)

const (
	apiURL = "https://api.stlouisfed.org/fred/"

	// timestampLayout uses FRED's hour-only UTC offset.
	timestampLayout      = "2006-01-02 15:04:05-07"
	maxRequestsPerMinute = 120
	minRetryWait         = time.Second
)

// Client shares FRED's request budget across calls. Reuse one client per
// API key. It is safe for concurrent use.
type Client struct {
	// apiKey authenticates v1 queries and v2 bearer requests.
	apiKey string

	// httpClient shares rate limiting and retry settings across all pages.
	httpClient *http.Client
}

// NewClient creates a FRED client using [http.DefaultTransport] unless
// [WithTransport] supplies a custom transport.
// By default the client allows 120 requests per minute and retries each request
// up to three times on HTTP 429, 500, 502, 503 and 504. Nil options are ignored.
func NewClient(apiKey string, options ...ClientOption) (*Client, error) {
	cfg := clientConfig{
		apiKey:            strings.TrimSpace(apiKey),
		requestsPerMinute: maxRequestsPerMinute,
		maxRetries:        3,
	}
	for _, option := range options {
		if option != nil {
			option(&cfg)
		}
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	limiter := &httpretry.RateLimitTransport{
		Base:              cfg.transport,
		RequestsPerMinute: cfg.requestsPerMinute,
		FallbackWait:      minRetryWait,
	}

	retry := &httpretry.Transport{
		Base:        limiter,
		MaxAttempts: cfg.maxRetries + 1,
		MinWait:     minRetryWait,
		MaxWait:     time.Minute,
		ShouldRetry: httpretry.StatusCodes(
			http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway,
			http.StatusServiceUnavailable, http.StatusGatewayTimeout,
		),
	}

	return &Client{
		apiKey:     cfg.apiKey,
		httpClient: &http.Client{Transport: retry},
	}, nil
}

func (c *Client) get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("build FRED request: %w", err)
	}

	query.Set("file_type", "json")
	query.Set("api_key", c.apiKey)
	req.URL.RawQuery = query.Encode()

	return c.do(req)
}

func (c *Client) do(req *http.Request) ([]byte, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Do wraps the transport error in a *url.Error containing the full request URL.
		return nil, fmt.Errorf("send FRED request: %w", errors.Unwrap(err))
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, c.httpError(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read FRED response: %w", err)
	}

	return body, nil
}

func (c *Client) httpError(resp *http.Response) *HTTPError {
	failure := &HTTPError{StatusCode: resp.StatusCode}

	// A proxy may return a large HTML page in place of FRED's short JSON error.
	const maxErrorBytes = 64 << 10
	var detail struct {
		// ErrorMessage describes a v1 request failure.
		ErrorMessage string `json:"error_message"`

		// Message describes a v2 request failure.
		Message string `json:"message"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxErrorBytes)).Decode(&detail); err == nil {
		failure.Message = strings.ReplaceAll(cmp.Or(detail.ErrorMessage, detail.Message), c.apiKey, "[redacted]")
	}

	return failure
}

// HTTPError reports the final HTTP failure after any retries.
// Use [errors.As] to find it through endpoint and pagination errors.
type HTTPError struct {
	// StatusCode is the HTTP status of the response.
	StatusCode int

	// Message is FRED's description with the API key removed, or empty when unavailable.
	Message string
}

// Error includes the HTTP status and any description returned by FRED.
func (e *HTTPError) Error() string {
	status := fmt.Sprintf("FRED returned HTTP %d %s", e.StatusCode, http.StatusText(e.StatusCode))
	if e.Message != "" {
		return status + ": " + e.Message
	}

	return status
}

// SortOrder determines the direction of a FRED result list.
type SortOrder string

const (
	// SortAscending puts smaller values first.
	SortAscending SortOrder = "asc"
	// SortDescending puts larger values first.
	SortDescending SortOrder = "desc"
)

// ClientOption configures a client at construction.
type ClientOption func(*clientConfig)

// WithTransport supplies the transport used for each attempt after pacing.
// A nil transport uses [http.DefaultTransport]. Keep v1 query strings and
// v2 Authorization headers private.
func WithTransport(transport http.RoundTripper) ClientOption {
	return func(cfg *clientConfig) { cfg.transport = transport }
}

// WithRequestsPerMinute sets the request rate from 1 to 120. Zero disables
// proactive pacing. The client still honors HTTP 429 responses.
func WithRequestsPerMinute(n int) ClientOption {
	return func(cfg *clientConfig) { cfg.requestsPerMinute = n }
}

// WithMaxRetries sets the number of additional attempts per request on HTTP
// 429, 500, 502, 503 and 504. Zero disables retries. A delay longer than a minute or
// a delay that would use up the request deadline also stops retries.
func WithMaxRetries(n int) ClientOption {
	return func(cfg *clientConfig) { cfg.maxRetries = n }
}

type clientConfig struct {
	// apiKey is the trimmed FRED credential.
	apiKey string

	// transport sends each request attempt, defaulting to http.DefaultTransport.
	transport http.RoundTripper

	// requestsPerMinute sets the shared request rate, or zero for external pacing.
	requestsPerMinute int

	// maxRetries excludes the initial request.
	maxRetries int
}

func (c clientConfig) validate() error {
	switch {
	case len(c.apiKey) != 32 || strings.Trim(c.apiKey, "abcdefghijklmnopqrstuvwxyz0123456789") != "":
		return errors.New("FRED API key must contain 32 lowercase letters or digits")
	case c.requestsPerMinute < 0 || c.requestsPerMinute > maxRequestsPerMinute:
		return fmt.Errorf("requests per minute must be between 0 and %d", maxRequestsPerMinute)
	case c.maxRetries < 0:
		return errors.New("maximum retries must be nonnegative")
	case c.maxRetries == math.MaxInt:
		return errors.New("maximum retries must leave room for the first attempt")
	}

	return nil
}

type realTimeBounds struct {
	// Start is the first day this revision was current in FRED's response.
	Start civil.Date `json:"realtime_start"`

	// End is the last included day in the response.
	End civil.Date `json:"realtime_end"`
}

func (b realTimeBounds) period() (civil.DateRange, error) {
	return civil.NewDateRange(b.Start, b.End.AddDays(1))
}

func setRealTimePeriod(query url.Values, period *civil.DateRange) error {
	if period != nil && !period.IsValid() {
		return errors.New("invalid real-time period")
	}
	setPeriod(query, "realtime_start", "realtime_end", period)

	return nil
}

// FRED includes both endpoints. A civil.DateRange excludes the end date.
func setPeriod(query url.Values, startKey, endKey string, period *civil.DateRange) {
	if period != nil {
		query.Set(startKey, period.Start().String())
		query.Set(endKey, period.End().AddDays(-1).String())
	}
}

func setOrder[T ~string](query url.Values, orderBy *T, sortOrder *SortOrder) {
	if orderBy != nil {
		query.Set("order_by", string(*orderBy))
	}
	if sortOrder != nil {
		query.Set("sort_order", string(*sortOrder))
	}
}
