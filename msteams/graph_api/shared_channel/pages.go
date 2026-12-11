package sharedchannel

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	member "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/channel_member"
	"resty.dev/v3"
)

// AllowedMembersPage is one server collection response; NextLink is not followed implicitly.
type AllowedMembersPage struct {
	Items    []member.Member `json:"value"`
	NextLink string          `json:"@odata.nextLink,omitempty"`
}

// ListAllowedMembers reads one collection page. Use an explicit All method or pager to traverse.
func (s *Service) ListAllowedMembers(ctx context.Context, hostTeamID, channelID, sharedTeamID string, bounds client.PagingOptions) (*AllowedMembersPage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	pager, err := s.NewAllowedMembersPager(hostTeamID, channelID, sharedTeamID, bounds)
	if err != nil {
		return nil, nil, err
	}
	page, _, err := pager.Next(ctx)
	if err != nil {
		return nil, page.Response, err
	}
	return &AllowedMembersPage{Items: page.Items, NextLink: page.Next}, page.Response, nil
}
