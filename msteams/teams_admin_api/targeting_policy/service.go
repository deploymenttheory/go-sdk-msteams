package targetingpolicy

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

// Service binds the evidenced modern ConfigAPI policy resource to an injected
// backend. It never starts a PowerShell/TRPS fallback or assumes flight eligibility.
type Service struct{ client client.ServiceClient }

// NewService constructs local routing/discovery dependencies without I/O.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

func path(identity string) []string {

	p := []string{"Skype.Policy", "configurations", "TeamsTargetingPolicy"}
	if identity != "" {
		p = append(p, "configuration", identity)
	}
	return p
}

// GetById reads one explicit configuration identity, escaped as one segment.
func (s *Service) GetById(ctx context.Context, identity string) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Opaque(identity) {
		return nil, nil, ErrInput
	}
	var value Policy
	response, err := s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetHeaders(configapi.CommandHeaders(("Get-CsTeamsTargetingPolicy"))).SetResult((&value)).Get("")
	if err != nil {
		return nil, response, err
	}
	if value.RawFields == nil {
		return nil, response, client.ErrDecode
	}
	return &value, response, nil
}

// List reads the bare array and stably places Global first. No unevidenced
// pagination or server Filter query is added.
func (s *Service) List(ctx context.Context) ([]Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var raw json.RawMessage
	response, err := s.client.NewRequest(ctx).SetPathSegments(path("")...).SetHeaders(configapi.CommandHeaders(("Get-CsTeamsTargetingPolicy"))).SetResult((&raw)).Get("")
	if err != nil {
		return nil, response, err
	}
	var values []Policy
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, response, client.ErrDecode
	}
	slices.SortStableFunc(values, func(a, b Policy) int {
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

// UpdateById sends the evidenced sparse PUT and requires HTTP 204. It
// never substitutes PATCH, retries a mutation or fabricates default properties.
func (s *Service) UpdateById(ctx context.Context, identity string, input UpdateRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Opaque(identity) {
		return nil, ErrInput
	}
	body := struct {
		Identity string `json:"Identity"`
		UpdateRequest
	}{Identity: identity, UpdateRequest: input}
	return s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetHeaders(configapi.CommandHeaders(("Set-CsTeamsTargetingPolicy"))).SetBody(body).SetResult(nil).Put("")
}

// DeleteById sends one native Delete. The documented Global reset and
// assignment fallback are service behavior; no guessed reset body is constructed.
func (s *Service) DeleteById(ctx context.Context, identity string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Opaque(identity) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetHeaders(configapi.CommandHeaders(("Remove-CsTeamsTargetingPolicy"))).SetResult(nil).Delete("")
}
