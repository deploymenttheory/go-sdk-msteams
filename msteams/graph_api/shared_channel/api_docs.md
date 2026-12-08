# Shared-channel relationships

`sdk.GraphAPI.ChannelShares` addresses the beta Graph relationship between an
explicit host team/channel and a shared-with team. `GetById`, one-page `List`,
lazy `NewPager`, complete `ListAll`, and `DeleteById` use
`/teams/{host}/channels/{channel}/sharedWithTeams[/{shared-with}]`.
`ListAllowedMembers` reads one page; `ListAllowedMembersAll` and
`NewAllowedMembersPager` explicitly traverse that relationship's
`allowedMembers` collection. They do not substitute the direct channel roster
or recipient team's roster. A returned access-record ID is not evidence that
it can address a direct channel membership mutation.

Host/recipient selectors are explicit UUIDs. The channel ID is opaque and
escaped as one segment. Reads require HTTP 200, unshare requires 204. Unshare
deletes the selected relationship; it does not delete either team or channel.
It is sent once, including after 429/503; a lost response requires explicit
reconciliation. Reads use the shared bounded replay/paging controls. Incomplete
traversals retain prior items/last response and a nonnil error. Opaque
continuations remain subject to the configured Graph origin checks.

Resources retain nullable fields, explicit false, subtype and raw future fields;
native member records retain opaque membership IDs, optional directory IDs,
tenant IDs and roles. A recipient tenant is never rewritten as the host tenant.
Models describe returned data rather than write requests.

Current documentation lists ChannelMember.Read.All for delegated reads and
ChannelMember.Read.Group (resource-specific consent), or ChannelMember.Read.All,
for application reads. Unshare needs ChannelMember.ReadWrite.All, or application
ChannelMember.ReadWrite.Group with resource-specific consent. Team/channel
visibility, shared-channel prerequisites and cloud availability also apply.
See [unit tests](service_test.go)
for exact sources and restrictions. Construction or token acquisition proves
neither permissions nor cloud/service availability.

The [documented beta resource methods](https://learn.microsoft.com/en-us/graph/api/resources/sharedwithchannelteaminfo?view=graph-rest-beta),
reviewed on 2026-11-26, are read/list/unshare/allowed-members. First-party generated
POST/PATCH navigation builders supply no accepted create/update wire contract.
The documented `sharedWithTeams` input on [channel creation](https://learn.microsoft.com/en-us/graph/api/channel-post?view=graph-rest-1.0)
is a separate operation and does not establish updates to an existing sharing
relationship. Additional relationship mutations require evidence before exposure.
See the [unit tests](service_test.go).
Callers use `ChannelShares` for sharing relationships and allowed membership
records, and `AssociatedTeams` for the user view. Any directory enrichment is an
explicit separate read. Live qualification has not run.
