package teammanagement

import (
	"context"
	"errors"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	"resty.dev/v3"
)

var (
	ErrArchivedStateUnknown   = errors.New("team archive state is not present in the read response")
	ErrArchivedStateUnchanged = errors.New("team already has the requested archive state")
	ErrUnarchiveOption        = errors.New("SharePoint archive option is not valid for unarchive")
)

// SetArchivedState reads the current state and submits the selected action.
// Its receipt identifies the operation; callers read status explicitly.
func (s *Service) SetArchivedState(ctx context.Context, id string, archived bool, options team.ArchiveOptions) (*team.OperationReceipt, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	ctx, stop, err := s.begin(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	defer stop()
	if !archived && options.ShouldSetSpoSiteReadOnlyForMembers != nil {
		return nil, nil, ErrUnarchiveOption
	}
	value, response, err := s.GetById(ctx, id)
	if err != nil {
		return nil, response, err
	}
	if value.Team.IsArchived == nil {
		return nil, response, ErrArchivedStateUnknown
	}
	if *value.Team.IsArchived == archived {
		return nil, response, ErrArchivedStateUnchanged
	}
	if archived {
		return s.teams.Archive(ctx, id, options)
	}
	return s.teams.Unarchive(ctx, id)
}
