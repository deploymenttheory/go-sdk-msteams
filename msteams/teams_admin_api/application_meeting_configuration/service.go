package applicationmeetingconfiguration

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

type Service struct{ client client.ServiceClient }

// NewService constructs local discovery/routing dependencies without I/O.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

func path(identity string) []string {

	p := []string{"Skype.Policy", "configurations", "ApplicationMeetingConfiguration"}
	if identity != "" {
		p = append(p, "configuration", identity)
	}
	return p
}

// GetById reads one explicit configuration, escaping the identity as one
// segment. The documented Global-only contract is not an invented local enum.
func (s *Service) GetById(ctx context.Context, identity string) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Opaque(identity) {
		return nil, nil, ErrInput
	}
	var value Configuration
	response, err := s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetHeaders(configapi.CommandHeaders(("Get-CsApplicationMeetingConfiguration"))).SetResult((&value)).Get("")
	if err != nil {
		return nil, response, err
	}
	if value.RawFields == nil {
		return nil, response, client.ErrDecode
	}
	return &value, response, nil
}

// List reads the bare array, retaining stable Global-first ordering. The pinned
// command has no pagination/nextLink contract or server Filter parameter.
func (s *Service) List(ctx context.Context) ([]Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var raw json.RawMessage
	response, err := s.client.NewRequest(ctx).SetPathSegments(path("")...).SetHeaders(configapi.CommandHeaders(("Get-CsApplicationMeetingConfiguration"))).SetResult((&raw)).Get("")
	if err != nil {
		return nil, response, err
	}
	var values []Configuration
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, response, client.ErrDecode
	}
	slices.SortStableFunc(values, func(a, b Configuration) int {
		left, right := strings.EqualFold(a.Identity, "Global"), strings.EqualFold(b.Identity, "Global")
		if left == right {
			return 0
		}
		if left {
			return -1
		}
		return 1
	})
	return values, response, nil
}

// UpdateById sends one sparse PUT including Identity, requiring HTTP 204.
// It never substitutes PATCH, replays a mutation or inserts setting defaults.
func (s *Service) UpdateById(ctx context.Context, identity string, input UpdateRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Opaque(identity) {
		return nil, ErrInput
	}
	body := map[string]any{"Identity": identity}
	if input.AppIDs != nil {
		encoded, err := input.AppIDs.MarshalJSON()
		if err != nil {
			return nil, err
		}
		body["AllowRemoveParticipantAppIds"] = json.RawMessage(encoded)
	}
	return s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetHeaders(configapi.CommandHeaders(("Set-CsApplicationMeetingConfiguration"))).SetBody(body).SetResult(nil).Put("")
}
