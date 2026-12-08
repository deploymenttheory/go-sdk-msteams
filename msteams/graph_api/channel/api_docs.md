# Channels

`sdk.GraphAPI.Channels` owns native Graph channel CRUD. Routes explicitly use
`/beta`, matching MicrosoftTeams 8.1.0. Construction is local; all requests use
the root client's tenant, selected Graph cloud and Graph audience.

| Method | Behavior |
| --- | --- |
| `Create` | One POST; standard/private return a channel at 201; shared returns a typed receipt at 202 |
| `GetById` | One 200 resource read, with optional select/unknown-enum preference |
| `UpdateById` | One PATCH of display name/description; requires 204 |
| `DeleteById` | One channel DELETE; requires 204 |
| `List` | One hosted/all/incoming page with an opaque next link |
| `NewPager`, `ListAll` | Explicit bounded traversal of the selected collection; failures retain partial results |
| `ListIncoming` | One incomingChannels page |
| `ListIncomingAll` | Explicit bounded traversal of incomingChannels |

`Create` returns `(*CreateResult, *resty.Response, error)`. The result contains
either the actual `Channel` or a `Receipt` with `TeamID`, `OperationID` and
`Location`. The HTTP response remains available when decoding the resource or
receipt fails. Owner IDs and channel IDs are caller inputs; creation, update and
deletion perform no directory lookup, name search, status read or cleanup.

`List` and `ListIncoming` return one server page without following its next link.
`ListAll` and `NewPager` honor `ListOptions.Collection`: zero selects hosted
channels, `All` selects allChannels and `Incoming` selects incomingChannels.
The word "All" in `ListAll` means all pages of the selected collection.

IDs remain opaque channel strings and are escaped as individual segments. Team
and owner directory IDs must be UUIDs. Creation defaults to `standard`; only
standard/private/shared are writable membership types. Owner input is allowed
for private/shared. Nil description/name pointers omit properties; pointers to
empty strings retain explicit empty values. An empty patch stays `{}`. Typed
read fields and RawFields preserve null/absence/future fields; RawFields never
becomes a write payload. Moderation settings and summaries remain raw JSON.

An accepted shared create is not a channel. Its Location must match the selected
Graph origin, beta team-operation family and initiating team. Versionless Graph
locations resolve to beta explicitly. No query, fragment, alternate origin/team,
v1.0 status route or arbitrary same-origin URL is accepted. Read status explicitly
with `TeamOperations.GetById(ctx, receipt.TeamID, receipt.OperationID)`. Callers
schedule subsequent reads more than 30 seconds apart and honor longer Retry-After
values. A cancelled local request does not cancel the submitted operation.
No create/update/delete mutation is automatically replayed. Operation target URLs
remain metadata. `HostTeamID` passively parses the tenant-prefixed OData channel
identity for enhanced projections and rejects unknown/inconsistent shapes.

Current documented tenant-wide application permissions are Channel.ReadBasic.All
for reads, Channel.Create for creation, ChannelSettings.ReadWrite.All for update,
and Channel.Delete.All for deletion. Resource-specific `.Group` alternatives
require consent on the team. The role/consent, private/shared eligibility, external access and cloud
restrictions remain server decisions. A token or Teams role alone proves none
of these operations works. Never turn a 403 into an unsupported-feature result.

The canonical payload uses documented lowercase membership values and configured
cloud bindings. The pinned serializer used uppercase values and hard-coded the
commercial bind origin. The SDK rejects an owner on standard creation even when
type was omitted; pinned PowerShell bypassed that guard for omitted type. These
are explicit SDK decisions, not byte-equivalence claims.

See [resource tests](service_test.go) and [creation tests](creation_test.go).
Live tenant CRUD and PowerShell conformance remain unqualified.

Shared-channel 202 receipts accept Location and, when it is absent, the
[documented Content-Location](https://learn.microsoft.com/en-us/graph/api/channel-post?view=graph-rest-beta).
Both pass the same Graph origin and addressed-team operation-route validation.
A present malformed Location remains an error; the fallback does not hide it.
Acceptance retains a receipt. Neither submission nor explicit status reads
resubmit the remote create.

`CreateRequest.SharedWithTeams` accepts typed `InitialSharedTeam` references for
initial sharing while creating a shared channel, as documented in beta Example8.
Nil omits the property; a pointer to an empty collection sends `[]`; a pointer to
a nil collection preserves explicit JSON null. Null or incompatible membership
inputs remain service-validated, with no acceptance claim from serialization. References
carry team UUIDs. The [compiled example](example_test.go) shows sharing the new
channel with its host team. The service does not infer relationship POST/PATCH
operations or claim that arbitrary cross-tenant recipients are authorized.
