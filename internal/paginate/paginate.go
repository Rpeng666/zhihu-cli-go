// Package paginate provides a generic iterator for Zhihu's cursor-based list APIs.
package paginate

import (
	"context"
)

// FetchFunc fetches one page of results starting at offset.
// Returns items, whether the list has ended, and any error.
type FetchFunc[T any] func(ctx context.Context, offset, limit int) ([]T, bool, error)

// All collects up to maxItems items across multiple pages.
// Pass maxItems=0 for unlimited (will fetch until is_end).
func All[T any](ctx context.Context, fetch FetchFunc[T], limit, maxItems int) ([]T, error) {
	var results []T
	offset := 0
	for {
		if maxItems > 0 && len(results) >= maxItems {
			break
		}

		pageSize := limit
		if maxItems > 0 && len(results)+pageSize > maxItems {
			pageSize = maxItems - len(results)
		}

		items, isEnd, err := fetch(ctx, offset, pageSize)
		if err != nil {
			return results, err
		}
		results = append(results, items...)
		if isEnd || len(items) == 0 {
			break
		}
		offset += len(items)
	}
	return results, nil
}

// Chan returns a channel that streams items one by one.
// Close ctx to stop early.
func Chan[T any](ctx context.Context, fetch FetchFunc[T], limit int) <-chan T {
	ch := make(chan T, limit)
	go func() {
		defer close(ch)
		offset := 0
		for {
			items, isEnd, err := fetch(ctx, offset, limit)
			if err != nil {
				return
			}
			for _, item := range items {
				select {
				case ch <- item:
				case <-ctx.Done():
					return
				}
			}
			if isEnd || len(items) == 0 {
				return
			}
			offset += len(items)
		}
	}()
	return ch
}
