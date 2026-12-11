package teamsmedialoggingpolicy

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyfilter"
	"resty.dev/v3"
)

const resourceName = "TeamsMediaLoggingPolicy"
const getCommand = "Get-CsTeamsMediaLoggingPolicy"
const grantCommand = "Grant-CsTeamsMediaLoggingPolicy"

// Service uses the injected Teams ConfigAPI client and its forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. The backend must use the Teams ConfigAPI audience.
// The root client supplies its shared, identity-bound ConfigAPI backend.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

func path(id string) []string {

	p := []string{"Skype.Policy", "configurations", resourceName}
	if id != "" {
		p = append(p, "configuration", id)
	}
	return p
}

// GetById reads one explicit identity, escaped as one whole route segment.
func (s *Service) GetById(ctx context.Context, id string) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Opaque(id) {
		return nil, nil, ErrInput
	}
	var v Policy
	r, e := s.client.NewRequest(ctx).SetPathSegments(path(id)...).SetHeaders(configapi.CommandHeaders(getCommand)).SetResult((&v)).Get("")
	if e != nil {
		return nil, r, e
	}
	if v.RawFields == nil {
		return nil, r, client.ErrDecode
	}
	return &v, r, nil
}

// List reads a bare collection with a stable, case-insensitive Global-first partition.
func (s *Service) List(ctx context.Context) ([]Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var raw json.RawMessage
	r, e := s.client.NewRequest(ctx).SetPathSegments(path("")...).SetHeaders(configapi.CommandHeaders(getCommand)).SetResult((&raw)).Get("")
	if e != nil {
		return nil, r, e
	}
	var values []Policy
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, r, client.ErrDecode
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
	return values, r, nil
}

// ListFiltered applies local Identity/Tag wildcard selection. Whitespace selects
// the complete collection as in the mapped modern helper.
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if strings.TrimSpace(pattern) == "" {
		return s.List(ctx)
	}
	plain, e := policyfilter.Compile(pattern)
	if e != nil {
		return nil, nil, ErrInput
	}
	tagged, e := policyfilter.Compile("Tag:" + pattern)
	if e != nil {
		return nil, nil, ErrInput
	}
	values, r, e := s.List(ctx)
	if e != nil {
		return nil, r, e
	}
	out := make([]Policy, 0)
	for _, v := range values {
		match, e := plain.Match(ctx, v.Identity)
		if e != nil {
			return nil, r, e
		}
		if !match {
			match, e = tagged.Match(ctx, v.Identity)
			if e != nil {
				return nil, r, e
			}
		}
		if match {
			out = append(out, v)
		}
	}
	return out, r, nil
}
