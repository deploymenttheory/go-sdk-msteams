# Native teams

Use `sdk.GraphAPI.Teams` with an explicitly configured client. Construction is
local and lazy. Methods propagate the caller context and share the client's
tenant, cloud, identity, request budget and response/error handling.

| Method | Graph v1.0 route | Success | Behavior |
| --- | --- | --- | --- |
| `Create` | `POST /teams` | 202 | Returns a typed submission receipt |
| `GetById` | `GET /teams/{id}` | 200 | Returns the native team resource |
| `UpdateById` | `PATCH /teams/{id}` | 204 | Sparse settings patch |
| `DeleteById` | `DELETE /groups/{id}` | 204 | Deletes the backing group and associated team resources |
| `List` | `GET /teams` | 200 | One page of basic projections and its next link |
| `ListAll`, `NewPager` | `GET /teams` | 200 | Explicit bounded traversal |
| `ListJoined` | `GET /users/{id}/joinedTeams` | 200 | One page of direct joined teams |
| `ListJoinedAll`, `NewJoinedPager` | `GET /users/{id}/joinedTeams` | 200 | Explicit bounded traversal of direct joined teams |
| `CreateFromGroup` | `PUT /groups/{id}/team` | 201 | Teamifies a caller-owned group; returns the team |
| `Archive`, `Unarchive` | `POST /teams/{id}/{action}` | 202 | Explicit asynchronous actions |
| `UploadPicture` | `PUT /groups/{id}/photo/$value` | 200/204 | Streams original JPEG bytes, at most four MB |
| `GetOperationById` | `GET /teams/{id}/operations/{operationId}` | 200 | Reads the server's operation resource once |

Team/group/user directory identifiers are UUIDs. Template identifiers accept
letters, digits, hyphens and underscores. Operation IDs supplied to
`GetOperationById` are opaque path segments. The SDK builds
template/user bindings from the configured Graph origin; the request cannot
supply a separate credential destination.

`CreateRequest.TemplateID` defaults to `standard`. An application request must
specify an initial user. `InitialMember.Owner` emits the owner role, while false
emits an empty roles array. Delegated requests can omit members. There is no
implicit `/me` lookup or directory search. Callers compose group creation and
teamification explicitly with `Groups.Create` and `Teams.CreateFromGroup`.

Settings pointers preserve omission, explicit false and explicitly supplied
empty containers. `FunSettings.GiphyContentRating` uses Graph's string values
`moderate`/`strict`; future strings remain readable. The pinned module's numeric
serializer artifact is retained in its original fixture and tested as an
explicit native-API difference. A read `Team.RawFields` retains the complete
object, including future properties. Mutation models never resend read-only or
unknown fields automatically.

Only `id`, `displayName`, `description` and `visibility` are populated by native
list. Nil settings or archive state do not imply defaults. `List` supports the
documented filter, select, top, skiptoken and count parameters. `ListJoined` sends
no initial OData parameters. Both return `(*ListPage, *resty.Response, error)`
and leave `NextLink` untouched; they never follow it or hydrate individual teams.
`ListOptions.MaxPages` and `MaxItems` apply only to `ListAll` and `NewPager`.
A negative traversal bound or page size is rejected locally. Zero traversal bounds use the shared defaults
of 1,000 pages and 100,000 items. A failed or bounded traversal returns its
partial items and last response with an error. Treat that result as incomplete.
The next-link query remains opaque; the shared scope rejects foreign origins.
Every native collection page must return HTTP 200 before decoding. A single-page
call retains the response with `ErrUnexpectedStatus`; a pager reports
`client.ErrPageStatus` with prior items and the last response.

All mutations use `ReplayNever`, including create-from-group propagation
failures and failed uploads. Native methods do not perform compensation. In
particular, a group supplied to `CreateFromGroup` is never deleted on error.
HTTP 201 does not establish that background SharePoint provisioning completed.
Create-from-group can return 404 while a newly created group replicates; an
explicit composition must reconcile that state under its own bound and ownership
rules. An ambiguous create/delete must not be blindly retried.

`Create`, `Archive` and `Unarchive` return
`(*OperationReceipt, *resty.Response, error)`. The receipt contains only `TeamID`,
`OperationID` and `Location`. The response remains available even when a 202
response lacks a valid operation link. Only the documented teams
operation route is accepted, including Graph's root-relative OData form.
Unrelated same-origin routes, foreign origins, beta routes and query/fragment
locations are rejected. Archive/unarchive also require the location's team ID
to match the requested team.

`GetOperationById` returns `(*teamoperation.Operation, *resty.Response, error)`
from the v1.0 route. It preserves server status (including future strings),
timestamps, target fields, error details and raw fields. A server status of
`failed` is still a successfully retrieved resource. Target-resource locations
remain opaque metadata. There is no cached status, snapshot, waiter or automatic
read-back in this service. Callers decide when to read again and must leave more
than 30 seconds between checks. Transport retries retain that minimum delay and
honor a longer `Retry-After`. A local cancellation does not cancel the remote
operation; retain the receipt for later reads. Read the team separately when
needed. The separate `TeamOperations` service retains its beta route.

Archive omits the request body when its SharePoint option is absent; unarchive
always omits it. These native requests deliberately differ from the pinned
PowerShell JSON-null/empty-string artifacts. Supplying the SharePoint option
with application authentication is rejected before acquiring a token, including
an explicit false. That option requires delegated authentication.

`UploadPicture` takes ownership of its source immediately, including validation
failure, and closes it exactly once. `Close` must unblock `Read`. The stream is
not buffered, converted, base64 encoded or replayed. A size/read/transport
failure may leave partial remote state. The chosen group-photo route follows
`Set-TeamPicture`; its permission requirements differ from `/teams/{id}/photo`.

The service does not grant permissions, infer consent from JWT claims, or switch
identities when access is denied. Native Graph application create is supported
by the documented API; this is distinct from the pinned PowerShell command's
app-auth restriction. Permission references include `Team.Create` for create,
`Team.ReadBasic.All` for list, `TeamSettings.ReadWrite.All` (or documented
resource-specific consent) for settings/archive, `Group.ReadWrite.All` for
teamifying/deleting a backing group, and `ProfilePhoto.ReadWrite.All` for group
photos, with alternatives documented per operation. Existing group grants have
broader effects and must be evaluated as such. These references are not lab
qualification or a request to provision those grants automatically.

Primary sources verified on 2026-11-20:
[create](https://learn.microsoft.com/en-us/graph/api/team-post?view=graph-rest-1.0),
[get](https://learn.microsoft.com/en-us/graph/api/team-get?view=graph-rest-1.0),
[update](https://learn.microsoft.com/en-us/graph/api/team-update?view=graph-rest-1.0),
[delete group](https://learn.microsoft.com/en-us/graph/api/group-delete?view=graph-rest-1.0),
[list](https://learn.microsoft.com/en-us/graph/api/teams-list?view=graph-rest-1.0),
[create from group](https://learn.microsoft.com/en-us/graph/api/team-put-teams?view=graph-rest-1.0),
[archive](https://learn.microsoft.com/en-us/graph/api/team-archive?view=graph-rest-1.0),
[unarchive](https://learn.microsoft.com/en-us/graph/api/team-unarchive?view=graph-rest-1.0),
[photo](https://learn.microsoft.com/en-us/graph/api/profilephoto-update?view=graph-rest-1.0),
[operation resource](https://learn.microsoft.com/en-us/graph/api/resources/teamsasyncoperation?view=graph-rest-1.0),
[operation states](https://learn.microsoft.com/en-us/graph/api/resources/teamsasyncoperationstatus?view=graph-rest-1.0).
