package channelmember

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

var (
	ErrUnexpectedStatus = client.ErrUnexpectedStatus
)

// Service manages native conversationMember resources, in a channel, independently of backing
// team/group membership. Construction is local and acquires no credentials.
type Service struct{ scope *client.Scope }

// NewService binds the resource to the root client's Graph session.
func NewService(scope *client.Scope) *Service {
	scope = scope.Bind(client.Graph)

	return &Service{scope: scope}
}

func memberRequest(method, teamID, channelID string, memberID MembershipID) (client.Request, error) {
	if !identifier.UUID(teamID) || strings.TrimSpace(channelID) == "" || channelID == "." || channelID == ".." || strings.ContainsRune(channelID, '\\') || strings.ContainsFunc(channelID, unicode.IsControl) {
		return client.Request{}, client.ErrRequest
	}
	path := []string{"beta", "teams", teamID, "channels", channelID, "members"}
	if memberID != "" {
		id := string(memberID)
		if strings.TrimSpace(id) == "" || id == "." || id == ".." || strings.ContainsRune(id, '\\') || strings.ContainsFunc(id, unicode.IsControl) {
			return client.Request{}, client.ErrRequest
		}
		path = append(path, id)
	}
	req := client.Request{Method: method, Path: path, Header: http.Header{"Accept": {"application/json"}}}
	return req, nil
}

func validRoles(roles *[]Role) bool {
	return roles == nil || *roles != nil && (len(*roles) == 0 || len(*roles) == 1 && (*roles)[0] == Owner)
}

func (s *Service) resource(ctx context.Context, req client.Request, expected int) (*Member, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var value Member
	response, err := s.scope.NewRequest(ctx).
		SetPathSegments(req.
			Path...).SetQueryValues(req.
		Query).SetHeaders(req.
		Header).SetBody(req.Body).SetResult(&value).
		Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}

	return &value, response, nil
}

// Create adds an AAD conversation member once. Nil Roles selects an explicit
// empty ordinary-member role list; Owner is the only writable qualifier. Graph
// enforces private/shared-channel eligibility and team membership prerequisites.
// An explicit TenantID is preserved for external membership, without a directory
// lookup or an assumption that the user belongs to the host tenant. HTTP 201 is
// a resource result, never an asynchronous handle.
func (s *Service) Create(ctx context.Context, teamID, channelID string, value CreateRequest) (*Member, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req, err := memberRequest(http.MethodPost, teamID, channelID, "")
	if err != nil {
		return nil, nil, err
	}
	if !identifier.UUID(string(value.UserID)) || !validRoles(value.Roles) || value.TenantID != nil && !identifier.UUID(*value.TenantID) {
		return nil, nil, client.ErrRequest
	}
	environment, err := s.scope.Environment()
	if err != nil {
		return nil, nil, err
	}
	if value.Roles == nil {
		roles := []Role{}
		value.Roles = &roles
	}
	req.Body = struct {
		TenantID *string `json:"tenantId,omitempty"`
		Type     string  `json:"@odata.type"`
		Roles    *[]Role `json:"roles,omitempty"`
		User     string  `json:"user@odata.bind"`
	}{TenantID: value.TenantID, Type: "#microsoft.graph.aadUserConversationMember", Roles: value.Roles,
		User: environment.Endpoints.Graph + "/beta/users('" + string(value.UserID) + "')"}
	result, receipt, err := s.resource(ctx, req, http.StatusCreated)
	return wire.ReadCreatedFromList(ctx, result, receipt, err,
		func(ctx context.Context) ([]Member, error) {
			list, err := s.ListAll(ctx, teamID, channelID, ListOptions{}, client.PagingOptions{})
			return list.Items, err
		},
		func(member Member) string {
			if member.UserID == nil || !strings.EqualFold(string(*member.UserID), string(value.UserID)) || (value.TenantID != nil &&
				(member.TenantID == nil || !strings.EqualFold(*member.TenantID, *value.TenantID))) {
				return ""
			}
			return string(member.ID)
		},
		func(ctx context.Context, id string) (*Member, *resty.Response, error) {
			return s.GetById(ctx, teamID, channelID, MembershipID(id))
		},
	)
}

// GetById reads the native opaque membership identity. It neither accepts a
// directory-user selector nor decodes or synthesizes a membership ID.
func (s *Service) GetById(ctx context.Context, teamID, channelID string, id MembershipID) (*Member, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if id == "" {
		return nil, nil, client.ErrRequest
	}
	req, err := memberRequest(http.MethodGet, teamID, channelID, id)
	if err != nil {
		return nil, nil, err
	}
	return s.resource(ctx, req, http.StatusOK)
}

