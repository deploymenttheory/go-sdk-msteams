package teamsartifact

import (
	"context"
	"net/http"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/go-resty/resty/v2"
)

// DriveTarget selects one drive or one user's default drive explicitly.
type DriveTarget struct {
	DriveID string
	UserID  string
}

// ChildrenPage is one native drive-item children response.
type ChildrenPage struct {
	Items    []DriveItem `json:"value"`
	NextLink string      `json:"@odata.nextLink,omitempty"`
}

func childRequest(target DriveTarget, itemID string) (client.Request, error) {
	valid := func(value string) bool {
		return strings.TrimSpace(value) != "" && value != "." && value != ".." && !strings.ContainsAny(value, `/\`) && !strings.ContainsFunc(value, unicode.IsControl)
	}
	var path []string
	switch {
	case valid(target.DriveID) && target.UserID == "":
		path = []string{"v1.0", "drives", target.DriveID}
	case valid(target.UserID) && target.DriveID == "":
		path = []string{"v1.0", "users", target.UserID, "drive"}
	default:
		return client.Request{}, ErrInput
	}
	if !valid(itemID) {
		return client.Request{}, ErrInput
	}
	return client.Request{Method: http.MethodGet, Path: append(path, "items", itemID, "children"), Replay: client.ReplaySafe, Header: http.Header{"Accept": {"application/json"}}}, nil
}

// ListChildren reads one selected folder, without traversing descendant folders.
func (s *Service) ListChildren(ctx context.Context, target DriveTarget, itemID string) (*ChildrenPage, *resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, nil, err
	}
	req, err := childRequest(target, itemID)
	if err != nil {
		return nil, nil, err
	}
	response, err := s.scope.Do(ctx, req, nil)
	if err != nil {
		return nil, response, err
	}
	if response.StatusCode() != http.StatusOK {
		return nil, response, client.ErrPageStatus
	}
	page, err := client.DecodeCollection[DriveItem](response.Body(), "value", "@odata.nextLink")
	if err != nil {
		return nil, response, err
	}
	return &ChildrenPage{Items: page.Items, NextLink: page.Next}, response, nil
}

// NewChildrenPager explicitly traverses pages of one folder's native children.
func (s *Service) NewChildrenPager(target DriveTarget, itemID string, limits client.PagingOptions) (*client.Pager[DriveItem], error) {
	if s == nil || s.scope == nil || s.scope.Session() == nil {
		return nil, client.ErrClosed
	}
	if s.scope.Backend() != client.Graph {
		return nil, client.ErrDestination
	}
	if _, err := s.scope.Session().Info(); err != nil {
		return nil, err
	}
	req, err := childRequest(target, itemID)
	if err != nil {
		return nil, err
	}
	if limits.Style != 0 && limits.Style != client.LinkPaging || limits.Parameter != "" || limits.ExpectedStatus != 0 && limits.ExpectedStatus != http.StatusOK {
		return nil, client.ErrPagination
	}
	limits.Style, limits.ExpectedStatus = client.LinkPaging, http.StatusOK
	return client.NewPager(s.scope, req, func(raw []byte) (client.PageContent[DriveItem], error) {
		return client.DecodeCollection[DriveItem](raw, "value", "@odata.nextLink")
	}, limits)
}

// ListChildrenAll explicitly reads every page of the selected folder's children.
func (s *Service) ListChildrenAll(ctx context.Context, target DriveTarget, itemID string, limits client.PagingOptions) (client.ListResult[DriveItem], error) {
	if err := s.ready(ctx); err != nil {
		return client.ListResult[DriveItem]{}, err
	}
	pager, err := s.NewChildrenPager(target, itemID, limits)
	if err != nil {
		return client.ListResult[DriveItem]{}, err
	}
	return pager.Collect(ctx)
}
