// Package tenantidentity reads tenant and directory identity data exposed by the
// Teams admin backend: the extended tenant record (Get-CsTenant), voice
// application group search (Find-CsGroup), hosting provider and tenant
// licensing configurations, and the support-only directory reads
// (Get-CsAadTenant/User, Get-CsCloudTenant/User). It also carries the
// licensing-impacting Remove-CsUserLicenseGracePeriod request.
package tenantidentity

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyfilter"
	"resty.dev/v3"
)

const (
	hostingProvider      = "HostingProvider"
	tenantLicensing      = "TenantLicensingConfiguration"
	hostingProviderCmd   = "Get-CsHostingProvider"
	tenantLicensingCmd   = "Get-CsTenantLicensingConfiguration"
	gracePeriodRemoveCmd = "Remove-CsUserLicenseGracePeriod"
)

// Service composes the bound ConfigAPI backend with lazy forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. Pass the backend bound to ConfigAPI's audience.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

func validSegment(value string) bool {

	return identifier.Text(value) && value != "." && value != ".." && !strings.ContainsRune(value, '\\')
}

func (s *Service) getObject(ctx context.Context, command string, path []string, query url.Values) (*DirectoryObject, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var value DirectoryObject
	response, err := s.client.NewRequest(ctx).SetPathSegments(path...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders(command)).SetResult((&value)).Get("")
	if err != nil {
		return nil, response, err
	}
	if value.RawFields == nil {
		return nil, response, client.ErrDecode
	}
	return &value, response, nil
}

// SearchGroups is Find-CsGroup: GET Teams.VoiceApps/groups. The response
// Diagnostics array is not returned (the module writes it to its diagnostic
// stream). A missing/null/wrong-type Groups property is an empty result; a
// null generated root returns nil with the response. IDs follow the source
// public GUID projection while original properties remain in RawFields.
func (s *Service) SearchGroups(ctx context.Context, request GroupSearchRequest) ([]*Group, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if request.SearchQuery == "" || request.MaxResults != nil && *request.MaxResults > 1<<31-1 {
		return nil, nil, ErrInput
	}
	query := url.Values{"SearchQuery": {request.SearchQuery}}
	if request.MaxResults != nil {
		query.Set("MaxResults", strconv.FormatUint(uint64(*request.MaxResults), 10))
	}
	if request.ExactMatchOnly != nil {
		query.Set("ExactMatchOnly", dotnetBool(*request.ExactMatchOnly))
	}
	if request.MailEnabledOnly != nil {
		query.Set("MailEnabledOnly", dotnetBool(*request.MailEnabledOnly))
	}
	var decodedResponse10 requestDecodedGroupNode
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{"Teams.VoiceApps", "groups"}...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders(("Find-CsGroup_Find"))).SetResult(&decodedResponse10).Get("")
	if err != nil {
		return nil, response, err
	}
	fields := decodedResponse10.Value
	if err != nil || fields == nil {
		return nil, response, err
	}
	var envelope struct {
		Groups []*Group `json:"Groups"`
	}
	if raw := bytes.TrimSpace(fields["Groups"]); len(raw) > 0 && raw[0] == '[' {
		if json.Unmarshal(raw, &envelope.Groups) != nil {
			return nil, response, client.ErrDecode
		}
	}
	groups := make([]*Group, 0, len(envelope.Groups))
	for _, group := range envelope.Groups {
		if group == nil {
			return nil, response, client.ErrDecode
		}
		groups = append(groups, group)
	}
	return groups, response, nil
}

func dotnetBool(value bool) string {
	if value {
		return "True"
	}
	return "False"
}

