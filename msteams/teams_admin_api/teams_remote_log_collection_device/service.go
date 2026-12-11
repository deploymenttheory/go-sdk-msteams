package teamsremotelogcollectiondevice

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

const (
	getCommand    = "Get-CsTeamsRemoteLogCollectionDevice"
	newCommand    = "New-CsTeamsRemoteLogCollectionDevice"
	setCommand    = "Set-CsTeamsRemoteLogCollectionDevice"
	removeCommand = "Remove-CsTeamsRemoteLogCollectionDevice"
)

// Service manages the compiled TeamsRemoteLogCollectionDevice resource.
type Service struct{ resource *policyrp.Resource[Device] }

// NewService constructs a service without credentials, discovery or network I/O.
func NewService(scope *client.Scope) *Service {
	return &Service{resource: policyrp.New(scope, "TeamsRemoteLogCollectionDevice", func(v *Device) *string { return v.Identity })}
}

func (s *Service) GetById(ctx context.Context, identity string) (*Device, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(identity) {
		return nil, nil, ErrInput
	}
	var result *Device
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", getCommand).SetResult(&result).Get(identity)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}
func (s *Service) List(ctx context.Context) ([]*Device, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var result []*Device
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", getCommand).SetResult(&result).Get("")
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]*Device, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.resource.ListFiltered(ctx, pattern, getCommand)
}

// UpdateById sends selected settings in one PATCH using the full backend identity.
func (s *Service) UpdateById(ctx context.Context, id string, input UpdateRequest) (*Device, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, err := fields(input.Settings)
	if err != nil {
		return nil, nil, err
	}
	if len(body) == 0 {
		return nil, nil, ErrInput
	}
	if err := policyrp.Identity(body, id, policy.Field[string]{}, input.Controls); err != nil {
		return nil, nil, err
	}
	var result *Device
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", setCommand).SetBody(body).SetResult(&result).Execute(http.MethodPatch, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// Create sends the caller's initial settings in one POST.
func (s *Service) Create(ctx context.Context, id string, input CreateRequest) (*Device, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !input.complete() {
		return nil, nil, ErrInput
	}
	body, err := fields(input.Settings)
	if err != nil {
		return nil, nil, err
	}
	if err := policyrp.Identity(body, id, policy.Field[string]{}, input.Controls); err != nil {
		return nil, nil, err
	}
	var result *Device
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "New-CsTeamsRemoteLogCollectionDevice").SetBody(body).SetResult(&result).Execute(http.MethodPost, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// DeleteById deletes the explicitly identified resource once.
func (s *Service) DeleteById(ctx context.Context, id string, controls policy.Controls) (*Device, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, err := policyrp.Fields(struct{}{})
	if err != nil {
		return nil, nil, err
	}
	if err := policyrp.Identity(body, id, policy.Field[string]{}, controls); err != nil {
		return nil, nil, err
	}
	var result *Device
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", removeCommand).SetBody(body).SetResult(&result).Execute(http.MethodDelete, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}
