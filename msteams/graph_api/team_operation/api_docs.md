# Team operation status

`sdk.GraphAPI.TeamOperations.GetById(ctx, teamID, operationID)` reads
`/beta/teams/{teamID}/operations/{operationID}` and returns
`(*Operation, *resty.Response, error)`. Construction is local. This beta service
remains separate from the native team service's v1.0 `GetOperationById` method.

The result is the actual server resource. A status of `failed` is returned as
data, with its error details; missing or future status values remain readable.
HTTP 200 is required. Missing identities, a mismatched identity, malformed known
fields and unexpected successful statuses fail while retaining the HTTP response.

Team IDs must be UUIDs. Operation IDs are opaque individually escaped path
segments. Nullable timestamps, zero attempts, open type/status strings, target
fields and diagnostics remain available. `RawFields` preserves original presence
and future properties. Resource/error formatting is redacted; inspect diagnostics
explicitly. TargetResourceLocation is opaque metadata and is never followed.

There are no polling handles, snapshots, waiters or SDK status mappings. Callers
schedule subsequent reads more than 30 seconds apart and honor a longer
`Retry-After`. Shared transport retries of a GET retain a 31-second minimum delay.
Cancellation stops local work; it does not cancel or resubmit the remote mutation.

Resource services submit their own mutations and return typed receipts. A shared
channel's receipt supplies the IDs for this beta GET. Team creation/archive
receipts use the native team's v1.0 `GetOperationById` instead.

The [Graph resource reference](https://learn.microsoft.com/en-us/graph/api/resources/teamsasyncoperation?view=graph-rest-beta)
documents the fields and check interval. The linked Get reference currently
describes chats; its permissions are not transferred to this team route. Exact
team-operation authorization and live tenant behavior remain separately qualified.
No role or grant is assigned by this service.

See [resource tests](service_test.go), [model tests](models_test.go), and the
[read-only lab procedure](../../../docs/acceptance/team-operation-lab-acceptance.md).