// GetTenant reads the source-default Modern Get-CsTenant route with the Extended
// property set. It returns the native wire view. Public CLR projection and
// legacy/flight-selected transport remain separate qualification boundaries.
// Filter, Identity and ResultSize are not parameters of the Modern helper.
func (s *Service) GetTenant(ctx context.Context) (*Tenant, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var value Tenant
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{"Teams.Tenant", "tenants"}...).SetQueryValues(url.Values{"defaultpropertyset": {"Extended"}}).SetHeaders(configapi.CommandHeaders(("Get-CsTenantObou_Get"))).SetResult((&value)).Get("")
	if err != nil {
		return nil, response, err
	}
	if value.RawFields == nil {
		return nil, response, client.ErrDecode
	}
	return &value, response, nil
}

// GetOnlineDirectoryTenant is Get-CsOnlineDirectoryTenant. The pinned module
// dispatches it to Invoke-CsDeprecatedError, so it always fails locally with
// ErrOnlineDirectoryTenantDeprecated and performs no I/O.
func (s *Service) GetOnlineDirectoryTenant(ctx context.Context) error {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return err
	}

	return ErrOnlineDirectoryTenantDeprecated
}

// GetAadTenant is Get-CsAadTenant (support-only): GET Teams.Tenant/AadTenant.
func (s *Service) GetAadTenant(ctx context.Context) (*DirectoryObject, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getObject(ctx, "Get-CsAadTenant", []string{"Teams.Tenant", "AadTenant"}, nil)
}

// GetAadUser is Get-CsAadUser (support-only): GET Teams.User/AadUser/{identity}.
func (s *Service) GetAadUser(ctx context.Context, identity string) (*DirectoryObject, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validSegment(identity) {
		return nil, nil, ErrInput
	}
	return s.getObject(ctx, "Get-CsAadUser", []string{"Teams.User", "AadUser", identity}, nil)
}

// GetCloudTenant is Get-CsCloudTenant (support-only): GET
// Teams.InternalSupport/GetAADTenantData.
func (s *Service) GetCloudTenant(ctx context.Context) (*DirectoryObject, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getObject(ctx, "Get-CsCloudTenant", []string{"Teams.InternalSupport", "GetAADTenantData"}, nil)
}

// GetCloudUser is Get-CsCloudUser (support-only): GET
// Teams.InternalSupport/GetAADUserData?userId=.
func (s *Service) GetCloudUser(ctx context.Context, userID string) (*DirectoryObject, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Text(userID) {
		return nil, nil, ErrInput
	}
	return s.getObject(ctx, "Get-CsCloudUser", []string{"Teams.InternalSupport", "GetAADUserData"}, url.Values{"userId": {userID}})
}

func configurationPath(kind, identity string) []string {
	p := []string{"Skype.Policy", "configurations", kind}
	if identity != "" {
		p = append(p, "configuration", identity)
	}
	return p
}

func (s *Service) getConfiguration(ctx context.Context, kind, command, identity string) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validSegment(identity) {
		return nil, nil, ErrInput
	}
	var value Configuration
	response, err := s.client.NewRequest(ctx).SetPathSegments(configurationPath(kind, identity)...).SetHeaders(configapi.CommandHeaders(command)).SetResult((&value)).Get("")
	if err != nil {
		return nil, response, err
	}
	if value.RawFields == nil {
		return nil, response, client.ErrDecode
	}
	return &value, response, nil
}

func isGlobal(value *Configuration) bool {
	return value.Identity != nil && strings.EqualFold(*value.Identity, "Global")
}

