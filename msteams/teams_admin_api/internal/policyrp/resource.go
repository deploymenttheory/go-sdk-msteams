// Package policyrp implements the compiled policy provider's direct ConfigAPI
// protocol. It never wraps the generated client's forest-discovery adapter.
package policyrp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyfilter"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policytransport"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

type Resource[T any] struct {
	scope    *client.Scope
	name     string
	identity func(*T) *string
}

func New[T any](scope *client.Scope, name string, identity func(*T) *string) *Resource[T] {
	scope = scope.Bind(client.TeamsAdmin)

	return &Resource[T]{scope: scope, name: name, identity: identity}
}

func (s *Resource[T]) Ready(ctx context.Context) error {
	if err := client.CheckContext(ctx); err != nil {
		return err
	}
	if s == nil || s.scope == nil || s.scope.Session() == nil {
		return client.ErrClosed
	}
	if s.scope.Backend() != client.TeamsAdmin {
		return client.ErrDestination
	}
	if s.identity == nil {
		return client.ErrRequest
	}
	switch s.name {
	case "TeamsAIPolicy", "TeamsBYODAndDesksPolicy", "TeamsWorkLocationDetectionPolicy", "TeamsVoiceApplicationsPolicy", "TeamsVdiPolicy", "TeamsVirtualAppointmentsPolicy", "TeamsUpgradeConfiguration", "TeamsTenantAbuseConfiguration", "TeamsUpdateManagementPolicy", "TeamsTemplatePermissionPolicy", "TeamsSipDevicesConfiguration", "TeamsShiftsPolicy", "TeamsSharedCallingRoutingPolicy", "TeamsPersonalAttendantPolicy", "TeamsRecordingRollOutPolicy", "TeamsNotificationAndFeedsPolicy", "TeamsMobilityPolicy", "TeamsMultiTenantOrganizationConfiguration", "TeamsGuestMeetingConfiguration", "TeamsMessagingConfiguration", "TeamsMeetingTemplateConfiguration", "TeamsFirstPartyMeetingTemplateConfiguration", "TeamsMeetingTemplatePermissionPolicy", "TeamsMeetingPolicy", "TeamsMeetingConfiguration", "TeamsMessagingPolicy", "ExternalAccessPolicy", "TeamsAcsFederationConfiguration", "TeamsExternalAccessConfiguration", "TeamsMeetingBrandingPolicy", "OnlineVoicemailPolicy", "OnlineVoicemailValidationConfiguration", "PrivacyConfiguration", "TeamsRecordingAndTranscriptionCustomMessage", "TeamsAppPermissionPolicy", "TeamsAppSetupPolicy", "TeamsAudioConferencingCustomPromptsConfiguration", "TeamsCallHoldPolicy", "TeamsCallingPolicy", "TeamsChannelsPolicy", "TeamsClientConfiguration", "CustomBannerText", "TeamsEducationAssignmentsAppPolicy", "TeamsEducationConfiguration", "TeamsEventsPolicy", "TeamsFeedbackPolicy", "TeamsFilesPolicy", "TeamsComplianceRecordingPolicy", "TeamsComplianceRecordingApplication", "TeamsRemoteLogCollectionConfiguration", "TeamsRemoteLogCollectionDevice":
	case "TenantConfiguration", "TeamsAppPolicyConfiguration":
	case "ConversationRole", "ConversationRolesSetting":
	case "TeamsMediaConnectivityPolicy":
	default:
		return client.ErrDestination
	}
	return nil
}

func ValidIdentity(identity string) bool { return identifier.Opaque(identity) }

func (s *Resource[T]) path(identity string) ([]string, error) {
	p := []string{"Skype.Policy", "configurations", s.name}
	if identity == "" {
		return p, nil
	}
	if !ValidIdentity(identity) {
		return nil, policy.ErrInput
	}
	p = append(p, "configuration")
	before, after, scoped := strings.Cut(identity, "/")
	if scoped {
		if before == "" || after == "" || before == "." || before == ".." || after == "." || after == ".." {
			return nil, policy.ErrInput
		}
		return append(p, before, after), nil
	}
	return append(p, identity), nil
}

func (s *Resource[T]) NewRequest(ctx context.Context) *client.RequestBuilder {
	return client.NewRequest(ctx, func(ctx context.Context, request client.Request, result any) (*resty.Response, error) {
		if err := s.Ready(ctx); err != nil {
			return nil, err
		}
		if len(request.Path) == 0 || request.Path[0] != "Skype.Policy" {
			identity := strings.Join(request.Path, "/")
			if request.URL != "" {
				identity = request.URL
			}
			if request.Method == http.MethodPost {
				identity = ""
			}
			path, err := s.path(identity)
			if err != nil {
				return nil, err
			}
			request.Path = path
			request.URL = ""
		}
		response, err := policytransport.New(s.scope).NewRequest(ctx).SetHeader("X-MS-CmdletName", request.Header.Get("X-MS-CmdletName")).SetPathSegments(request.Path...).SetQueryValues(request.Query).SetBody(request.Body).SetResult(result).Execute(request.Method, request.URL)
		if err == nil {
			if values, ok := result.(*[]*T); ok {
				s.sortGlobal(*values)
			}
		}
		return response, err
	})
}

