package vedismm

import (
	"context"
	"fmt"
)

// Page is one decoded cursor page. NextCursor is opaque and must not be constructed by callers.
type Page[T any] struct {
	Data       []T
	NextCursor *string
}

// PageFetcher obtains one page for an opaque cursor.
type PageFetcher[T any] func(context.Context, *string) (Page[T], error)

// PaginationError reports malformed or cyclic cursor behavior.
type PaginationError struct{ Message string }

func (e *PaginationError) Error() string { return e.Message }

// Pager is a pull-based, context-aware iterator. It starts no goroutines.
type Pager[T any] struct {
	fetch  PageFetcher[T]
	cursor *string
	seen   map[string]bool
	buffer []T
	index  int
	done   bool
}

// NewPager creates a lazy pager. The initial cursor is copied.
func NewPager[T any](fetch PageFetcher[T], initialCursor *string) *Pager[T] {
	if fetch == nil {
		panic("vedismm: nil page fetcher")
	}
	pager := &Pager[T]{fetch: fetch, seen: make(map[string]bool)}
	if initialCursor != nil {
		cursor := *initialCursor
		pager.cursor = &cursor
		pager.seen[cursor] = true
	}
	return pager
}

// Next returns an item, false at the end, or an error.
func (pager *Pager[T]) Next(ctx context.Context) (T, bool, error) {
	var zero T
	if ctx == nil {
		return zero, false, &ConfigurationError{Message: "context must not be nil"}
	}
	for {
		if err := ctx.Err(); err != nil {
			return zero, false, contextError(err)
		}
		if pager.index < len(pager.buffer) {
			item := pager.buffer[pager.index]
			pager.index++
			return item, true, nil
		}
		if pager.done {
			return zero, false, nil
		}

		page, err := pager.fetch(ctx, cloneStringPointer(pager.cursor))
		if err != nil {
			return zero, false, err
		}
		if page.NextCursor != nil {
			if *page.NextCursor == "" {
				return zero, false, &PaginationError{Message: "VediSMM API returned an empty next cursor"}
			}
			if pager.seen[*page.NextCursor] {
				return zero, false, &PaginationError{Message: fmt.Sprintf("VediSMM API cursor loop detected: %s", *page.NextCursor)}
			}
			pager.seen[*page.NextCursor] = true
			pager.cursor = cloneStringPointer(page.NextCursor)
		} else {
			pager.done = true
			pager.cursor = nil
		}
		pager.buffer = page.Data
		pager.index = 0
	}
}

func cloneStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
