// Package aiagents manages Teams AI agents: the voice apps agent
// configurations that let a resource account hand calls to an external
// conversational provider (Get/New/Set/Remove-CsAgent), the platform catalog of
// AI agents (Get-CsAiAgents), and the AI-generated meeting knowledge kept by the
// MCPS service (Get-AIGeneratedKnowledgeContainer, Remove-AIGeneratedKnowledge).
//
// Agent configurations and the catalog use ConfigAPI. Knowledge requests use the
// fixed MCPS origin and application ID resource the module hardcodes; only the
// commercial cloud is mapped.
package aiagents

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/serviceprofile"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

const (
	voiceApps = "Teams.VoiceApps"
	agents    = "aiagents"
	platform  = "Teams.PlatformService"
	catalog   = "AiAgents"
)

// Service composes the bound ConfigAPI backend with lazy forest discovery and
// the MCPS knowledge scope.
type Service struct {
	client    client.ServiceClient
	knowledge *client.Scope
}

// NewService performs no I/O. base is the backend bound to ConfigAPI's
// audience; knowledge is a scope for the client.AIGeneratedKnowledge backend
// and may be nil when the knowledge methods are not used.
func NewService(base client.Client, knowledge *client.Scope) *Service {
	knowledge = knowledge.Bind(client.AIGeneratedKnowledge)

	base = client.Ensure(base)

	return &Service{client: client.NewServiceClient(configapi.New(base)), knowledge: knowledge}
}

// dotnetBool is the .NET Boolean.ToString spelling the module sends.
func dotnetBool(value bool) string {
	if value {
		return "True"
	}
	return "False"
}

// decodeAgent follows the wrapper projection: an absent/null AIAgent in an
// object becomes an empty domain model; a null generated root returns nil.
func decodeAgent(raw []byte) (*Agent, error) {
	fields, err := generatedNode(raw)
	if err != nil || fields == nil {
		return nil, err
	}
	value := &Agent{RawFields: map[string]json.RawMessage{}}
	if firstGeneratedByte(fields["AIAgent"]) == '{' {
		if json.Unmarshal(fields["AIAgent"], value) != nil {
			return nil, client.ErrDecode
		}
	}
	return value, nil
}

func agentBody(request AgentRequest, replacement bool) (map[string]string, bool) {
	if !replacement && (request.Name == "" || request.AgentID == "" || request.AgentType == "") {
		return nil, false
	}
	body := map[string]string{"Name": request.Name, "AgentId": request.AgentID, "AgentType": request.AgentType}
	if request.AgentTargetTagTemplateID != nil {
		body["AgentTargetTagTemplateId"] = *request.AgentTargetTagTemplateID
	} else if replacement {
		body["AgentTargetTagTemplateId"] = ""
	}
	return body, true
}

// List reads AI agent configurations (Get-CsAgent without Id). Nil options
// send no query, as the module does. An object response without configurations
// has a non-nil empty list; a null generated response has a nil model.
func (s *Service) List(ctx context.Context, options *ListOptions) (*AgentList, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	query := url.Values{}
	if options != nil {
		for name, value := range map[string]*int32{"First": options.First, "Skip": options.Skip} {
			if value != nil {
				query.Set(name, strconv.FormatInt(int64(*value), 10))
			}
		}
		for name, value := range map[string]*bool{"ExcludeContent": options.ExcludeContent, "Descending": options.Descending} {
			if value != nil {
				query.Set(name, dotnetBool(*value))
			}
		}
		for name, value := range map[string]*string{"NameFilter": options.NameFilter, "TypeFilter": options.TypeFilter, "SortBy": options.SortBy} {
			if value != nil && *value != "" {
				query.Set(name, *value)
			}
		}
	}

	var result generatedProjection[AgentList]
	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{voiceApps,
		agents}...,
	).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Get-CsAgent_Get")).SetResult(&result).
		Execute(http.MethodGet, "")

	return result.Value, response, err
}

// GetById reads one AI agent configuration (Get-CsAgent -Id). A missing
// configuration is an HTTP 404 API error.
func (s *Service) GetById(ctx context.Context, id string) (*Agent, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(id) {
		return nil, nil, ErrInput
	}
	var decodedResult16 decodeAgentResult

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{voiceApps,
		agents, id,
	}...).SetHeaders(configapi.CommandHeaders("Get-CsAgent_Get1")).SetResult(&decodedResult16).
		Execute(http.MethodGet,

			"")

	if err != nil {
		return nil, response, err
	}
	value := decodedResult16.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// Create creates an AI agent configuration (New-CsAgent). The service answers
// HTTP 201 with the new configuration. It is never replayed automatically;
// reconcile a lost response with List.
func (s *Service) Create(ctx context.Context, request AgentRequest) (*Agent, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, ok := agentBody(request, false)
	if !ok {
		return nil, nil, ErrInput
	}
	var decodedResult17 decodeAgentResult

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{voiceApps,
		agents}...,
	).SetHeaders(configapi.
		CommandHeaders("New-CsAgent_New")).SetBody(body).SetResult(&decodedResult17).
		Execute(http.
			MethodPost,
			"")

	return wire.ReadCreatedFromList(ctx, decodedResult17.Value, response, err,
		func(ctx context.Context) ([]*Agent, error) {
			list, _, err := s.List(ctx, &ListOptions{NameFilter: &request.Name})
			if err != nil {
				return nil, err
			}
			if list == nil {
				return nil, client.ErrDecode
			}
			return list.Agents, nil
		},
		func(item *Agent) string {
			if item == nil || item.AgentID == nil || *item.AgentID != request.AgentID ||
				item.AgentType == nil || !strings.EqualFold(*item.AgentType, request.AgentType) {
				return ""
			}
			return wire.NamedID(request.Name, item.Name, item.ConfigurationID)
		}, s.GetById,
	)
}

