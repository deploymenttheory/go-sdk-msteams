package meetingbranding

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

// Create submits one POST and reads the resource back on an empty 201.
func (s *Service) Create(ctx context.Context, input CreateRequest) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, err := policyrp.Fields(input.Settings)
	if err != nil {
		return nil, nil, err
	}
	if err := policyrp.Identity(body, input.Identity, policy.Field[string]{}, input.Controls); err != nil {
		return nil, nil, err
	}
	return s.resource.Create(ctx, input.Identity, "New-CsTeamsMeetingBrandingPolicy", body, s.List, s.GetById)
}

// DeleteById sends one DELETE with bound Identity and optional string Force
// in its JSON body. It performs no GET or automatic mutation replay.
func (s *Service) DeleteById(ctx context.Context, id string, controls policy.Controls) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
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
