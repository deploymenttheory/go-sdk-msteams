package channel

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"resty.dev/v3"
)

// CreateResult contains the resource returned by a synchronous create or the
// receipt returned by an asynchronous shared-channel submission.
type CreateResult struct {
	Channel *Channel          `json:"channel,omitempty"`
	Receipt *OperationReceipt `json:"receipt,omitempty"`
}

// OperationReceipt contains server identifiers only. Read progress separately
// with TeamOperations.GetById using TeamID and OperationID.
type OperationReceipt struct {
	TeamID      string `json:"team_id"`
	OperationID string `json:"operation_id"`
	Location    string `json:"location"`
}

type ownerPayload struct {
	Type  string   `json:"@odata.type"`
	User  string   `json:"user@odata.bind"`
	Roles []string `json:"roles"`
}

type createPayload struct {
	DisplayName     string               `json:"displayName"`
	Description     *string              `json:"description,omitempty"`
	MembershipType  MembershipType       `json:"membershipType"`
	Members         []ownerPayload       `json:"members,omitempty"`
	SharedWithTeams *[]InitialSharedTeam `json:"sharedWithTeams,omitempty"`
}

func (p createPayload) SharedChannel() bool { return p.MembershipType == Shared }

func validateCreate(value CreateRequest) error {
	if strings.TrimSpace(value.DisplayName) == "" {
		return client.ErrRequest
	}
	typeName := value.MembershipType
	if typeName == "" {
		typeName = Standard
	}
	if !validType(typeName) || value.OwnerUserID != nil && (typeName == Standard || !identifier.UUID(*value.OwnerUserID)) {
		return client.ErrRequest
	}
	if value.SharedWithTeams != nil {
		for _, target := range *value.SharedWithTeams {
			if !identifier.UUID(target.ID) {
				return client.ErrRequest
			}
		}
	}
	return nil
}

// Create sends one native POST. It uses documented lowercase membership types;
// the pinned PowerShell serializer's uppercase values remain separate evidence.
// A missing owner is left to server validation. It does not poll or replay.
func (s *Service) Create(ctx context.Context, teamID string, value CreateRequest) (*CreateResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req, err := request(http.MethodPost, teamID, "", Hosted)
	if err != nil {
		return nil, nil, err
	}
	if err := validateCreate(value); err != nil {
		return nil, nil, err
	}
	if value.MembershipType == "" {
		value.MembershipType = Standard
	}
	body := createPayload{DisplayName: value.DisplayName, Description: value.Description, MembershipType: value.MembershipType, SharedWithTeams: value.SharedWithTeams}
	if value.OwnerUserID != nil {
		env, err := s.scope.Environment()
		if err != nil {
			return nil, nil, err
		}
		body.Members = []ownerPayload{{Type: "#microsoft.graph.aadUserConversationMember", Roles: []string{"owner"},
			User: env.Endpoints.Graph + "/beta/users('" + *value.OwnerUserID + "')"}}
	}
	req.Body = body

	// The documented shared-channel 202 response uses Content-Location.
	// Both headers still pass the same team/origin operation validation.

	var created Channel
	response, err := s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).SetResult(&created).
		Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}
	if value.MembershipType == Shared {
		location := response.Header().Get("Location")
		if location == "" {

			location = response.Header().Get("Content-Location")
		}
		receipt, err := s.operationReceipt(teamID, location)
		if err != nil {
			return nil, response, err
		}
		return &CreateResult{Receipt: receipt}, response, nil
	}

	saved, response, err := wire.ReadCreatedFromList(ctx, &created, response, nil,
		func(ctx context.Context) ([]Channel, error) {
			list, err := s.ListAll(ctx, teamID, ListOptions{Collection: Hosted}, client.PagingOptions{})
			return list.Items, err
		},
		func(channel Channel) string {
			if channel.DisplayName == nil || !strings.EqualFold(*channel.DisplayName, value.DisplayName) ||
				channel.MembershipType == nil || *channel.MembershipType != value.MembershipType {
				return ""
			}
			return channel.ID
		},
		func(ctx context.Context, id string) (*Channel, *resty.Response, error) {
			return s.GetById(ctx, teamID, id, ReadOptions{})
		},
	)
	if err != nil {
		return nil, response, err
	}
	return &CreateResult{Channel: saved}, response, nil
}

var (
	operationPath      = regexp.MustCompile(`^/beta/teams/([^/]+)/operations/([a-zA-Z0-9_-]+)$`)
	odataOperationPath = regexp.MustCompile(`^/beta/teams\('([^']+)'\)/operations\('([a-zA-Z0-9_-]+)'\)$`)
)

func (s *Service) operationReceipt(teamID, location string) (*OperationReceipt, error) {
	if !identifier.UUID(teamID) {
		return nil, client.ErrOperation
	}
	u, err := url.Parse(location)
	if err != nil || location == "" || u.User != nil || u.Opaque != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, client.ErrOperation
	}
	env, err := s.scope.Environment()
	if err != nil {
		return nil, err
	}
	if u.Scheme == "" {
		if u.Host != "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
			return nil, client.ErrOperation
		}
		if strings.HasPrefix(u.Path, "/teams(") || strings.HasPrefix(u.Path, "/teams/") {
			u.Path = "/beta" + u.Path
			u.RawPath = ""
		}
		origin, _ := url.Parse(env.Endpoints.Graph)
		u.Scheme, u.Host = origin.Scheme, origin.Host
	}
	if u.Scheme+"://"+u.Host != env.Endpoints.Graph {
		return nil, client.ErrOperation
	}
	match := operationPath.FindStringSubmatch(u.Path)
	if match == nil {
		match = odataOperationPath.FindStringSubmatch(u.Path)
	}
	if match == nil || !strings.EqualFold(match[1], teamID) {
		return nil, client.ErrOperation
	}
	return &OperationReceipt{TeamID: match[1], OperationID: match[2], Location: u.String()}, nil
}
