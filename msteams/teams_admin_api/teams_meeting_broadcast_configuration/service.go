package teamsmeetingbroadcastconfiguration

import (
	"context"
	"encoding/json"
	"net/url"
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

	p := []string{"Skype.Policy", "configurations", "TeamsMeetingBroadcastConfiguration"}
	if identity != "" {
		p = append(p, "configuration", identity)
	}
	return p
}

// query applies the pinned Get-CsConfigurationModern pipeline step: the
// ExposeSDNConfigurationJsonBlob switch appends ?ExposeSDNConfigurationJsonBlob=true
// and nothing is sent when the switch is not present.
func query(options ReadOptions) url.Values {
	if !options.ExposeSDNConfigurationJsonBlob {
		return nil
	}
	return url.Values{"ExposeSDNConfigurationJsonBlob": {"true"}}
}

// GetById reads one explicit configuration, escaping the identity as one
// segment. The documented Global-only contract is not an invented local enum.
func (s *Service) GetById(ctx context.Context, identity string, options ReadOptions) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Opaque(identity) {
		return nil, nil, ErrInput
	}
	var value Configuration
	response, err := s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetQueryValues(query(options)).SetHeaders(configapi.CommandHeaders(("Get-CsTeamsMeetingBroadcastConfiguration"))).SetResult((&value)).Get("")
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
func (s *Service) List(ctx context.Context, options ReadOptions) ([]Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var raw json.RawMessage
	response, err := s.client.NewRequest(ctx).SetPathSegments(path("")...).SetQueryValues(query(options)).SetHeaders(configapi.CommandHeaders(("Get-CsTeamsMeetingBroadcastConfiguration"))).SetResult((&raw)).Get("")
	if err != nil {
		return nil, response, err
	}
	var values []Configuration
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, response, client.ErrDecode
	}
	slices.SortStableFunc(values, func(a, b Configuration) int {
		left, right := a.Identity != nil && strings.EqualFold(*a.Identity, "Global"), b.Identity != nil && strings.EqualFold(*b.Identity, "Global")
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
// SdnApiToken is sent only when bound and is never logged by the transport.
func (s *Service) UpdateById(ctx context.Context, identity string, input UpdateRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Opaque(identity) {
		return nil, ErrInput
	}
	body := map[string]any{"Identity": identity}
	if input.AllowSdnProviderForBroadcastMeeting != nil {
		body["AllowSdnProviderForBroadcastMeeting"] = *input.AllowSdnProviderForBroadcastMeeting
	}
	for name, value := range map[string]*string{
		"SupportURL":              input.SupportURL,
		"SdnProviderName":         input.SdnProviderName,
		"SdnLicenseId":            input.SdnLicenseID,
		"SdnApiTemplateUrl":       input.SdnAPITemplateURL,
		"SdnApiToken":             input.SdnAPIToken,
		"SdnRuntimeConfiguration": input.SdnRuntimeConfiguration,
	} {
		if value != nil {
			body[name] = *value
		}
	}
	return s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetHeaders(configapi.CommandHeaders(("Set-CsTeamsMeetingBroadcastConfiguration"))).SetBody(body).SetResult(nil).Put("")
}
