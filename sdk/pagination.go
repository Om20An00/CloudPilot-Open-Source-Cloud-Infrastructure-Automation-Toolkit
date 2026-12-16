package linode

import (
	"context"
	"net/url"
	"strconv"
)

const defaultPageSize = 100

// ListOptions controls a single page request.
type ListOptions struct {
	// Page is 1-based. Zero means the first page.
	Page int
	// PageSize is the number of results per page (API default 100, max 500).
	PageSize int
}

func (o *ListOptions) values() url.Values {
	v := url.Values{}
	if o == nil {
		return v
	}
	if o.Page > 0 {
		v.Set("page", strconv.Itoa(o.Page))
	}
	if o.PageSize > 0 {
		v.Set("page_size", strconv.Itoa(o.PageSize))
	}
	return v
}

// Page is one page of a paginated API collection.
type Page[T any] struct {
	Data    []T `json:"data"`
	Page    int `json:"page"`
	Pages   int `json:"pages"`
	Results int `json:"results"`
}

// HasNext reports whether more pages exist after this one.
func (p *Page[T]) HasNext() bool { return p.Page < p.Pages }

func listPage[T any](ctx context.Context, c *Client, path string, opts *ListOptions) (*Page[T], error) {
	var page Page[T]
	if err := c.do(ctx, "GET", path, opts.values(), nil, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// listAll walks every page of a collection and returns all items.
func listAll[T any](ctx context.Context, c *Client, path string) ([]T, error) {
	var all []T
	for page := 1; ; page++ {
		p, err := listPage[T](ctx, c, path, &ListOptions{Page: page, PageSize: defaultPageSize})
		if err != nil {
			return nil, err
		}
		all = append(all, p.Data...)
		if !p.HasNext() || len(p.Data) == 0 {
			return all, nil
		}
	}
}
