// Package mainlineattendants manages the Teams mainline attendant: its
// appointment booking and question and answer flows, spam detection
// templates, and the supported languages and voices reported in the voice
// apps tenant information.
package mainlineattendants

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

const (
	root               = "Teams.VoiceApps"
	flows              = "mainline-attendant-flow"
	appointmentBooking = "appointment-booking"
	questionAnswer     = "question-answer"
	spamTemplate       = "spam-detection-template"
	// maxDescription is the module's spam detection template description limit.
	maxDescription = 500
)

// Service composes the bound ConfigAPI backend with lazy forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. Pass the backend bound to ConfigAPI's audience.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

func decodeList[T any](raw []byte, name string) ([]*T, error) {

	var values []*T
	if err := client.DecodeProperty(raw, name, &values); err != nil || values == nil {
		return nil, client.ErrDecode
	}
	for _, value := range values {
		if value == nil {
			return nil, client.ErrDecode
		}
	}
	return values, nil
}

func decodeOne[T any](raw []byte, name string) (*T, error) {
	var value T
	if err := client.DecodeProperty(raw, name, &value); err != nil {
		return nil, err
	}
	return &value, nil
}

func (o *ListOptions) query(values url.Values) url.Values {
	if o == nil {
		return values
	}
	if values == nil {
		values = url.Values{}
	}
	if o.First != nil {
		values.Set("First", strconv.FormatInt(int64(*o.First), 10))
	}
	if o.Skip != nil {
		values.Set("Skip", strconv.FormatInt(int64(*o.Skip), 10))
	}
	if o.NameFilter != nil {
		values.Set("NameFilter", *o.NameFilter)
	}
	if o.SortBy != nil {
		values.Set("SortBy", *o.SortBy)
	}
	if o.Descending {
		values.Set("Descending", "True")
	}
	return values
}

func (o *ListOptions) valid() bool {
	return o == nil || (o.First == nil || *o.First >= 0) && (o.Skip == nil || *o.Skip >= 0)
}

