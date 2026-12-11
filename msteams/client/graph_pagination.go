package client

import (
	"context"
	"net/http"

	"resty.dev/v3"
)

// DecodeGraphPage reads Graph's collection envelope. Its next link is an opaque URL.
func DecodeGraphPage[T any](body []byte) (PageContent[T], error) {
	return DecodeCollection[T](body, "value", "@odata.nextLink")
}

// NewGraphPager configures the shared pager for Graph collection GETs.
func NewGraphPager[T any](scope *Scope, request Request, options PagingOptions) (*Pager[T], error) {
	if request.Method != http.MethodGet ||
		options.Style != 0 && options.Style != LinkPaging || options.Parameter != "" ||
		options.ExpectedStatus != 0 && options.ExpectedStatus != http.StatusOK {
		return nil, ErrPagination
	}
	options.Style = LinkPaging
	options.ExpectedStatus = http.StatusOK
	return NewPager(scope.Bind(Graph), request, DecodeGraphPage[T], options)
}

// GetGraphPage reads one Graph page through the same handler used for traversal.
func GetGraphPage[T any](ctx context.Context, scope *Scope, request Request) (Page[T], *resty.Response, error) {
	pager, err := NewGraphPager[T](scope, request, PagingOptions{})
	if err != nil {
		return Page[T]{}, nil, err
	}
	page, _, err := pager.Next(ctx)
	return page, page.Response, err
}
