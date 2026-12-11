package teamseducationassignmentsapppolicy

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

// Service binds education assignments app policy operations to the direct compiled protocol.
type Service struct {
	resource *policyrp.Resource[Policy]
}

// NewService constructs a service without discovery, credentials or network I/O.
func NewService(scope *client.Scope) *Service {
	return &Service{resource: policyrp.New(scope, "TeamsEducationAssignmentsAppPolicy", func(v *Policy) *string { return v.Identity })}
}

// GetById reads the supplied identity, including an explicitly selected Global.
func (s *Service) GetById(ctx context.Context, id string) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(id) {
		return nil, nil, ErrInput
	}
	var result *Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Get-CsTeamsEducationAssignmentsAppPolicy").SetResult(&result).Get(id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// List returns the bare collection with exact Global identities first.
func (s *Service) List(ctx context.Context) ([]*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var result []*Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Get-CsTeamsEducationAssignmentsAppPolicy").SetResult(&result).Get("")
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// ListFiltered applies the pinned local Identity/Tag wildcard selection.
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.resource.ListFiltered(ctx, pattern, "Get-CsTeamsEducationAssignmentsAppPolicy")
}

// UpdateById sends only bound settings, without an implicit preparation read.
func (s *Service) UpdateById(ctx context.Context, id string, input UpdateRequest) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	fields, err := fields(input.Settings)
	if err != nil {
		return nil, nil, err
	}
	if len(fields) == 0 {
		return nil, nil, ErrInput
	}
	if err := policyrp.Identity(fields, id, policy.Field[string]{}, input.Controls); err != nil {
		return nil, nil, err
	}
	var result *Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Set-CsTeamsEducationAssignmentsAppPolicy").SetBody(fields).SetResult(&result).Execute(http.MethodPatch, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}
