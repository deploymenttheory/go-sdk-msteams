package team

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

var (
	ErrUnexpectedStatus = client.ErrUnexpectedStatus
	ErrArchiveOption    = errors.New("SharePoint archive option requires delegated authentication")
	errModel            = errors.New("team response has no identity")
	bindingID           = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

// Service manages native Graph teams. It uses the same session as the root
// client; construction acquires no credentials and starts no requests.
type Service struct{ scope *client.Scope }

func NewService(scope *client.Scope) *Service {
	scope = scope.Bind(client.Graph)

	return &Service{scope: scope}
}

func request(method string, path ...string) client.Request {
	return client.Request{Method: method, Path: append([]string{"v1.0"}, path...),
		Header: http.Header{"Accept": {"application/json"}}}
}

// GetById reads one native team. Group properties are not separately hydrated.
func (s *Service) GetById(ctx context.Context, id string) (*Team, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.UUID(id) {
		return nil, nil, client.ErrRequest
	}
	req := request(http.MethodGet, "teams", id)

	var decodedResponse0 requestDecodedDecodeTeam
	response, err := s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).SetResult(&decodedResponse0).Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}
	value := decodedResponse0.Value
	return value, response, err
}

// UpdateById sparsely patches settings. Explicit false/empty containers survive.
// It does not patch the backing group or perform a follow-up read.
func (s *Service) UpdateById(ctx context.Context, id string, settings Settings) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.UUID(id) {
		return nil, client.ErrRequest
	}
	req := request(http.MethodPatch, "teams", id)
	req.Body = settings
	return s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).Execute(req.Method, req.URL)
}

// DeleteById deletes the backing Microsoft 365 group, including the team and its
// associated group resources. There is no native DELETE /teams endpoint. The
// caller owns lifecycle recovery; a failed/ambiguous delete is never replayed.
func (s *Service) DeleteById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.UUID(id) {
		return nil, client.ErrRequest
	}
	return s.scope.NewRequest(ctx).SetPathSegments(request(http.MethodDelete, "groups", id).Path...).SetQueryValues(request(http.MethodDelete, "groups", id).Query).SetHeaders(request(http.MethodDelete, "groups", id).Header).SetBody(request(http.MethodDelete, "groups", id).Body).Execute(request(http.MethodDelete, "groups", id).Method, request(http.MethodDelete, "groups", id).URL)
}

// CreateFromGroup teamifies an existing group with an owner. A successful 201
// returns a team; SharePoint provisioning may still be incomplete. Group
// replication errors are returned directly. No group is created/deleted, no
// propagation retry is hidden, and no async-create contract is inferred here.
func (s *Service) CreateFromGroup(ctx context.Context, groupID string, settings Settings) (*Team, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.UUID(groupID) {
		return nil, nil, client.ErrRequest
	}
	req := request(http.MethodPut, "groups", groupID, "team")
	req.Body = settings
	var decodedResponse1 requestDecodedDecodeTeam
	response, err := s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).SetResult(&decodedResponse1).Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}
	value := decodedResponse1.Value
	return value, response, err
}

// ListOptions maps only the documented native teams collection parameters.
// Filter is an OData expression, not a display-name search shortcut. MaxPages
// and MaxItems bound only ListAll and NewPager; List always reads one page.
type ListOptions struct {
	Filter    string
	Select    []string
	Top       int
	SkipToken string
	Count     *bool
	MaxPages  int
	MaxItems  int
}

// NewPager constructs a lazy, bounded native list. It acquires no token. Only
// basic properties are populated by Graph; use GetById for individual settings.
func (s *Service) NewPager(options ListOptions) (*client.Pager[Team], error) {

	req, err := listRequest(options)
	if err != nil {
		return nil, err
	}
	return client.NewPager(s.scope, req, decodePage,
		client.PagingOptions{Style: client.LinkPaging, MaxPages: options.MaxPages, MaxItems: options.MaxItems, ExpectedStatus: http.StatusOK})
}

// ListPage is one server page. NextLink is opaque continuation metadata.
type ListPage struct {
	Items    []Team `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

func listRequest(options ListOptions) (client.Request, error) {
	if options.Top < 0 {
		return client.Request{}, client.ErrRequest
	}
	query := make(url.Values)
	for key, value := range map[string]string{"$filter": options.Filter, "$skiptoken": options.SkipToken} {
		if value != "" {
			query.Set(key, value)
		}
	}
	if len(options.Select) != 0 {
		for _, field := range options.Select {
			if strings.TrimSpace(field) == "" || strings.ContainsAny(field, ",\r\n") {
				return client.Request{}, client.ErrRequest
			}
		}
		query.Set("$select", strings.Join(options.Select, ","))
	}
	if options.Top != 0 {
		query.Set("$top", strconv.Itoa(options.Top))
	}
	if options.Count != nil {
		query.Set("$count", strconv.FormatBool(*options.Count))
	}
	req := request(http.MethodGet, "teams")
	req.Query = query
	return req, nil
}

func (s *Service) listPage(ctx context.Context, req client.Request) (*ListPage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var decodedResponse2 requestDecodedDecodePage
	response, err := s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).SetResult(&decodedResponse2).Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}
	page := decodedResponse2.Value
	if err != nil {
		return nil, response, err
	}
	return &ListPage{Items: page.Items, NextLink: page.Next}, response, nil
}

// List reads one page. Use NewPager or ListAll to follow continuations explicitly.
func (s *Service) List(ctx context.Context, options ListOptions) (*ListPage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req, err := listRequest(options)
	if err != nil {
		return nil, nil, err
	}
	return s.listPage(ctx, req)
}

// ListAll collects all native pages within the supplied bounds. On error its
// result retains partial items and the last response; it is not a complete list.
func (s *Service) ListAll(ctx context.Context, options ListOptions) (client.ListResult[Team], error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return client.ListResult[Team]{}, err
	}

	//nolint:contextcheck // Pager construction is local; Collect below receives the operation context.
	pager, err := s.NewPager(options)
	if err != nil {
		return client.ListResult[Team]{}, err
	}
	return pager.Collect(ctx)
}

func (s *Service) mode() (auth.Mode, error) {
	info, err := s.scope.Info()
	return info.Mode, err
}