func (s *Resource[T]) sortGlobal(values []*T) {
	global := func(v *T) bool {
		return v != nil && s.identity != nil && s.identity(v) != nil && *s.identity(v) == "Global"
	}
	slices.SortStableFunc(values, func(a, b *T) int {
		if global(a) == global(b) {
			return 0
		}
		if global(a) {
			return -1
		}
		return 1
	})
}

func Decode[T any](raw []byte) (*T, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	var value *T
	if json.Unmarshal(raw, &value) != nil {
		return nil, client.ErrDecode
	}
	return value, nil
}

func (s *Resource[T]) Get(ctx context.Context, identity, command string) (*T, *resty.Response, error) {
	if err := s.Ready(ctx); err != nil {
		return nil, nil, err
	}
	if !ValidIdentity(identity) {
		return nil, nil, policy.ErrInput
	}
	p, err := s.path(identity)
	if err != nil {
		return nil, nil, err
	}
	var decodedResult30 DecodeResult[T]

	r, err := s.NewRequest(ctx).SetHeader("X-MS-CmdletName",

		command).SetPathSegments(p...).SetResult(&decodedResult30).
		Get("")
	if err != nil {
		return nil, r, err
	}
	v := decodedResult30.Value

	return v, r, err
}

func (s *Resource[T]) List(ctx context.Context, command string) ([]*T, *resty.Response, error) {
	if err := s.Ready(ctx); err != nil {
		return nil, nil, err
	}
	p, err := s.path("")
	if err != nil {
		return nil, nil, err
	}
	r, err := s.NewRequest(ctx).SetHeader("X-MS-CmdletName", command).SetPathSegments(p...).Get("")
	if err != nil {
		return nil, r, err
	}
	var values []*T
	if len(bytes.TrimSpace(r.Bytes())) > 0 && json.Unmarshal(r.Bytes(), &values) != nil {
		return nil, r, client.ErrDecode
	}
	global := func(v *T) bool {
		if v == nil || s.identity == nil {
			return false
		}
		id := s.identity(v)
		return id != nil && *id == "Global"
	}
	slices.SortStableFunc(values, func(a, b *T) int {
		left, right := global(a), global(b)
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

func (s *Resource[T]) ListFiltered(ctx context.Context, pattern, command string) ([]*T, *resty.Response, error) {
	if err := s.Ready(ctx); err != nil {
		return nil, nil, err
	}
	if pattern == "" {
		return s.List(ctx, command)
	}
	plain, err := policyfilter.Compile(pattern)
	if err != nil {
		return nil, nil, policy.ErrInput
	}
	tagged, err := policyfilter.Compile("Tag:" + pattern)
	if err != nil {
		return nil, nil, policy.ErrInput
	}
	items, r, err := s.List(ctx, command)
	if err != nil {
		return nil, r, err
	}
	if items == nil {
		return nil, r, nil
	}
	values := make([]*T, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		id := s.identity(item)
		if id == nil {
			continue
		}
		match, err := plain.Match(ctx, *id)
		if err != nil {
			return nil, r, err
		}
		if !match {
			match, err = tagged.Match(ctx, *id)
		}
		if err != nil {
			return nil, r, err
		}
		if match {
			values = append(values, item)
		}
	}
	return values, r, nil
}

func Fields(value any) (map[string]json.RawMessage, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, policy.ErrInput
	}
	var body map[string]json.RawMessage
	if json.Unmarshal(raw, &body) != nil || body == nil {
		return nil, policy.ErrInput
	}
	return body, nil
}

func Identity(body map[string]json.RawMessage, identity string, override policy.Field[string], controls policy.Controls) error {
	if !ValidIdentity(identity) {
		return policy.ErrInput
	}
	var value any = identity
	if override.IsSet() {
		if override.IsNull() {
			value = nil
		} else {
			value, _ = override.Value()
		}
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return policy.ErrInput
	}
	body["Identity"] = raw
	if controls.Force != nil {
		force := "False"
		if *controls.Force {
			force = "True"
		}
		body["Force"], err = json.Marshal(force)
		if err != nil {
			return policy.ErrInput
		}
	}
	return nil
}

func (s *Resource[T]) Write(ctx context.Context, identity, command, method string, body map[string]json.RawMessage) (*T, *resty.Response, error) {
	if err := s.Ready(ctx); err != nil {
		return nil, nil, err
	}
	if !ValidIdentity(identity) {
		return nil, nil, policy.ErrInput
	}
	var p []string
	var err error
	if method == http.MethodPost {
		p, err = s.path("")
	} else {
		p, err = s.path(identity)
	}
	if err != nil {
		return nil, nil, err
	}
	var decodedResult31 DecodeResult[T]

	r, err := s.NewRequest(ctx).SetHeader("X-MS-CmdletName",

		command).SetPathSegments(p...).SetBody(body).SetResult(&decodedResult31).
		Execute(method, "")
	if err != nil {
		return nil, r, err
	}
	v := decodedResult31.Value

	return v, r, err
}
