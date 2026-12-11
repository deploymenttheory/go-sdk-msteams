// Package teammanagement provides explicit group/team orchestration.
// Native resource services remain available for individual API calls.
package teammanagement

import (
	"context"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	directoryuser "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/directory_user"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	"resty.dev/v3"
)

// ManagedTeam retains the actual backing group and team resources. On partial
// failure either resource can be nil; callers retain known IDs from the other.
type ManagedTeam struct {
	Group *group.Group `json:"group,omitempty"`
	Team  *team.Team   `json:"team,omitempty"`
}

type UpdateRequest struct {
	Properties group.UpdateRequest
	Settings   team.Settings
}

type Service struct {
	scope  *client.Scope
	groups *group.Service
	teams  *team.Service
	users  *directoryuser.Service
}

func NewService(scope *client.Scope) *Service {
	scope = scope.Bind(client.Graph)

	return &Service{scope: scope, groups: group.NewService(scope), teams: team.NewService(scope), users: directoryuser.NewService(scope)}
}

func (s *Service) start(ctx context.Context) (context.Context, context.CancelFunc, error) {
	if err := client.CheckContext(ctx); err != nil {
		return nil, nil, err
	}
	if s == nil || s.scope == nil || s.scope.Session() == nil {
		return nil, nil, client.ErrClosed
	}
	if s.scope.Backend() != client.Graph {
		return nil, nil, client.ErrDestination
	}
	return s.scope.Begin(ctx)
}

func (s *Service) begin(ctx context.Context, id string) (context.Context, context.CancelFunc, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	ctx, stop, err := s.start(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !identifier.UUID(id) {
		stop()
		return nil, nil, client.ErrRequest
	}
	return ctx, stop, nil
}

// GetById reads the backing group and team explicitly as one management workflow.
func (s *Service) GetById(ctx context.Context, id string) (*ManagedTeam, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	ctx, stop, err := s.begin(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	defer stop()
	result := &ManagedTeam{}
	var response *resty.Response
	result.Group, response, err = s.groups.GetById(ctx, id, group.ReadOptions{})
	if err != nil {
		return result, response, err
	}
	if result.Group == nil || !strings.EqualFold(result.Group.ID, id) {
		return result, response, client.ErrDecode
	}
	result.Team, response, err = s.teams.GetById(ctx, id)
	if err == nil && (result.Team == nil || !strings.EqualFold(result.Team.ID, id)) {
		err = client.ErrDecode
	}
	return result, response, err
}

// UpdateById updates group properties, then team settings, then reads the pair.
// A later failure does not roll back an earlier write. Each write is submitted once.
func (s *Service) UpdateById(ctx context.Context, id string, input UpdateRequest) (*ManagedTeam, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	ctx, stop, err := s.begin(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	defer stop()
	response, err := s.groups.UpdateById(ctx, id, input.Properties)
	if err != nil {
		return nil, response, err
	}
	response, err = s.teams.UpdateById(ctx, id, completeSettings(input.Settings))
	if err != nil {
		return nil, response, err
	}
	return s.GetById(ctx, id)
}
func completeSettings(value team.Settings) team.Settings {
	if value.MemberSettings == nil {
		value.MemberSettings = &team.MemberSettings{}
	}
	if value.GuestSettings == nil {
		value.GuestSettings = &team.GuestSettings{}
	}
	if value.MessagingSettings == nil {
		value.MessagingSettings = &team.MessagingSettings{}
	}
	if value.FunSettings == nil {
		value.FunSettings = &team.FunSettings{}
	}
	if value.DiscoverySettings == nil {
		value.DiscoverySettings = &team.DiscoverySettings{}
	}
	return value
}
