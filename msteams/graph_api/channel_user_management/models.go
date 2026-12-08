// Package channelusermanagement composes channel and membership resources for
// name/user-oriented administration. Native resource CRUD remains independent.
package channelusermanagement

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	member "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/channel_member"
	"github.com/go-resty/resty/v2"
)

// Role is a projected category or action selector, not a native role-array item.
type Role string

const (
	Owner  Role = "owner"
	Member Role = "member"
	Guest  Role = "guest"
)

// ChangeResult retains resolved resource identities and the returned member.
type ChangeResult struct {
	ChannelID    string
	UserID       member.DirectoryUserID
	MembershipID member.MembershipID
	Member       *member.Member
}

func (ChangeResult) String() string     { return "channel-user change result (redacted)" }
func (r ChangeResult) GoString() string { return r.String() }

// ChangeOptions selects ordinary membership or an owner action. Empty Role adds
// or deletes membership; Owner promotes or demotes an existing membership. No
// other write role is accepted. TenantID is an optional explicit UUID; it is
// forwarded on creation and disambiguates reads for owner/removal actions.
type ChangeOptions struct {
	Role            Role
	TenantID        *string
	Traversal       client.PagingOptions
	ResolveMaxPages int
}

// UserSummary preserves native identities and the raw membership behind the
// projected User/Name/Role fields. Missing tenant/user fields are not inferred.
type UserSummary struct {
	MembershipID member.MembershipID
	UserID       *member.DirectoryUserID
	User         *string
	Name         *string
	Role         Role
	TenantID     *string
	Membership   member.Member
}

type ListOptions struct {
	Role               Role
	Traversal          client.PagingOptions
	UserLookupMaxPages int
}

// ListResult retains native partial members and their user projection on failure.
type ListResult struct {
	ChannelID string
	Items     []UserSummary
	Members   []member.Member
}

func (ListResult) String() string     { return "channel-user list result (redacted)" }
func (r ListResult) GoString() string { return r.String() }

func retainResponse(last **resty.Response, response *resty.Response) {
	if response != nil {
		*last = response
	}
}

type changeResult struct {
	ChangeResult
	response *resty.Response
}
