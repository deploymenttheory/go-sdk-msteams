package appinstallation

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// ListPage is one server collection response; NextLink is not followed implicitly.
type ListPage struct {
	Items    []Installation `json:"value"`
	NextLink string         `json:"@odata.nextLink,omitempty"`
}

// List reads one collection page. Use an explicit All method or pager to traverse.
func (s *Service) List(ctx context.Context, target Target, options ListOptions) (*ListPage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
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
	return &ListPage{Items: page.Items, NextLink: page.Next}, page.Response, nil
}