// UpdateById patches roles and returns the updated member. Omitted roles remain
// omitted; explicit [] demotes, ["owner"] promotes. Null, guest, member and
// unknown write qualifiers are rejected locally. Graph enforces guest promotion
// restrictions and the caller's authority; no pre-read or deletion is hidden.
func (s *Service) UpdateById(ctx context.Context, teamID, channelID string, id MembershipID, value UpdateRequest) (*Member, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if id == "" || !validRoles(value.Roles) {
		return nil, nil, client.ErrRequest
	}
	req, err := memberRequest(http.MethodPatch, teamID, channelID, id)
	if err != nil {
		return nil, nil, err
	}
	req.Body = value
	return s.resource(ctx, req, http.StatusOK)
}

// DeleteById removes only the addressed conversation membership. It never
// deletes a directory user, team, backing group or group relationship directly.
func (s *Service) DeleteById(ctx context.Context, teamID, channelID string, id MembershipID) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if id == "" {
		return nil, client.ErrRequest
	}
	req, err := memberRequest(http.MethodDelete, teamID, channelID, id)
	if err != nil {
		return nil, err
	}
	response, err := s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).Execute(req.Method, req.URL)

	return response, err
}

// PromoteOwner updates the member's role without changing its identity.
func (s *Service) PromoteOwner(ctx context.Context, teamID, channelID string, id MembershipID) (*Member, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	roles := []Role{Owner}
	return s.UpdateById(ctx, teamID, channelID, id, UpdateRequest{Roles: &roles})
}

// DemoteOwner retains membership and explicitly removes the owner qualifier.
func (s *Service) DemoteOwner(ctx context.Context, teamID, channelID string, id MembershipID) (*Member, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	roles := []Role{}
	return s.UpdateById(ctx, teamID, channelID, id, UpdateRequest{Roles: &roles})
}

// ListOptions selects the documented members collection query parameters.
// Zero Top accepts the server default of 100; the documented maximum is 999.
type ListOptions struct {
	Filter string
	Select []string
	Top    int
}

// ListPage is one native collection page. NextLink is opaque, untrusted metadata;
// returning it does not follow it or establish that the collection is complete.
type ListPage struct {
	Items     []Member
	NextLink  string
	RawFields map[string]json.RawMessage
}

func listRequest(teamID, channelID string, options ListOptions) (client.Request, error) {
	req, err := memberRequest(http.MethodGet, teamID, channelID, "")
	if err != nil {
		return client.Request{}, err
	}
	if options.Top < 0 || options.Top > 999 {
		return client.Request{}, client.ErrRequest
	}
	query := make(url.Values)
	if options.Filter != "" {
		query.Set("$filter", options.Filter)
	}
	if options.Top != 0 {
		query.Set("$top", strconv.Itoa(options.Top))
	}
	if len(options.Select) != 0 {
		for _, field := range options.Select {
			if strings.TrimSpace(field) == "" || strings.ContainsAny(field, ",\r\n") {
				return client.Request{}, client.ErrRequest
			}
		}
		query.Set("$select", strings.Join(options.Select, ","))
	}
	req.Query = query
	return req, nil
}

// List reads one page, retaining the next link without following it. It does
// not join backing-group owners or project PowerShell channel-user records.
func (s *Service) List(ctx context.Context, teamID, channelID string, options ListOptions) (*ListPage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req, err := listRequest(teamID, channelID, options)
	if err != nil {
		return nil, nil, err
	}
	page, response, err := client.GetGraphPage[Member](ctx, s.scope, req)
	if err != nil {
		return nil, response, err
	}
	return &ListPage{Items: page.Items, NextLink: page.Next, RawFields: page.RawFields}, response, nil
}

// NewPager builds a lazy bounded traversal without credentials or HTTP. Style
// must be zero or LinkPaging and Parameter empty; only MaxPages/MaxItems apply.
// The shared pager validates every opaque next-link origin before acquisition.
func (s *Service) NewPager(teamID, channelID string, options ListOptions, limits client.PagingOptions) (*client.Pager[Member], error) {

	req, err := listRequest(teamID, channelID, options)
	if err != nil {
		return nil, err
	}
	if limits.Style != 0 && limits.Style != client.LinkPaging || limits.Parameter != "" || limits.ExpectedStatus != 0 && limits.ExpectedStatus != http.StatusOK {
		return nil, client.ErrPagination
	}
	limits.Style = client.LinkPaging
	limits.ExpectedStatus = http.StatusOK
	return client.NewGraphPager[Member](s.scope, req, limits)
}

// ListAll explicitly collects native pages. On failure or a traversal bound its
// partial items and last response remain available, with a non-nil error.
func (s *Service) ListAll(ctx context.Context, teamID, channelID string, options ListOptions, limits client.PagingOptions) (client.ListResult[Member], error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return client.ListResult[Member]{}, err
	}

	pager, err := s.NewPager(teamID, channelID, options, limits)
	if err != nil {
		return client.ListResult[Member]{}, err
	}
	return pager.Collect(ctx)
}
