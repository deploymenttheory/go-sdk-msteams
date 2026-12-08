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

The shared transport retries only operations explicitly marked replay-safe,
within request budgets and server delays. Mutations are not replayed based on
their HTTP verb. After an ambiguous write failure, read back the owned resource
or retain the operation identity before deciding on another write. See
[request budgets](client-configuration.md#request-budgets-and-retries).

## Collect complete inventories

Resource `List` methods differ: consult the package API docs to determine whether
they return one page, a pager, or an already aggregated collection. Do not infer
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

## Wait for remote completion

HTTP 202 means acceptance, not terminal success. For Graph team creation, retain
the returned team identity and `Operation.Snapshot().Handle` privately before
waiting. `Operation.Wait(ctx, client.WaitOptions{})` polls the resource's validated
status route. It preserves the last snapshot and response on failure. Check the
returned error and terminal state; a successful submission is not a successful
workflow.

Zero wait options use a five-minute timeout, five-second interval and 1,000-poll
limit. Backend minimum intervals and `Retry-After` can lengthen the interval.
Caller cancellation stops the local wait and does not cancel the remote job.
Retain the handle and use the resource's documented status/resumption method with
a fresh context; never resubmit creation merely because waiting timed out.
Calls on the same operation handle must not overlap.

The [compiled team example](../../msteams/graph_api/team/example_test.go) shows
submission and waiting, and [team operation docs](../../msteams/graph_api/team_operation/api_docs.md)
describe the independent status read. Not every administration receipt has a
polling route. For example, policy-package batch submission retains an operation
ID without fabricating a poller; see [its API docs](../../msteams/teams_admin_api/policy_packages/api_docs.md).
Batch callers must inspect individual outcomes even when the outer HTTP request
succeeds.