func (s *Service) listConfigurations(ctx context.Context, kind, command string) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var raw json.RawMessage
	response, err := s.client.NewRequest(ctx).SetPathSegments(configurationPath(kind, "")...).SetHeaders(configapi.CommandHeaders(command)).SetResult((&raw)).Get("")
	if err != nil {
		return nil, response, err
	}
	var values []*Configuration
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, response, client.ErrDecode
	}
	for _, value := range values {
		if value == nil {
			return nil, response, client.ErrDecode
		}
	}
	slices.SortStableFunc(values, func(a, b *Configuration) int {
		left, right := isGlobal(a), isGlobal(b)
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

// listFiltered applies the module's local Identity or Tag:Identity wildcard
// match to the full list. Blank input selects the full list.
func (s *Service) listFiltered(ctx context.Context, kind, command, pattern string) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if strings.TrimSpace(pattern) == "" {
		return s.listConfigurations(ctx, kind, command)
	}
	plain, err := policyfilter.Compile(pattern)
	if err != nil {
		return nil, nil, ErrInput
	}
	tagged, err := policyfilter.Compile("Tag:" + pattern)
	if err != nil {
		return nil, nil, ErrInput
	}
	items, response, err := s.listConfigurations(ctx, kind, command)
	if err != nil {
		return nil, response, err
	}
	filtered := make([]*Configuration, 0)
	for _, item := range items {
		identity := ""
		if item.Identity != nil {
			identity = *item.Identity
		}
		match, err := plain.Match(ctx, identity)
		if err == nil && !match {
			match, err = tagged.Match(ctx, identity)
		}
		if err != nil {
			return nil, response, err
		}
		if match {
			filtered = append(filtered, item)
		}
	}
	return filtered, response, nil
}

// ListHostingProviders is Get-CsHostingProvider without parameters, ordered
// Global first. The LocalStore switch has no service behaviour.
func (s *Service) ListHostingProviders(ctx context.Context) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.listConfigurations(ctx, hostingProvider, hostingProviderCmd)
}

// ListHostingProvidersFiltered is Get-CsHostingProvider -Filter.
func (s *Service) ListHostingProvidersFiltered(ctx context.Context, pattern string) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.listFiltered(ctx, hostingProvider, hostingProviderCmd, pattern)
}

// GetHostingProviderById is Get-CsHostingProvider -Identity.
func (s *Service) GetHostingProviderById(ctx context.Context, identity string) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getConfiguration(ctx, hostingProvider, hostingProviderCmd, identity)
}

// ListTenantLicensingConfigurations is Get-CsTenantLicensingConfiguration
// without parameters, ordered Global first.
func (s *Service) ListTenantLicensingConfigurations(ctx context.Context) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.listConfigurations(ctx, tenantLicensing, tenantLicensingCmd)
}

// ListTenantLicensingConfigurationsFiltered is
// Get-CsTenantLicensingConfiguration -Filter.
func (s *Service) ListTenantLicensingConfigurationsFiltered(ctx context.Context, pattern string) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.listFiltered(ctx, tenantLicensing, tenantLicensingCmd, pattern)
}

// GetTenantLicensingConfigurationById is
// Get-CsTenantLicensingConfiguration -Identity.
func (s *Service) GetTenantLicensingConfigurationById(ctx context.Context, identity string) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getConfiguration(ctx, tenantLicensing, tenantLicensingCmd, identity)
}

// RemoveUserLicenseGracePeriod is Remove-CsUserLicenseGracePeriod: PATCH
// Teams.User/users/{identity}/AssignedPlans, requiring HTTP 204. It ends a
// user's license grace period immediately and is never replayed. This changes
// licensing state; the SDK's acceptance suite does not call it.
func (s *Service) RemoveUserLicenseGracePeriod(ctx context.Context, identity string, request GracePeriodRemoval) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validSegment(identity) || (request.Action != nil && strings.ContainsFunc(*request.Action, unicode.IsControl)) {
		return nil, ErrInput
	}
	body := map[string]any{}
	if request.Capabilities != nil {
		body["capabilities"] = slices.Clone(request.Capabilities)
	}
	if request.Action != nil {
		body["action"] = *request.Action
	}
	return s.client.NewRequest(ctx).SetPathSegments([]string{"Teams.User", "users", identity, "AssignedPlans"}...).SetHeaders(configapi.CommandHeaders(gracePeriodRemoveCmd)).SetBody(body).SetResult(nil).Patch("")
}
