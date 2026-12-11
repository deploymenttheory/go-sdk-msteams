package onlinevoicemailvalidationconfiguration

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

// Service uses the direct compiled policy protocol, without generated discovery.
type Service struct {
	resource *policyrp.Resource[Configuration]
}

// NewService binds the direct compiled protocol to an injected Teams scope without I/O.
func NewService(scope *client.Scope) *Service {
	return &Service{resource: policyrp.New(scope, "OnlineVoicemailValidationConfiguration", func(v *Configuration) *string { return v.Identity })}
}

// GetById reads one explicit identity; it does not silently select Global.
func (s *Service) GetById(ctx context.Context, id string) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(id) {
		return nil, nil, ErrInput
	}
	var result *Configuration
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Get-CsOnlineVoicemailValidationConfiguration").SetResult(&result).Get(id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// List reads one bare collection, with exact Global identities first. A successful
// empty/null response remains nil; no collection or continuation is fabricated.
func (s *Service) List(ctx context.Context) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var result []*Configuration
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Get-CsOnlineVoicemailValidationConfiguration").SetResult(&result).Get("")
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// ListFiltered applies the pinned local Identity/Tag wildcard selection.
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.resource.ListFiltered(ctx, pattern, "Get-CsOnlineVoicemailValidationConfiguration")
}

// UpdateById performs one native sparse PATCH, without a preceding read.
// At least one family setting must be bound; Force alone is not a setting.
func (s *Service) UpdateById(ctx context.Context, id string, input UpdateRequest) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if err := input.Validate(); err != nil {
		return nil, nil, err
	}
	body, err := policyrp.Fields(input.Settings)
	if err != nil {
		return nil, nil, err
	}
	if len(body) == 0 {
		return nil, nil, ErrInput
	}
	if err := policyrp.Identity(body, id, policy.Field[string]{}, input.Controls); err != nil {
		return nil, nil, err
	}
	var result *Configuration
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Set-CsOnlineVoicemailValidationConfiguration").SetBody(body).SetResult(&result).Execute(http.MethodPatch, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}
