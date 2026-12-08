package associatedteam

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/go-resty/resty/v2"
)

// ListPage is one server collection response; NextLink is not followed implicitly.
type ListPage struct {
	Items    []Team `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

// ListMine reads one collection page. Use an explicit All method or pager to traverse.
func (s *Service) ListMine(ctx context.Context, bounds client.PagingOptions) (*ListPage, *resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, nil, err
	}
	pager, err := s.NewMinePager(bounds)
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

// ListForUser reads one collection page. Use an explicit All method or pager to traverse.
func (s *Service) ListForUser(ctx context.Context, userID string, bounds client.PagingOptions) (*ListPage, *resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, nil, err
	}
	pager, err := s.NewPager(userID, bounds)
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
