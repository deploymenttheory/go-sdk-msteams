package recordingmessages

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

const getCommand = "Get-CsTeamsRecordingAndTranscriptionCustomMessage"
const newCommand = "New-CsTeamsRecordingAndTranscriptionCustomMessage"
const setCommand = "Set-CsTeamsRecordingAndTranscriptionCustomMessage"
const removeCommand = "Remove-CsTeamsRecordingAndTranscriptionCustomMessage"

// Service manages the direct compiled recording-message resource.
type Service struct{ resource *policyrp.Resource[Message] }

// NewService constructs a service without credentials, discovery or network I/O.
func NewService(scope *client.Scope) *Service {
	return &Service{resource: policyrp.New(scope, "TeamsRecordingAndTranscriptionCustomMessage", func(v *Message) *string { return v.Identity })}
}

// GetById reads an explicit full identity without normalizing it to an Id.
func (s *Service) GetById(ctx context.Context, identity string) (*Message, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(identity) {
		return nil, nil, ErrInput
	}
	var result *Message
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", getCommand).SetResult(&result).Get(identity)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// List returns the bare collection, with exact Global identities first.
func (s *Service) List(ctx context.Context) ([]*Message, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var result []*Message
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", getCommand).SetResult(&result).Get("")
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// ListFiltered applies local Identity/Tag wildcard matching; empty is invalid.
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]*Message, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.resource.ListFiltered(ctx, pattern, getCommand)
}

// Create submits one POST using the caller-selected full identity, for example Global/name.
func (s *Service) Create(ctx context.Context, identity string, input CreateRequest) (*Message, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, err := fields(input.Settings)
	if err != nil {
		return nil, nil, err
	}
	if err := put(body, "Identity", identity); err != nil {
		return nil, nil, err
	}
	if strings.Contains(identity, "/") {
		if err := put(body, "Id", strings.Split(identity, "/")[1]); err != nil {
			return nil, nil, err
		}
	}
	if err := force(body, input.Controls); err != nil {
		return nil, nil, err
	}
	var result *Message
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", newCommand).SetBody(body).SetResult(&result).Execute(http.MethodPost, identity)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// DeleteById sends the bound Identity and optional Force body.
func (s *Service) DeleteById(ctx context.Context, identity string, controls policy.Controls) (*Message, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.remove(ctx, identity, "Identity", identity, controls)
}

func (s *Service) remove(ctx context.Context, identity, key, value string, controls policy.Controls) (*Message, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body := map[string]json.RawMessage{}
	if err := put(body, key, value); err != nil {
		return nil, nil, err
	}
	if err := force(body, controls); err != nil {
		return nil, nil, err
	}
	var result *Message
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", removeCommand).SetBody(body).SetResult(&result).Execute(http.MethodDelete, identity)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// UpdateById sends one sparse PATCH using the supplied full identity.
func (s *Service) UpdateById(ctx context.Context, identity string, input UpdateRequest) (*Message, *resty.Response, error) {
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
	if err := put(body, "Identity", identity); err != nil {
		return nil, nil, err
	}
	if err := force(body, input.Controls); err != nil {
		return nil, nil, err
	}
	var result *Message
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", setCommand).SetBody(body).SetResult(&result).Execute(http.MethodPatch, identity)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}
