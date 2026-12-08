package licensereport

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/go-resty/resty/v2"
)

type ListPage[T any] struct {
	Items    []T    `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

func readPage[T any](ctx context.Context, scope *client.Scope, req client.Request) (*ListPage[T], *resty.Response, error) {
	response, err := scope.Do(ctx, req, nil)
	if err != nil {
		return nil, response, err
	}
	if response.StatusCode() != http.StatusOK {
		return nil, response, client.ErrPageStatus
	}
	page, err := client.DecodeCollection[T](response.Body(), "value", "@odata.nextLink")
	if err != nil {
		return nil, response, err
	}
	return &ListPage[T]{Items: page.Items, NextLink: page.Next}, response, nil
}

// ListActivity reads one activity report page, without directory or license reads.
func (s *Service) ListActivity(ctx context.Context, period Period) (*ListPage[Activity], *resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, nil, err
	}
	if !validPeriod(period) {
		return nil, nil, ErrInput
	}
	req := readRequest("beta", "reports", "getTeamsUserActivityUserDetail(period='D"+strconv.Itoa(int(period))+"')")
	req.Query = url.Values{"$format": {"application/json"}, "$top": {"2000"}}
	return readPage[Activity](ctx, s.scope, req)
}

// ListUsers reads one directory projection page.
func (s *Service) ListUsers(ctx context.Context) (*ListPage[DirectoryUser], *resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, nil, err
	}
	req := readRequest("v1.0", "users")
	req.Query = url.Values{"$top": {"999"}, "$select": {"id,displayName,userPrincipalName"}}
	return readPage[DirectoryUser](ctx, s.scope, req)
}

// ListLicenseDetailsByUserId reads one native license collection page for the supplied user ID.
func (s *Service) ListLicenseDetailsByUserId(ctx context.Context, id string) (*ListPage[LicenseDetail], *resty.Response, error) {
	if err := s.licenseMode(ctx); err != nil {
		return nil, nil, err
	}
	if !validUserID(id) {
		return nil, nil, ErrInput
	}
	return readPage[LicenseDetail](ctx, s.scope, readRequest("v1.0", "users", id, "licenseDetails"))
}
