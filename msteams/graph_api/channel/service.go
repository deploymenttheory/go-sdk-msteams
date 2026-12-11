package channel

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

var (
	ErrUnexpectedStatus = client.ErrUnexpectedStatus
	ErrProjection       = errors.New("channel host identity is unavailable or inconsistent")
)

// Service manages native channel CRUD and collection operations. Construction
// acquires no credentials and performs no discovery or HTTP requests.
type Service struct{ scope *client.Scope }

// NewService binds the resource to one root client's Graph scope.
func NewService(scope *client.Scope) *Service {
	scope = scope.Bind(client.Graph)

	return &Service{scope: scope}
}

func request(method, teamID, channelID string, collection Collection) (client.Request, error) {
	if !identifier.UUID(teamID) {
		return client.Request{}, client.ErrRequest
	}
	if collection == "" {
		collection = Hosted
	}
	if collection != Hosted && collection != All && collection != Incoming {
		return client.Request{}, client.ErrRequest
	}
	path := []string{"beta", "teams", teamID, string(collection)}
	if channelID != "" {
		if strings.TrimSpace(channelID) == "" || channelID == "." || channelID == ".." || strings.ContainsRune(channelID, '\\') || strings.ContainsFunc(channelID, unicode.IsControl) {
			return client.Request{}, client.ErrRequest
		}
		path = append(path, channelID)
	}
	req := client.Request{Method: method, Path: path, Header: http.Header{"Accept": {"application/json"}}}
	if method == http.MethodGet {

	}
	return req, nil
}

func readOptions(req *client.Request, options ReadOptions) error {
	req.Query = make(url.Values)
	if len(options.Select) != 0 {
		for _, field := range options.Select {
			if strings.TrimSpace(field) == "" || strings.ContainsAny(field, ",\r\n") {
				return client.ErrRequest
			}
		}
		req.Query.Set("$select", strings.Join(options.Select, ","))
	}
	if options.IncludeUnknownEnumMembers {
		req.Header.Set("Prefer", "include-unknown-enum-members")
	}
	return nil
}

// GetById reads one native channel. Its opaque ID is escaped as one segment;
// response web/OData URLs are retained as data and are never followed.
func (s *Service) GetById(ctx context.Context, teamID, channelID string, options ReadOptions) (*Channel, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if channelID == "" {
		return nil, nil, client.ErrRequest
	}
	req, err := request(http.MethodGet, teamID, channelID, Hosted)
	if err != nil {
		return nil, nil, err
	}
	if err := readOptions(&req, options); err != nil {
		return nil, nil, err
	}

	var value Channel
	response, err := s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(
		req.Body).SetResult(&value).
		Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}

	return &value, response, nil
}

// UpdateById sends exactly the selected writable fields once. An empty patch
// remains {}, as observed in the pinned client; Graph decides its acceptance.
func (s *Service) UpdateById(ctx context.Context, teamID, channelID string, value UpdateRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.mutate(ctx, http.MethodPatch, teamID, channelID, value)
}

// DeleteById removes only this channel. It never deletes its backing team.
func (s *Service) DeleteById(ctx context.Context, teamID, channelID string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.mutate(ctx, http.MethodDelete, teamID, channelID, nil)
}

func (s *Service) mutate(ctx context.Context, method, teamID, channelID string, value any) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if channelID == "" {
		return nil, client.ErrRequest
	}
	req, err := request(method, teamID, channelID, Hosted)
	if err != nil {
		return nil, err
	}
	req.Body = value
	return s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).Execute(req.Method, req.URL)
}

func listRequest(teamID string, options ListOptions) (client.Request, error) {
	req, err := request(http.MethodGet, teamID, "", options.Collection)
	if err != nil {
		return client.Request{}, err
	}
	if err := readOptions(&req, options.ReadOptions); err != nil {
		return client.Request{}, err
	}
	if options.MembershipType != nil {
		if options.Collection == Incoming || !validType(*options.MembershipType) {
			return client.Request{}, client.ErrRequest
		}
		req.Query.Set("$filter", "membershipType eq '"+string(*options.MembershipType)+"'")
	}
	return req, nil
}

func decodePage(data []byte) (client.PageContent[Channel], error) {
	return client.DecodeCollection[Channel](data, "value", "@odata.nextLink")
}

// List reads one hosted/all/incoming page, preserving the untrusted next link.
func (s *Service) List(ctx context.Context, teamID string, options ListOptions) (*ListPage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req, err := listRequest(teamID, options)
	if err != nil {
		return nil, nil, err
	}
	var page ListPage
	response, err := s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(
		req.Body).SetResult(&page).
		Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}

	return &page, response, nil
}

// NewPager constructs a lazy origin-validated traversal. Only link paging and
// MaxPages/MaxItems bounds are allowed; it performs no token acquisition.
func (s *Service) NewPager(teamID string, options ListOptions, limits client.PagingOptions) (*client.Pager[Channel], error) {

	req, err := listRequest(teamID, options)
	if err != nil {
		return nil, err
	}
	if limits.Style != 0 && limits.Style != client.LinkPaging || limits.Parameter != "" || limits.ExpectedStatus != 0 && limits.ExpectedStatus != http.StatusOK {
		return nil, client.ErrPagination
	}
	limits.Style, limits.ExpectedStatus = client.LinkPaging, http.StatusOK
	return client.NewPager(s.scope, req, decodePage, limits)
}

// ListAll collects a bounded complete collection. On failure the result
// retains partial items and the last response; a nonnil error means incomplete.
func (s *Service) ListAll(ctx context.Context, teamID string, options ListOptions, limits client.PagingOptions) (client.ListResult[Channel], error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return client.ListResult[Channel]{}, err
	}

	pager, err := s.NewPager(teamID, options, limits)
	if err != nil {
		return client.ListResult[Channel]{}, err
	}
	return pager.Collect(ctx)
}

// ListIncoming reads one page of channels shared into this team.
func (s *Service) ListIncoming(ctx context.Context, teamID string, options ReadOptions) (*ListPage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.List(ctx, teamID, ListOptions{ReadOptions: options, Collection: Incoming})
}

// ListIncomingAll explicitly traverses incoming-channel pages within the bounds.
func (s *Service) ListIncomingAll(ctx context.Context, teamID string, options ReadOptions, limits client.PagingOptions) (client.ListResult[Channel], error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return client.ListResult[Channel]{}, err
	}

	return s.ListAll(ctx, teamID, ListOptions{ReadOptions: options, Collection: Incoming}, limits)
}

func validType(value MembershipType) bool {
	return value == Standard || value == Private || value == Shared
}