// GetTenantInformation reads the mainline attendant tenant information: the
// default language, voice and time zone and the supported languages and
// voices (Get-CsMainlineAttendantTenantInformation,
// Get-CsMainlineAttendantSupportedLanguages and
// Get-CsMainlineAttendantSupportedVoices all read this one response).
func (s *Service) GetTenantInformation(ctx context.Context) (*TenantInformation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	decodedResult0 := decodeOneResult[TenantInformation]{Argument1: "MainlineAttendantTenantInformation"}

	response, err := s.client.NewRequest(
		ctx).SetPathSegments([]string{root,
		"information",
	}...).SetHeaders(configapi.CommandHeaders("Get-CsMainlineAttendantTenantInformation")).SetResult(&decodedResult0).
		Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult0.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// ListFlows reads mainline attendant flows of every type (Get-CsMainlineAttendantFlow).
func (s *Service) ListFlows(ctx context.Context, options *FlowListOptions) ([]*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var query url.Values
	if options != nil {
		if !options.valid() || options.Type != nil && !identifier.Text(*options.Type) ||
			options.RelatedConfigurationID != nil && !identifier.Text(*options.RelatedConfigurationID) {
			return nil, nil, ErrInput
		}
		query = url.Values{}
		if options.Type != nil {
			query.Set("type", *options.Type)
		}
		if options.RelatedConfigurationID != nil {
			query.Set("relatedConfigurationId", *options.RelatedConfigurationID)
		}
		query = options.query(query)
	}
	decodedResult1 := decodeListResult[Flow]{Argument1: "MainlineAttendantFlowResponses"}

	response, err := s.client.NewRequest(
		ctx).SetPathSegments([]string{root,
		flows}...,
	).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Get-CsMainlineAttendantFlow")).SetResult(&decodedResult1).
		Get("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResult1.Value

	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}

// GetFlowById reads one flow of any type (Get-CsMainlineAttendantFlow -Identity).
func (s *Service) GetFlowById(ctx context.Context, id string) (*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getFlow(ctx, []string{root, flows, id}, id, "Get-CsMainlineAttendantFlow")
}

func (s *Service) getFlow(ctx context.Context, segments []string, id, command string) (*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(id) {
		return nil, nil, ErrInput
	}
	decodedResult2 := decodeOneResult[Flow]{Argument1: "MainlineAttendantFlowResponse"}

	response, err := s.client.NewRequest(
		ctx).SetPathSegments(segments...).SetHeaders(
		configapi.CommandHeaders(command)).SetResult(&decodedResult2).
		Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult2.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

func (s *Service) listFlows(ctx context.Context, kind string, options *ListOptions, command string) ([]*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !options.valid() {
		return nil, nil, ErrInput
	}
	decodedResult3 := decodeListResult[Flow]{Argument1: "MainlineAttendantFlowResponses"}

	response, err := s.client.NewRequest(
		ctx).SetPathSegments([]string{root,
		flows, kind,
	}...).SetQueryValues(options.query(nil)).SetHeaders(configapi.CommandHeaders(command)).SetResult(&decodedResult3).
		Get("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResult3.Value

	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}

func (s *Service) writeFlow(ctx context.Context, method string, segments []string, body map[string]any, command, property string, statuses ...int) (*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	decodedResult0 := decodeOneResult[Flow]{Argument1: property}

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments(segments...).SetHeaders(configapi.
		CommandHeaders(command)).SetBody(body).SetResult(&decodedResult0).
		Execute(method, "")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult0.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

func (s *Service) remove(ctx context.Context, kind, id, command string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Segment(id) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments([]string{root, flows, kind, id}...).SetHeaders(configapi.CommandHeaders(command)).Delete("")
}

func related(values []RelatedConfiguration) []map[string]any {
	out := make([]map[string]any, 0, len(values))
	for _, value := range values {
		out = append(out, value.wire())
	}
	return out
}

func validAPIDefinitions(value *string) bool {
	return value == nil || json.Valid([]byte(*value))
}

func setOptional(body map[string]any, name string, value any) {
	switch v := value.(type) {
	case *string:
		if v != nil {
			body[name] = *v
		}
	case *bool:
		if v != nil {
			body[name] = *v
		}
	case *CallerAuthenticationMethod:
		if v != nil {
			body[name] = int32(*v)
		}
	case *APIAuthenticationType:
		if v != nil {
			body[name] = int32(*v)
		}
	}
}

// ListAppointmentBookingFlows reads appointment booking flows
// (Get-CsMainlineAttendantAppointmentBookingFlow).
func (s *Service) ListAppointmentBookingFlows(ctx context.Context, options *ListOptions) ([]*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.listFlows(ctx, appointmentBooking, options, "Get-CsMainlineAttendantAppointmentBookingFlow")
}

// GetAppointmentBookingFlowById reads one appointment booking flow.
func (s *Service) GetAppointmentBookingFlowById(ctx context.Context, id string) (*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getFlow(ctx, []string{root, flows, appointmentBooking, id}, id, "Get-CsMainlineAttendantAppointmentBookingFlow")
}

// CreateAppointmentBookingFlow creates an appointment booking flow
// (New-CsMainlineAttendantAppointmentBookingFlow). It is never replayed
// automatically; reconcile a lost response by listing for the name.
func (s *Service) CreateAppointmentBookingFlow(ctx context.Context, request CreateAppointmentBookingFlowRequest) (*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Text(request.Name) || !identifier.Text(request.Description) || !validAPIDefinitions(request.APIDefinitions) {
		return nil, nil, ErrInput
	}
	body := map[string]any{"Name": request.Name, "Description": request.Description}
	setOptional(body, "CallerAuthenticationMethod", request.CallerAuthenticationMethod)
	setOptional(body, "ApiAuthenticationType", request.APIAuthenticationType)
	setOptional(body, "ApiDefinitions", request.APIDefinitions)
	setOptional(body, "AppointmentBookingPlatform", request.AppointmentBookingPlatform)
	setOptional(body, "BookingLink", request.BookingLink)
	value, receipt, err := s.writeFlow(ctx, http.MethodPost, []string{root, flows, appointmentBooking}, body,
		"New-CsMainlineAttendantAppointmentBookingFlow", "MainlineAttendantAppointmentBookingFlow", http.StatusCreated, http.StatusOK)
	return wire.ReadCreatedFromList(ctx, value, receipt, err,
		func(ctx context.Context) ([]*Flow, error) {
			items, _, err := s.ListAppointmentBookingFlows(ctx, nil)
			return items, err
		},
		func(item *Flow) string {
			if item == nil {
				return ""
			}
			return wire.NamedID(request.Name, item.Name, item.Identity)
		}, s.GetAppointmentBookingFlowById,
	)
}

// UpdateAppointmentBookingFlowById replaces an appointment booking flow
// (Set-CsMainlineAttendantAppointmentBookingFlow).
func (s *Service) UpdateAppointmentBookingFlowById(ctx context.Context, id string, request UpdateAppointmentBookingFlowRequest) (*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(id) || !validAPIDefinitions(request.APIDefinitions) {
		return nil, nil, ErrInput
	}
	body := map[string]any{"Type": FlowTypeAppointmentBooking}
	setOptional(body, "Name", request.Name)
	if request.RelatedConfigurationIDs != nil {
		body["RelatedConfigurationIds"] = related(request.RelatedConfigurationIDs)
	}
	setOptional(body, "Description", request.Description)
	setOptional(body, "CallerAuthenticationMethod", request.CallerAuthenticationMethod)
	setOptional(body, "ApiAuthenticationType", request.APIAuthenticationType)
	setOptional(body, "ApiDefinitions", request.APIDefinitions)
	setOptional(body, "AppointmentBookingPlatform", request.AppointmentBookingPlatform)
	setOptional(body, "BookingLink", request.BookingLink)
	return s.writeFlow(ctx, http.MethodPut, []string{root, flows, appointmentBooking, id}, body,
		"Set-CsMainlineAttendantAppointmentBookingFlow", "MainlineAttendantAppointmentBookingFlow", http.StatusOK)
}

// DeleteAppointmentBookingFlowById removes an appointment booking flow
// (Remove-CsMainlineAttendantAppointmentBookingFlow).
func (s *Service) DeleteAppointmentBookingFlowById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.remove(ctx, appointmentBooking, id, "Remove-CsMainlineAttendantAppointmentBookingFlow")
}

// EncodeKnowledgeBase serializes knowledge base content into the text the
// service accepts, as the module's ReadKnowledgeBaseContent does. At least one
// file or URL is required; file names must not contain path separators.
func EncodeKnowledgeBase(value KnowledgeBase) (string, error) {
	if len(value.Files) == 0 && len(value.URLs) == 0 {
		return "", ErrInput
	}
	type file struct {
		Name        string `json:"file_name"`
		Content     string `json:"file_content"`
		Extension   string `json:"file_extension"`
		Description string `json:"file_description"`
	}
	type link struct {
		URL         string `json:"url_link"`
		Description string `json:"url_description"`
	}
	content := struct {
		Files []file `json:"file_descriptions"`
		URLs  []link `json:"url_descriptions"`
	}{Files: []file{}, URLs: []link{}}
	for _, item := range value.Files {
		if !identifier.Segment(item.Name) || len(item.Content) == 0 || strings.ContainsFunc(item.Description, unicode.IsControl) {
			return "", ErrInput
		}
		content.Files = append(content.Files, file{Name: item.Name, Content: base64.StdEncoding.EncodeToString(item.Content),
			Extension: path.Ext(item.Name), Description: item.Description})
	}
	for _, item := range value.URLs {
		if !identifier.Text(item.URL) || strings.ContainsFunc(item.Description, unicode.IsControl) {
			return "", ErrInput
		}
		content.URLs = append(content.URLs, link(item))
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return "", ErrInput
	}
	return string(raw), nil
}

// ListQuestionAnswerFlows reads question and answer flows
// (Get-CsMainlineAttendantQuestionAnswerFlow).
func (s *Service) ListQuestionAnswerFlows(ctx context.Context, options *ListOptions) ([]*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.listFlows(ctx, questionAnswer, options, "Get-CsMainlineAttendantQuestionAnswerFlow")
}

// GetQuestionAnswerFlowById reads one question and answer flow.
func (s *Service) GetQuestionAnswerFlowById(ctx context.Context, id string) (*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getFlow(ctx, []string{root, flows, questionAnswer, id}, id, "Get-CsMainlineAttendantQuestionAnswerFlow")
}

// CreateQuestionAnswerFlow creates a question and answer flow
// (New-CsMainlineAttendantQuestionAnswerFlow). The service indexes the
// knowledge base asynchronously. It is never replayed automatically.
func (s *Service) CreateQuestionAnswerFlow(ctx context.Context, request CreateQuestionAnswerFlowRequest) (*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Text(request.Name) || !identifier.Text(request.Description) {
		return nil, nil, ErrInput
	}
	knowledgeBase, err := EncodeKnowledgeBase(request.KnowledgeBase)
	if err != nil {
		return nil, nil, err
	}
	body := map[string]any{"Name": request.Name, "Description": request.Description, "KnowledgeBase": knowledgeBase}
	setOptional(body, "ApiAuthenticationType", request.APIAuthenticationType)
	value, receipt, err := s.writeFlow(ctx, http.MethodPost, []string{root, flows, questionAnswer}, body,
		"New-CsMainlineAttendantQuestionAnswerFlow", "MainlineAttendantQuestionAnswerFlow", http.StatusCreated, http.StatusOK)
	return wire.ReadCreatedFromList(ctx, value, receipt, err,
		func(ctx context.Context) ([]*Flow, error) {
			items, _, err := s.ListQuestionAnswerFlows(ctx, nil)
			return items, err
		},
		func(item *Flow) string {
			if item == nil {
				return ""
			}
			return wire.NamedID(request.Name, item.Name, item.Identity)
		}, s.GetQuestionAnswerFlowById,
	)
}

// UpdateQuestionAnswerFlowById replaces a question and answer flow
// (Set-CsMainlineAttendantQuestionAnswerFlow).
func (s *Service) UpdateQuestionAnswerFlowById(ctx context.Context, id string, request UpdateQuestionAnswerFlowRequest) (*Flow, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(id) {
		return nil, nil, ErrInput
	}
	body := map[string]any{"Type": FlowTypeQuestionAnswer}
	setOptional(body, "Name", request.Name)
	if request.RelatedConfigurationIDs != nil {
		body["RelatedConfigurationIds"] = related(request.RelatedConfigurationIDs)
	}
	setOptional(body, "Description", request.Description)
	setOptional(body, "ApiAuthenticationType", request.APIAuthenticationType)
	setOptional(body, "KnowledgeBase", request.KnowledgeBase)
	return s.writeFlow(ctx, http.MethodPut, []string{root, flows, questionAnswer, id}, body,
		"Set-CsMainlineAttendantQuestionAnswerFlow", "MainlineAttendantQuestionAnswerFlow", http.StatusOK)
}

// DeleteQuestionAnswerFlowById removes a question and answer flow
// (Remove-CsMainlineAttendantQuestionAnswerFlow).
func (s *Service) DeleteQuestionAnswerFlowById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.remove(ctx, questionAnswer, id, "Remove-CsMainlineAttendantQuestionAnswerFlow")
}

// ListSpamDetectionTemplates reads spam detection templates
// (Get-CsMainlineAttendantSpamDetectionTemplate).
func (s *Service) ListSpamDetectionTemplates(ctx context.Context, options *ListOptions) ([]*SpamDetectionTemplate, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !options.valid() {
		return nil, nil, ErrInput
	}
	decodedResult4 := decodeListResult[SpamDetectionTemplate]{
		Argument1: "SpamDetectionTemplates"}

	response, err := s.client.NewRequest(
		ctx).SetPathSegments([]string{root,
		flows, spamTemplate,
	}...,
	).SetQueryValues(options.query(nil)).SetHeaders(configapi.CommandHeaders("Get-CsMainlineAttendantSpamDetectionTemplate")).SetResult(&decodedResult4).
		Get("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResult4.Value

	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}

// GetSpamDetectionTemplateById reads one spam detection template.
func (s *Service) GetSpamDetectionTemplateById(ctx context.Context, id string) (*SpamDetectionTemplate, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(id) {
		return nil, nil, ErrInput
	}
	decodedResult5 := decodeOneResult[SpamDetectionTemplate]{
		Argument1: "SpamDetectionTemplate"}

	response, err := s.client.NewRequest(
		ctx).SetPathSegments([]string{root,
		flows, spamTemplate,

		id}...).SetHeaders(configapi.CommandHeaders("Get-CsMainlineAttendantSpamDetectionTemplate")).SetResult(&decodedResult5).
		Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult5.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

func validDescription(value string) bool {
	return !strings.ContainsFunc(value, unicode.IsControl) && utf8.RuneCountInString(value) <= maxDescription
}

func spamBody(body map[string]any, target *CallTarget, inclusion, exclusion []string) bool {
	if target != nil {
		body["CallTarget"] = target.wire()
	}
	for name, scope := range map[string][]string{"InclusionScope": inclusion, "ExclusionScope": exclusion} {
		if scope == nil {
			continue
		}
		for _, item := range scope {
			if !identifier.Text(item) {
				return false
			}
		}
		body[name] = scope
	}
	return true
}

func (s *Service) writeTemplate(ctx context.Context, method string, segments []string, body map[string]any, command string, statuses ...int) (*SpamDetectionTemplate, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	decodedResult1 := decodeOneResult[SpamDetectionTemplate]{Argument1: "SpamDetectionTemplate"}

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments(segments...).SetHeaders(configapi.
		CommandHeaders(command)).SetBody(body).SetResult(&decodedResult1).
		Execute(method, "")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult1.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// CreateSpamDetectionTemplate creates a spam detection template
// (New-CsMainlineAttendantSpamDetectionTemplate). The description is required
// and limited to 500 characters, as in the module. It is never replayed
// automatically; reconcile a lost response by listing for the name.
func (s *Service) CreateSpamDetectionTemplate(ctx context.Context, request CreateSpamDetectionTemplateRequest) (*SpamDetectionTemplate, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Text(request.Name) || !identifier.Text(request.Description) || !validDescription(request.Description) {
		return nil, nil, ErrInput
	}
	enabled, action := true, SpamActionDisconnectCall
	if request.EnableSpamDetection != nil {
		enabled = *request.EnableSpamDetection
	}
	if request.Action != nil {
		action = *request.Action
	}
	if !identifier.Text(action) {
		return nil, nil, ErrInput
	}
	body := map[string]any{"Name": request.Name, "Description": request.Description, "EnableSpamDetection": enabled, "Action": action}
	if !spamBody(body, request.CallTarget, request.InclusionScope, request.ExclusionScope) {
		return nil, nil, ErrInput
	}
	value, receipt, err := s.writeTemplate(ctx, http.MethodPost, []string{root, flows, spamTemplate}, body,
		"New-CsMainlineAttendantSpamDetectionTemplate", http.StatusCreated, http.StatusOK)
	return wire.ReadCreatedFromList(ctx, value, receipt, err,
		func(ctx context.Context) ([]*SpamDetectionTemplate, error) {
			items, _, err := s.ListSpamDetectionTemplates(ctx, nil)
			return items, err
		},
		func(item *SpamDetectionTemplate) string {
			if item == nil {
				return ""
			}
			return wire.NamedID(request.Name, item.Name, item.Identity)
		}, s.GetSpamDetectionTemplateById,
	)
}

// UpdateSpamDetectionTemplateById replaces a spam detection template
// (Set-CsMainlineAttendantSpamDetectionTemplate).
func (s *Service) UpdateSpamDetectionTemplateById(ctx context.Context, id string, request UpdateSpamDetectionTemplateRequest) (*SpamDetectionTemplate, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(id) || request.Description != nil && !validDescription(*request.Description) {
		return nil, nil, ErrInput
	}
	body := map[string]any{}
	setOptional(body, "Name", request.Name)
	setOptional(body, "Description", request.Description)
	setOptional(body, "EnableSpamDetection", request.EnableSpamDetection)
	setOptional(body, "Action", request.Action)
	if request.RelatedConfigurationIDs != nil {
		body["RelatedConfigurationIds"] = related(request.RelatedConfigurationIDs)
	}
	if !spamBody(body, request.CallTarget, request.InclusionScope, request.ExclusionScope) {
		return nil, nil, ErrInput
	}
	return s.writeTemplate(ctx, http.MethodPut, []string{root, flows, spamTemplate, id}, body,
		"Set-CsMainlineAttendantSpamDetectionTemplate", http.StatusOK)
}

// DeleteSpamDetectionTemplateById removes a spam detection template
// (Remove-CsMainlineAttendantSpamDetectionTemplate).
func (s *Service) DeleteSpamDetectionTemplateById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.remove(ctx, spamTemplate, id, "Remove-CsMainlineAttendantSpamDetectionTemplate")
}
