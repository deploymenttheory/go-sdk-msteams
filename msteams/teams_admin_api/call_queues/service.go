// Package callqueues manages Teams call queues (Get/New/Set/Remove-CsCallQueue).
package callqueues

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

const (
	root  = "Teams.VoiceApps"
	queue = "callqueues"
)

// Service composes the bound ConfigAPI backend with lazy forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. Pass the backend bound to ConfigAPI's audience.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

// boolText is .NET Boolean.ToString, the module's query spelling.
func boolText(value bool) string {

	if value {
		return "True"
	}
	return "False"
}

// envelope decodes the required CallQueue property of a response.
func envelope(raw []byte) (*CallQueue, error) {
	var body struct {
		CallQueue *CallQueue `json:"CallQueue"`
	}
	if json.Unmarshal(raw, &body) != nil || body.CallQueue == nil {
		return nil, client.ErrDecode
	}
	return body.CallQueue, nil
}

// List reads call queues (Get-CsCallQueue without Identity). The module always
// sends FilterInvalidObos=False. No queue is a non-nil empty slice.
func (s *Service) List(ctx context.Context, options *ListOptions) ([]*CallQueue, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	query := url.Values{"FilterInvalidObos": {"False"}}
	if options != nil {
		if (options.First != nil && *options.First < 0) || (options.Skip != nil && *options.Skip < 0) {
			return nil, nil, ErrInput
		}
		if options.First != nil {
			query.Set("First", strconv.FormatInt(int64(*options.First), 10))
		}
		if options.Skip != nil {
			query.Set("Skip", strconv.FormatInt(int64(*options.Skip), 10))
		}
		if options.ExcludeContent != nil {
			query.Set("ExcludeContent", boolText(*options.ExcludeContent))
		}
		if options.NameFilter != nil {
			query.Set("NameFilter", *options.NameFilter)
		}
		if options.SortBy != nil {
			query.Set("SortBy", *options.SortBy)
		}
		if options.Descending != nil {
			query.Set("Descending", boolText(*options.Descending))
		}
	}

	var body struct {
		CallQueues []*CallQueue `json:"CallQueues"`
	}
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{root, queue}...,
	).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Get-CsCallQueue")).SetBody(
		nil).SetResult(&body).
		Execute(http.MethodGet, "")
	if err != nil {
		return nil, response, err
	}

	if body.CallQueues == nil {
		return nil, response, client.ErrDecode
	}
	for _, value := range body.CallQueues {
		if value == nil {
			return nil, response, client.ErrDecode
		}
	}
	return body.CallQueues, response, nil
}

// GetById reads one call queue (Get-CsCallQueue -Identity). The service
// answers an unknown or deleted identity with HTTP 400, not 404.
func (s *Service) GetById(ctx context.Context, identity string) (*CallQueue, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(identity) {
		return nil, nil, ErrInput
	}
	var decodedResponse4 requestDecodedEnvelope
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{root, queue, identity}...).SetQueryValues(url.Values{"FilterInvalidObos": {"False"}}).SetHeaders(configapi.CommandHeaders("Get-CsCallQueue")).SetResult(&decodedResponse4).Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResponse4.Value
	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// normalize applies the module's local rules shared by New and Set: blank
