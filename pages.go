package teleonomy

import (
	"context"
	"errors"
	"iter"
)

// iterateItems yields the items of each page and loads the next page only when
// the caller asks for more. The server owns its cursors. A repeated one is an
// error, since following it would loop and stopping would return a partial list
// as if it were complete. start is the caller's own cursor, which must be nil.
func iterateItems[T any](
	ctx context.Context, start *string,
	load func(pageToken *string) (items []T, nextPageToken *string, err error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		if start != nil {
			yield(zero, errors.New("teleonomy: PageToken must be nil when reading every page"))
			return
		}
		seen := map[string]bool{}
		var pageToken *string
		for {
			items, next, err := load(pageToken)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range items {
				if err := contextError(ctx); err != nil {
					yield(zero, err)
					return
				}
				if !yield(item, nil) {
					return
				}
			}
			if next == nil || *next == "" {
				return
			}
			if seen[*next] {
				yield(zero, &Error{Code: "invalid_response", Message: "The service returned a repeated page token."})
				return
			}
			seen[*next] = true
			pageToken = next
		}
	}
}

func collect[T any](items iter.Seq2[T, error]) ([]T, error) {
	all := []T{}
	for item, err := range items {
		if err != nil {
			return nil, err
		}
		all = append(all, item)
	}
	return all, nil
}
