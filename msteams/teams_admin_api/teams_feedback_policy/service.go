package teamsfeedbackpolicy

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"github.com/go-resty/resty/v2"
)

const resourceName = "TeamsFeedbackPolicy"
const getCommand = "Get-CsTeamsFeedbackPolicy"
const newCommand = "New-CsTeamsFeedbackPolicy"
const setCommand = "Set-CsTeamsFeedbackPolicy"
const deleteCommand = "Remove-CsTeamsFeedbackPolicy"
const grantCommand = "Grant-CsTeamsFeedbackPolicy"

// Service combines compiled CRUD and the exported modern Grant transport.
// Both adapters share the same injected Teams scope and authentication session.
type Service struct {
	resource *policyrp.Resource[Policy]
	modern   client.Client
}

// NewService constructs both scope-bound adapters without authentication or HTTP.
// backend is the collection's shared generated ConfigAPI transport.
func NewService(scope *client.Scope, backend client.Client) *Service {
	return &Service{resource: policyrp.New(scope, resourceName, func(v *Policy) *string { return v.Identity }), modern: configapi.New(backend)}
}
func (s *Service) ready(ctx context.Context) error {
	if s == nil {
		if e := client.CheckContext(ctx); e != nil {
			return e
		}
		return client.ErrClosed
	}
	return s.resource.Ready(ctx)
}

// GetById reads one compiled policy with an explicit full identity.
func (s *Service) GetById(ctx context.Context, id string) (*Policy, *resty.Response, error) {
	if e := s.ready(ctx); e != nil {
		return nil, nil, e
	}
	return s.resource.Get(ctx, id, getCommand)
}

// List reads a bare collection and places exact Global identities first.
func (s *Service) List(ctx context.Context) ([]*Policy, *resty.Response, error) {
	if e := s.ready(ctx); e != nil {
		return nil, nil, e
	}
	return s.resource.List(ctx, getCommand)
}

// ListFiltered applies compiled Identity/Tag wildcards; whitespace stays literal.
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]*Policy, *resty.Response, error) {
	if e := s.ready(ctx); e != nil {
		return nil, nil, e
	}
	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.resource.ListFiltered(ctx, pattern, getCommand)
}

// Create submits one compiled POST without an implicit Global read.
func (s *Service) Create(ctx context.Context, id string, input CreateRequest) (*Policy, *resty.Response, error) {
	if e := s.ready(ctx); e != nil {
		return nil, nil, e
	}
	body, e := policyrp.Fields(input.Settings)
	if e != nil {
		return nil, nil, e
	}
	if e := policyrp.Identity(body, id, policy.Field[string]{}, input.Controls); e != nil {
		return nil, nil, e
	}
	return s.resource.Write(ctx, id, newCommand, http.MethodPost, body)
}

// UpdateById sends one sparse PATCH and returns the server resource.
// Omitted settings stay unchanged; Force alone is not a setting.
func (s *Service) UpdateById(ctx context.Context, id string, input UpdateRequest) (*Policy, *resty.Response, error) {
	if e := s.ready(ctx); e != nil {
		return nil, nil, e
	}
	body, e := policyrp.Fields(input.Settings)
	if e != nil {
		return nil, nil, e
	}
	if len(body) == 0 {
		return nil, nil, ErrInput
	}
	if e := policyrp.Identity(body, id, policy.Field[string]{}, input.Controls); e != nil {
		return nil, nil, e
	}
	return s.resource.Write(ctx, id, setCommand, http.MethodPatch, body)
}

// DeleteById sends the compiled Identity/optional Force JSON body once.
func (s *Service) DeleteById(ctx context.Context, id string, controls policy.Controls) (*Policy, *resty.Response, error) {
	if e := s.ready(ctx); e != nil {
		return nil, nil, e
	}
	body, e := policyrp.Fields(struct{}{})
	if e != nil {
		return nil, nil, e
	}
	if e := policyrp.Identity(body, id, policy.Field[string]{}, controls); e != nil {
		return nil, nil, e
	}
	return s.resource.Write(ctx, id, deleteCommand, http.MethodDelete, body)
}
