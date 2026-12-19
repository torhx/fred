package fred

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
)

// getPages follows FRED's first count unless the caller requests one page.
func (c *Client) getPages[P page[T], T any](ctx context.Context, path string, query url.Values, offset, limit *int) ([]T, error) {
	if offset != nil || limit != nil {
		return c.getRequestedPage[P](ctx, path, query, offset, limit)
	}

	var rows []T
	var total int
	for {
		query.Set("offset", strconv.Itoa(len(rows)))
		batch, count, err := c.getPage[P](ctx, path, query)
		if err != nil {
			return nil, fmt.Errorf("offset %d: %w", len(rows), err)
		}

		if len(rows) == 0 {
			rows, total = batch, count
		} else {
			rows = append(rows, batch...)
		}
		if len(batch) == 0 || len(rows) >= total {
			return rows, nil
		}
	}
}

func (c *Client) getRequestedPage[P page[T], T any](ctx context.Context, path string, query url.Values, offset, limit *int) ([]T, error) {
	start := 0
	if offset != nil {
		start = *offset
		if start < 0 {
			return nil, errors.New("offset must be nonnegative")
		}
		query.Set("offset", strconv.Itoa(start))
	}
	if limit != nil {
		if *limit < 1 {
			return nil, errors.New("limit must be positive")
		}
		query.Set("limit", strconv.Itoa(*limit))
	}

	rows, _, err := c.getPage[P](ctx, path, query)
	if err != nil {
		return nil, fmt.Errorf("offset %d: %w", start, err)
	}

	return rows, nil
}

func (c *Client) getPage[P page[T], T any](ctx context.Context, path string, query url.Values) ([]T, int, error) {
	body, err := c.get(ctx, path, query)
	if err != nil {
		return nil, 0, err
	}

	var decoded P
	if err := json.Unmarshal(body, &decoded); err != nil {
		return nil, 0, fmt.Errorf("decode page: %w", err)
	}

	return decoded.rows()
}

type page[T any] interface {
	// rows returns this page's records and the total count across all pages.
	rows() ([]T, int, error)
}
