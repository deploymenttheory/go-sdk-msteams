package directoryuser

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type ListOptions struct {
	Version string
	Select  []string
	Filter  string
	Top     int
}
type ListPage struct {
	Items    []User `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

func (r *Service) listRequest(options ListOptions) (client.Request, error) {
	version := options.Version
	if version == "" {
		version = "v1.0"
	}
	if version != "v1.0" && version != "beta" || options.Top < 0 || strings.ContainsFunc(options.Filter, unicode.IsControl) {
		return client.Request{}, client.ErrRequest
	}
	query, err := selectQuery(ReadOptions{Select: options.Select})
	if err != nil {
		return client.Request{}, err
	}
	if options.Filter != "" {
		query.Set("$filter", options.Filter)
	}
	if options.Top > 0 {
		query.Set("$top", strconv.Itoa(options.Top))
	}
	req := request("users")
	req.Path[0], req.Query = version, query
	return req, nil
}

// List reads one directory collection page with caller-supplied select/filter options.
func (r *Service) List(ctx context.Context, options ListOptions) (*ListPage, *resty.Response, error) {
	if r == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req, err := r.listRequest(options)
	if err != nil {
		return nil, nil, err
	}
	var decodedWire1 listResponse
	response, err := r.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).SetResult(&decodedWire1).Execute(req.Method, req.URL)
	return decodedWire1.Value, response, err
}

// NewPager constructs a lazy, explicitly requested directory collection traversal.
func (r *Service) NewPager(options ListOptions, limits client.PagingOptions) (*client.Pager[User], error) {
	if r == nil || r.scope == nil || r.scope.Session() == nil {
		return nil, client.ErrClosed
	}
	if r.scope.Backend() != client.Graph {
		return nil, client.ErrDestination
	}
	if _, err := r.scope.Info(); err != nil {
		return nil, err
	}
	req, err := r.listRequest(options)
	if err != nil {
		return nil, err
	}
	if limits.Style != 0 && limits.Style != client.LinkPaging || limits.Parameter != "" || limits.ExpectedStatus != 0 && limits.ExpectedStatus != http.StatusOK {
		return nil, client.ErrPagination
	}
	limits.Style, limits.ExpectedStatus = client.LinkPaging, http.StatusOK
	return client.NewPager(r.scope, req, func(raw []byte) (client.PageContent[User], error) {
		return client.DecodeCollection[User](raw, "value", "@odata.nextLink")
	}, limits)
}

// ListAll explicitly traverses directory collection pages, retaining partial results on failure.
func (r *Service) ListAll(ctx context.Context, options ListOptions, limits client.PagingOptions) (client.ListResult[User], error) {
	if r == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return client.ListResult[User]{}, err
	}

	pager, err := r.NewPager(options, limits)
	if err != nil {
		return client.ListResult[User]{}, err
	}
	return pager.Collect(ctx)
}
