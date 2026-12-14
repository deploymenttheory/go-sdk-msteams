package teamsenhancedencryptionpolicy

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyfilter"
	"resty.dev/v3"
)

const resourceName = "TeamsEnhancedEncryptionPolicy"
const getCommand = "Get-CsTeamsEnhancedEncryptionPolicy"
const newCommand = "New-CsTeamsEnhancedEncryptionPolicy"
const setCommand = "Set-CsTeamsEnhancedEncryptionPolicy"
const deleteCommand = "Remove-CsTeamsEnhancedEncryptionPolicy"
const grantCommand = "Grant-CsTeamsEnhancedEncryptionPolicy"

// Service uses the injected Teams ConfigAPI client and its forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. The backend must use the Teams ConfigAPI audience.
// The root client supplies its shared, identity-bound ConfigAPI backend.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

func validIdentity(v string) bool {

	return v != "" && v != "." && v != ".." && !strings.ContainsRune(v, '\\') && !strings.ContainsFunc(v, unicode.IsControl)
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

	if !validIdentity(id) {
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

// UpdateById sends one sparse PUT, without a preparatory read. Identity-only
// updates and empty strings are preserved; server omission semantics need qualification.
func (s *Service) UpdateById(ctx context.Context, id string, input UpdateRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validIdentity(id) {
		return nil, ErrInput
	}
	body := writeBody(id, input)
	return s.client.NewRequest(ctx).SetPathSegments(path(id)...).SetHeaders(configapi.CommandHeaders(setCommand)).SetBody(body).SetResult(nil).Put("")
}

// DeleteById sends a bodyless DELETE once and retains response metadata.
func (s *Service) DeleteById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validIdentity(id) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments(path(id)...).SetHeaders(configapi.CommandHeaders(deleteCommand)).SetResult(nil).Delete("")
}

// Create submits one POST and reads the resource back on an empty 201.
func (s *Service) Create(ctx context.Context, input CreateRequest) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validIdentity(input.Identity) {
		return nil, nil, ErrInput
	}
	body := writeBody(input.Identity, input.Settings)
	var value Policy
	r, e := s.client.NewRequest(ctx).SetPathSegments(path("")...).SetHeaders(configapi.CommandHeaders(newCommand)).SetBody(body).SetResult((&value)).Post("")
	if e != nil {
		return nil, r, e
	}
	if value.RawFields == nil {
		return response.ReadCreated(ctx, nil, r, nil, input.Identity, s.List, func(item Policy) string {
			return item.Identity
		}, s.GetById)
	}
	return &value, r, nil
}
