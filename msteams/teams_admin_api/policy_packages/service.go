package policypackages

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"resty.dev/v3"
)

// Service binds package operations to one identity-bound session. The documented
// application-mode restriction is checked before discovery or credentials. Unknown
// documentation profiles remain unqualified rather than inheriting a support claim.
type Service struct{ client *packageClient }

// NewService binds the scope and the service collection's shared ConfigAPI client.
func NewService(scope *client.Scope, backend client.Client) *Service {
	return &Service{client: &packageClient{scope: scope.Bind(client.TeamsAdmin), backend: configapi.New(client.Ensure(backend))}}
}

func packagePath(parts ...string) []string {
	return append([]string{"Teams.VerticalPackaging", "package"}, parts...)
}
func (s *Service) List(ctx context.Context) ([]*Package, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var result packageList
	r, err := s.client.NewRequest(ctx).SetPathSegments(packagePath()...).SetHeaders(configapi.CommandHeaders("Get-CsPolicyPackage")).SetResult(&result).Get("")
	if err != nil {
		return nil, r, err
	}
	return result.values, r, nil
}
func (s *Service) GetById(ctx context.Context, name string) (*Package, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(name) {
		return nil, nil, ErrInput
	}
	var result Package
	r, err := s.client.NewRequest(ctx).SetPathSegments(packagePath(name)...).SetHeaders(configapi.CommandHeaders("Get-CsPolicyPackage")).SetResult(&result).Get("")
	if err != nil {
		return nil, r, err
	}
	return &result, r, nil
}

// GetForUser reads the package assigned directly to a user.
func (s *Service) GetForUser(ctx context.Context, identity string) (*Package, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	if !validUser(identity) {
		return nil, nil, ErrInput
	}
	var result Package
	r, err := s.client.NewRequest(ctx).SetPathSegments(packagePath("assigned")...).SetHeaders(configapi.CommandHeaders("Get-CsUserPolicyPackage")).SetHeader("user", identity).SetResult(&result).Get("")
	if err != nil {
		return nil, r, err
	}
	return &result, r, nil
}

// RecommendationsForUser reads the server's package recommendations for a user.
func (s *Service) RecommendationsForUser(ctx context.Context, identity string) ([]*Package, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	if !validUser(identity) {
		return nil, nil, ErrInput
	}
	var result packageList
	r, err := s.client.NewRequest(ctx).SetPathSegments(packagePath()...).SetHeaders(configapi.CommandHeaders("Get-CsUserPolicyPackageRecommendation")).SetHeader("user", identity).SetResult(&result).Get("")
	if err != nil {
		return nil, r, err
	}
	return result.values, r, nil
}

func validUser(identity string) bool {
	return strings.TrimSpace(identity) != "" && !strings.ContainsFunc(identity, unicode.IsControl)
}

func (s *Service) customWrite(ctx context.Context, method, command string, input CustomPackageRequest) (*MessageResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if input.Name == nil || *input.Name == "" || input.Policies == nil {
		return nil, nil, ErrInput
	}
	body, err := json.Marshal(input)
	if err != nil {
		return nil, nil, ErrInput
	}
	var result packageReceipt[MessageResult]
	r, err := s.client.NewRequest(ctx).SetPathSegments(packagePath("custompackage")...).SetHeaders(configapi.CommandHeaders(command)).SetBody(json.RawMessage(body)).SetResult(&result).Execute(method, "")
	return result.value, r, err
}
func (s *Service) Create(ctx context.Context, input CustomPackageRequest) (*MessageResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	result, receipt, err := s.customWrite(ctx, http.MethodPost, "New-CsCustomPolicyPackage", input)
	return wire.ReadCreatedWith(ctx, result, receipt, err, func(ctx context.Context) (*MessageResult, error) {
		saved, _, err := s.GetById(ctx, *input.Name)
		if err != nil {
			return nil, err
		}
		if saved == nil || saved.Name == nil || !strings.EqualFold(*saved.Name, *input.Name) {
			return nil, client.ErrDecode
		}
		return &MessageResult{Package: saved, RawFields: saved.RawFields}, nil
	})
}

// UpdateById uses collection PUT with PackageName in the body, preserving complete
// list/empty/omission semantics instead of fabricating a sparse PATCH endpoint.
func (s *Service) UpdateById(ctx context.Context, id string, input CustomPackageRequest) (*MessageResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	input.Name = &id
	return s.customWrite(ctx, http.MethodPut, "Update-CsCustomPolicyPackage", input)
}
func (s *Service) DeleteById(ctx context.Context, name string) (*MessageResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(name) {
		return nil, nil, ErrInput
	}
	var result packageReceipt[MessageResult]
	r, err := s.client.NewRequest(ctx).SetPathSegments(packagePath("custompackage", name)...).SetHeaders(configapi.CommandHeaders("Remove-CsCustomPolicyPackage")).SetResult(&result).Delete("")
	return result.value, r, err
}
func (s *Service) assignment(ctx context.Context, command string, path []string, input any) (*AssignmentResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, err := json.Marshal(input)
	if err != nil {
		return nil, nil, ErrInput
	}
	var result packageReceipt[AssignmentResult]
	r, err := s.client.NewRequest(ctx).SetPathSegments(path...).SetHeaders(configapi.CommandHeaders(command)).SetBody(json.RawMessage(body)).SetResult(&result).Post("")
	return result.value, r, err
}
func (s *Service) AssignGroup(ctx context.Context, input GroupAssignmentRequest) (*AssignmentResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if input.GroupID == "" {
		return nil, nil, ErrInput
	}
	// The exported custom wrapper always binds an empty ranking list when no
	// rankings are provided. Preserve that default without dropping rank zero.
	if input.Rankings == nil {
		input.Rankings = []PolicyRanking{}
	}
	return s.assignment(ctx, "Grant-CsGroupPolicyPackageAssignment", packagePath("group"), input)
}

// AssignUsers invokes the synchronous route and retains per-user/policy failures
// even on a successful HTTP status. It does not infer success from message text.
func (s *Service) AssignUsers(ctx context.Context, input UserAssignmentRequest) (*AssignmentResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if input.UserIDs == nil {
		return nil, nil, ErrInput
	}
	return s.assignment(ctx, "Grant-CsUserPolicyPackage", packagePath("batch"), input)
}
func (s *Service) SubmitBatch(ctx context.Context, input UserAssignmentRequest) (*AssignmentResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if input.UserIDs == nil {
		return nil, nil, ErrInput
	}
	return s.assignment(ctx, "New-CsBatchPolicyPackageAssignmentOperation", packagePath("operation", "batchpackage"), input)
}
