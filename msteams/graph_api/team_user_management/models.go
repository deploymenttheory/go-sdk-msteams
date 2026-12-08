// Package teamusermanagement composes backing-group reference operations for
// the pinned team-user commands. Native conversation membership CRUD is separate.
package teamusermanagement

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	directoryuser "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/directory_user"
	relation "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group_relationship"
	"github.com/go-resty/resty/v2"
)

// Role is the command composition's category, not a conversation-member qualifier.
type Role string

const (
	Owner  Role = "owner"
	Member Role = "member"
	Guest  Role = "guest"
)

// ChangeResult retains the resolved user identity and its lookup source.
type ChangeResult struct {
	UserID           relation.DirectoryObjectID
	ResolutionSource directoryuser.Source
}

func (ChangeResult) String() string     { return "team-user change result (redacted)" }
func (r ChangeResult) GoString() string { return r.String() }

func (r *changeResult) setResponse(response *resty.Response) {
	if response != nil {
		r.response = response
	}
}

// ChangeOptions applies to Add/Remove. Omitted role means Member; Owner adds
// ownership after membership or removes only ownership. Traversal bounds apply
// independently to each relationship read. ResolveMaxPages bounds mail lookup.
type ChangeOptions struct {
	Role            Role
	Traversal       client.PagingOptions
	ResolveMaxPages int
}

// UserSummary reproduces the pinned directory projection. Raw directory data
// remains available: nil userType is not reinterpreted in the native read model,
// even though this compatibility projection categorizes it as member.
type UserSummary struct {
	UserID          relation.DirectoryObjectID
	User            *string
	Name            *string
	Role            Role
	DirectoryObject relation.DirectoryObject
}

type ListOptions struct {
	Role      Role
	Traversal client.PagingOptions
}

// ListResult preserves returned resources and a partial projection on read failure.
type ListResult struct {
	Items []UserSummary
}

func (ListResult) String() string     { return "team-user list result (redacted)" }
func (r ListResult) GoString() string { return r.String() }

type changeResult struct {
	ChangeResult
	response *resty.Response
}
