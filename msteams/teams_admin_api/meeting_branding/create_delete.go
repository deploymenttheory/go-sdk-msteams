package meetingbranding

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"github.com/go-resty/resty/v2"
)

// Create submits one sparse native POST. It does not fetch Global, copy service
// defaults, perform post-create read-back or equate HTTP acceptance with propagation.
func (s *Service) Create(ctx context.Context, input CreateRequest) (*Policy, *resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, nil, err
	}
	body, err := policyrp.Fields(input.Settings)
	if err != nil {
		return nil, nil, err
	}
	if err := policyrp.Identity(body, input.Identity, policy.Field[string]{}, input.Controls); err != nil {
		return nil, nil, err
	}
	return s.resource.Write(ctx, input.Identity, "New-CsTeamsMeetingBrandingPolicy", http.MethodPost, body)
}

// DeleteById sends one DELETE with bound Identity and optional string Force
// in its JSON body. It performs no GET or automatic mutation replay.
func (s *Service) DeleteById(ctx context.Context, id string, controls policy.Controls) (*resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	body, err := policyrp.Fields(struct{}{})
	if err != nil {
		return nil, err
	}
	if err := policyrp.Identity(body, id, policy.Field[string]{}, controls); err != nil {
		return nil, err
	}
	_, response, err := s.resource.Write(ctx, id, "Remove-CsTeamsMeetingBrandingPolicy", http.MethodDelete, body)
	return response, err
}