// UpdateById replaces an AI agent configuration (Set-CsAgent). The request is a
// full replacement: the module sends every field of the instance it was given.
func (s *Service) UpdateById(ctx context.Context, id string, request AgentRequest) (*Agent, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, ok := agentBody(request, true)
	if !ok || !identifier.Segment(id) {
		return nil, nil, ErrInput
	}
	var decodedResult18 decodeAgentResult

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{voiceApps,
		agents, id,
	}...).SetHeaders(configapi.CommandHeaders("Set-CsAgent_SetExpanded")).SetBody(body).SetResult(&decodedResult18).
		Execute(http.MethodPut, "")

	if err != nil {
		return nil, response, err
	}
	value := decodedResult18.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// DeleteById removes an AI agent configuration (Remove-CsAgent). A missing
// configuration is an HTTP 404 API error.
func (s *Service) DeleteById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Segment(id) {
		return nil, ErrInput
	}
	var result generatedNodeResult
	response, err := s.client.NewRequest(
		ctx).SetPathSegments([]string{voiceApps,
		agents,
		id}...).
		SetHeaders(
			configapi.
				CommandHeaders("Remove-CsAgent_Remove")).SetResult(&result).Execute(http.
		MethodDelete,

		"")

	return response, err
}

// QueryPlatformAgents reads the platform AI agent catalog for one provider
// (Get-CsAiAgents). Pass QueryResult.ContinuationToken back to read the next page.
func (s *Service) QueryPlatformAgents(ctx context.Context, request QueryRequest) (*QueryResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if request.ProviderID == "" {
		return nil, nil, ErrInput
	}
	query := url.Values{"providerId": {request.ProviderID}}
	for name, value := range map[string]*string{"agentId": request.AgentID, "agentIds": request.AgentIDs, "channel": request.Channel,
		"continuationToken": request.ContinuationToken, "displayNameContains": request.DisplayNameContains, "displayNamePrefix": request.DisplayNamePrefix} {
		if value != nil && *value != "" {
			query.Set(name, *value)
		}
	}
	for name, value := range map[string]*bool{"isTeamsIvrEnabled": request.IsTeamsIvrEnabled, "showCount": request.ShowCount} {
		if value != nil {
			query.Set(name, dotnetBool(*value))
		}
	}
	if request.MaxResults != nil {
		query.Set("maxResults", strconv.FormatInt(int64(*request.MaxResults), 10))
	}

	var result generatedProjection[QueryResult]
	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{platform,
		catalog}...,
	).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Get-CsAiAgents_Get")).SetResult(&result).
		Execute(http.MethodGet, "")

	return result.Value, response, err
}

// knowledgeRequest builds an MCPS request under the profile's fixed prefix.
func (s *Service) knowledgeRequest(ctx context.Context, request KnowledgeRequest, method string, parts ...string) (client.Request, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return client.Request{}, err
	}

	if s.knowledge == nil || s.knowledge.Session() == nil {
		return client.Request{}, client.ErrClosed
	}
	if s.knowledge.Backend() != client.AIGeneratedKnowledge {
		return client.Request{}, client.ErrDestination
	}
	if request.ThreadID == "" {
		return client.Request{}, ErrInput
	}
	environment, err := s.knowledge.Session().Environment()
	if err != nil {
		return client.Request{}, err
	}
	profile, ok := serviceprofile.Resolve(serviceprofile.AIGeneratedKnowledge, environment.Name)
	if !ok {
		return client.Request{}, client.ErrDestination
	}
	query := url.Values{"threadId": {request.ThreadID}}
	if request.CallID != nil && *request.CallID != "" {
		query.Set("callId", *request.CallID)
	}
	path := append(strings.Split(strings.TrimPrefix(profile.PathPrefix, "/"), "/"), parts...)
	command := "Get-AIGeneratedKnowledgeContainer"
	if method == http.MethodDelete {
		command = "Remove-AIGeneratedKnowledge"
	}
	return client.Request{Method: method, Path: path, Query: query, Header: configapi.CommandHeaders(command)}, nil
}

// ListKnowledgeContainers reads the storage container URLs that hold a
// meeting's or call's AI-generated knowledge (Get-AIGeneratedKnowledgeContainer).
// The module prints them in batches for Purview import; this returns them all.
func (s *Service) ListKnowledgeContainers(ctx context.Context, request KnowledgeRequest) ([]*string, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req, err := s.knowledgeRequest(ctx, request, http.MethodGet, "mkb", "crux", "container-urls")
	if err != nil {
		return nil, nil, err
	}

	var decodedResponse3 requestDecodedKnowledgeStrings
	response, err := s.knowledge.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).SetResult(&decodedResponse3).Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}
	values := decodedResponse3.Value
	return values, response, err
}

// DeleteKnowledge permanently removes a meeting's or call's AI-generated
// knowledge (Remove-AIGeneratedKnowledge). It cannot be undone and is never
// replayed automatically.
func (s *Service) DeleteKnowledge(ctx context.Context, request KnowledgeRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	req, err := s.knowledgeRequest(ctx, request, http.MethodDelete, "mkb", "crux")
	if err != nil {
		return nil, err
	}
	response, err := s.knowledge.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).Execute(req.Method, req.URL)
	return response, err
}
