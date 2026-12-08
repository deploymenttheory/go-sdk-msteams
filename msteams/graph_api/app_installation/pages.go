package appinstallation

import (
	"context"

	"github.com/go-resty/resty/v2"
)

// ListPage is one server collection response; NextLink is not followed implicitly.
type ListPage struct {
	Items    []Installation `json:"value"`
	NextLink string         `json:"@odata.nextLink,omitempty"`
}

// List reads one collection page. Use an explicit All method or pager to traverse.
func (s *Service) List(ctx context.Context, target Target, options ListOptions) (*ListPage, *resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, nil, err
	}
	pager, err := s.NewPager(target, options)
	if err != nil {
		return nil, nil, err
	}
	page, _, err := pager.Next(ctx)
	if err != nil {
		return nil, page.Response, err
	}
	value, err := decode(page.Response.Body())
	if err != nil {
		return nil, page.Response, err
	}
	return &ListPage{Items: value.Items, NextLink: value.Next}, page.Response, nil
}
