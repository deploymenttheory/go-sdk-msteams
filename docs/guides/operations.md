# Errors, collection traversal and asynchronous operations

Remote resource methods take a caller context and retain the HTTP response with
the returned value and error. Check the error before using a value as complete.
Construction validates local configuration; the first operation performs token
acquisition and service discovery where required.

## Handle errors and receipts

Use `errors.Is` for classification and `errors.As` for explicit diagnostics:

```go
var apiError *client.APIError
switch {
case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
    // Stop local work; reconcile an already submitted mutation separately.
case errors.Is(err, auth.ErrUnauthenticated):
    // HTTP 401: credential rejection at the operation boundary.
case errors.Is(err, auth.ErrForbidden):
    // HTTP 403: inspect the operation's permission and access prerequisites.
case errors.As(err, &apiError):
    // Inspect StatusCode, Codes and ServiceErrorCodes privately as needed.
}
```

Import `context`, `errors`, `msteams/auth` and `msteams/client` using the module
prefix `github.com/deploymenttheory/go-sdk-msteams/`. A 403 alone cannot identify
a missing role or consent. Resource-specific unsupported-mode/capability errors
require explicit backend evidence; arbitrary error text is not that evidence.

`client.APIError` formatting omits server messages and identifiers. Its explicit
fields, raw response body/headers and typed resource data can still contain
private tenant information. Keep them out of routine logs. Local input errors,
`client.ErrDecode`, transport failures and context errors may have no HTTP
response. A decode error with a successful HTTP receipt is still a failure.

For synchronous resource creates with a known selector, an empty successful
response triggers read-back. Named Teams policies and configurations resolve
the exact identity in their collection. App installations resolve the catalog ID
to an installation ID. Other Graph creates use the parent and the requested
name, directory user ID, Microsoft 365 group alias, or app manifest identity.
The SDK uses the detail endpoint where available and preserves the create
response. A failed, missing or ambiguous read returns an error alongside that
same response. The SDK sends the create once.

Known singleton or composite identities can be read directly, as with group
policy assignments, teamification and the operational hierarchy. The raw
configuration and hierarchy writes also have typed read-back entry points.
Asynchronous team and shared-channel creates return operation receipts.
Associations and batch submissions keep their native response contracts.
When a request has no stable resource selector, callers need a returned
identity to distinguish the object from existing resources.

The shared transport retries only operations explicitly marked replay-safe,
within request budgets and server delays. Mutations are not replayed based on
their HTTP verb. After an ambiguous write failure, read back the owned resource
or retain the operation identity before deciding on another write. See
[request budgets](client-configuration.md#request-budgets-and-retries).

## Collect complete inventories

Native `List` methods return one page or one non-paged collection. `ListAll` and
pager methods perform explicit traversal; named workflows document aggregation. Do not infer
completeness from a short response or copy a continuation URL to another backend.

For call queues and auto attendants, `ListAll` traverses evidenced `First`/`Skip`
pages, advancing by the number of returned items and stopping at an empty page.
It preserves filters and initial offsets without modifying caller options.
Use `client.PagingOptions{MaxPages: 100, MaxItems: 2000}` to set application bounds.

`client.ListResult` retains preceding items, the number of accepted pages and the
last HTTP receipt on failure. A non-nil error means the inventory is incomplete;
neither a limit error nor an authorization failure is a complete result. Repeated
identities fail instead of duplicating inventory. Offset traversal is not a
transactional snapshot of concurrently changing resources.

See the compiled [queue](../../msteams/teams_admin_api/call_queues/example_test.go)
and [attendant](../../msteams/teams_admin_api/auto_attendants/example_test.go)
examples. Other resources retain their own documented paging protocols.

## Read remote operation status

HTTP 202 records submission. A typed receipt carries the IDs and location returned
by the server. Keep that receipt and call the resource's operation GET explicitly:

```go
receipt, response, err := sdk.GraphAPI.Teams.Create(ctx, team.CreateRequest{
    DisplayName: "Manual example",
    Members: []team.InitialMember{{UserID: ownerID, Owner: true}},
})
if err != nil {
    // response may still describe a submitted write; retain it for recovery.
    return err
}
operation, response, err := sdk.GraphAPI.Teams.GetOperationById(
    ctx, receipt.TeamID, receipt.OperationID,
)
```

The second call returns the actual server operation. Read its native status and
errors; decide whether and when to read again. The SDK has no Operation.Snapshot,
Wait or synthetic lifecycle state. Cancellation stops the local request and does
not cancel a submitted remote job. A subsequent read uses a fresh caller context.

The [Create example](../../examples/graph_api/team/Create/main.go) and
[operation read example](../../examples/graph_api/team/GetOperationById/main.go)
are separate commands. Some receipts have no supported status endpoint; their
API docs describe the available fields. Batch callers inspect native per-item
outcomes even when the outer HTTP request succeeds.

## Use explicit workflows

Graph management services remain available for workflows that combine groups,
teams, membership and directory calls. For example, TeamManagement.Create resolves
the owner, creates a group and submits team creation; it returns the created group
on a later team-creation failure. It does not poll, read back a created team or
automatically delete the group. Native Groups.Create and Teams.CreateFromGroup
remain independently callable.

Other named workflows include hierarchy UploadCSV and cross-region batch searches.
Consult each service's API docs for its call sequence. Workflows return resource
data or small receipts and the last HTTP response. Recovery remains caller-owned.