// strings are omitted, call priorities apply only to Forward actions (0-5),
// and AutoRecordingTemplateID requires ConferenceMode not to be false.
func normalize(settings Settings) (Settings, bool) {
	value := reflect.ValueOf(&settings).Elem()
	for i := range value.NumField() {
		if field, ok := value.Field(i).Interface().(*string); ok && field != nil {
			if strings.ContainsFunc(*field, unicode.IsControl) {
				return settings, false
			}
			if strings.TrimSpace(*field) == "" {
				value.Field(i).Set(reflect.Zero(value.Field(i).Type()))
			}
		}
	}
	for _, rule := range []struct {
		action   *int32
		forward  int32
		priority *int32
	}{
		{settings.OverflowAction, OverflowForward, settings.OverflowActionCallPriority},
		{settings.TimeoutAction, TimeoutForward, settings.TimeoutActionCallPriority},
		{settings.NoAgentAction, NoAgentForward, settings.NoAgentActionCallPriority},
	} {
		if rule.priority == nil {
			continue
		}
		forward := rule.action != nil && *rule.action == rule.forward
		if (forward && (*rule.priority < 0 || *rule.priority > 5)) || (!forward && *rule.priority != 0) {
			return settings, false
		}
	}
	if settings.AutoRecordingTemplateID != nil && settings.ConferenceMode != nil && !*settings.ConferenceMode {
		return settings, false
	}
	return settings, true
}

func writeQuery(options *WriteOptions) (url.Values, bool) {
	if options == nil || options.ChannelUserObjectID == nil {
		return nil, true
	}
	if !identifier.Segment(*options.ChannelUserObjectID) {
		return nil, false
	}
	return url.Values{"channelUserObjectId": {*options.ChannelUserObjectID}}, true
}

// Create creates a call queue (New-CsCallQueue). Name is required. As in the
// module, RoutingLongestIdle forces PresenceAwareRouting to false. The service
// answers with the created queue. Create is never replayed automatically;
// reconcile a lost response with List and NameFilter.
func (s *Service) Create(ctx context.Context, settings Settings, options *WriteOptions) (*CallQueue, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	settings, ok := normalize(settings)
	query, queryOK := writeQuery(options)
	if !ok || !queryOK || settings.Name == nil {
		return nil, nil, ErrInput
	}
	if settings.RoutingMethod != nil && *settings.RoutingMethod == RoutingLongestIdle {
		off := false
		settings.PresenceAwareRouting = &off
	}
	var decodedResponse5 requestDecodedEnvelope
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{root, queue}...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("New-CsCallQueue")).SetBody(settings).SetResult(&decodedResponse5).Post("")
	value := decodedResponse5.Value
	name := settings.Name
	return wire.ReadCreatedFromList(ctx, value, response, err,
		func(ctx context.Context) ([]*CallQueue, error) {
			items, _, err := s.List(ctx, &ListOptions{NameFilter: name})
			return items, err
		},
		func(item *CallQueue) string {
			if item == nil || item.Name == nil || item.Identity == nil || !strings.EqualFold(*item.Name, *name) {
				return ""
			}
			return *item.Identity
		}, s.GetById,
	)
}

// UpdateById replaces a call queue's settings (Set-CsCallQueue). The service
// treats the body as the complete queue: start from CallQueue.Settings of a
// fresh read, change fields, and pass the result. Name is required. The
// returned queue is nil when the service sends no body; read it back with
// GetById as the module does.
func (s *Service) UpdateById(ctx context.Context, identity string, settings Settings, options *WriteOptions) (*CallQueue, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	settings, ok := normalize(settings)
	query, queryOK := writeQuery(options)
	if !ok || !queryOK || !identifier.Segment(identity) || settings.Name == nil {
		return nil, nil, ErrInput
	}

	var body struct {
		CallQueue *CallQueue `json:"CallQueue"`
	}
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{root, queue, identity}...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Set-CsCallQueue")).SetBody(settings).SetResult(&body).
		Execute(http.MethodPut, "")
	if err != nil {
		return nil, response, err
	}
	if strings.TrimSpace(string(response.Bytes())) == "" {
		return nil, response, nil
	}

	return body.CallQueue, response, nil
}

// DeleteById removes a call queue (Remove-CsCallQueue). The module reads the
// queue first only to echo it; a missing queue is an HTTP 400 API error.
func (s *Service) DeleteById(ctx context.Context, identity string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Segment(identity) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments([]string{root, queue, identity}...).SetHeaders(configapi.CommandHeaders("Remove-CsCallQueue")).Delete("")
}
