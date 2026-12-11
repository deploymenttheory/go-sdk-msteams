package associatedteam

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// ListPage is one server collection response; NextLink is not followed implicitly.
type ListPage struct {
	Items    []Team `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

// ListMine reads one collection page. Use an explicit All method or pager to traverse.
func (s *Service) ListMine(ctx context.Context, bounds client.PagingOptions) (*ListPage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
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
	return &ListPage{Items: page.Items, NextLink: page.Next}, page.Response, nil
}

// ListForUser reads one collection page. Use an explicit All method or pager to traverse.
func (s *Service) ListForUser(ctx context.Context, userID string, bounds client.PagingOptions) (*ListPage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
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
	return &ListPage{Items: page.Items, NextLink: page.Next}, page.Response, nil
}
