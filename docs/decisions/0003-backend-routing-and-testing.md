# Decision 0003 Backend routing, retries and testing

Status: accepted architecture. Implements backend and compatibility boundaries for [ARCH-01](https://github.com/deploymenttheory/go-sdk-msteams/issues/21).

## Decision

The shared transport owns context, credentials, timeout/retry budgets, concurrency limits, HTTP execution, redaction and observation hooks. Backend adapters own route discovery, request/response envelopes, error conversion and paging. Resource services own typed operation inputs/outputs and operation-specific validation. Operation GETs expose server status values without converting them into SDK lifecycle states.

Resource operations select a backend identity; they do not inject arbitrary bearer headers or override auth audiences. Cloud profiles explicitly bind authority, audience and allowed service/discovery destinations. Absolute continuation/operation URLs and redirects must remain in the approved trust boundary. An override for a test server uses an explicit test transport/profile; generic URL options cannot silently send production credentials elsewhere.

Errors retain backend family, HTTP status, service code and request/correlation identifiers, with wrapping that preserves `errors.Is`/`errors.As` and context cancellation. Raw Resty response metadata remains available alongside typed errors. Decode errors, transport errors, validation errors and remote authorization failures are distinct; bounded sanitized diagnostics replace unredacted response bodies in logs.

Retry policy is operation-aware. Respect `Retry-After` and total budgets; never infer replay safety solely from a status code or HTTP verb. An ambiguous failed mutation, partially successful batch or consumed upload stream cannot be automatically replayed without an evidenced safe mechanism. Token refresh cannot create an unbounded 401 loop. Cancellation releases waiting concurrency permits and stops polling/backoff.

List methods return one page with continuation metadata. Explicit pagers and
aggregate methods preserve backend continuation semantics, detect repeated cursors
and expose failure rather than return truncated success. Asynchronous submissions
return typed receipts; reading status or the resulting resource requires separate
calls. Polling cadence, eventual-consistency loops and recovery belong to callers.
The SDK retains safe transport retries for the request being made. Streaming
ownership and cleanup are documented for binary/multipart operations; batch
results preserve per-item failures.

The 2026-12-08 pilot implements this boundary in Graph `team` and Teams Admin
`teams_messaging_policy`, and removes `team_management`. Team operation reads use
v1.0 and return the existing operation resource model; the separate beta service
keeps its route. The subsequent ten-service batch removes Graph channel and
team-operation waiters, the unused Graph operation wrapper, and three further
Graph composition services. Channel creation returns either the response's
channel or a receipt, with HTTP metadata separate. Five additional Teams Admin
services perform direct sparse updates; meeting authentication contexts are an
explicit caller-supplied replacement list. With no remaining resource consumers,
the shared waiter, snapshots and batch-status wrapper are removed. Typed batch
results preserve server status and per-user outcomes without synthetic lifecycle
states. Ordinary transport retries retain their minimum-delay support. No
replacement workflow package is introduced.

The next ten Teams Admin services use direct sparse PATCH updates: app
permissions, app setup, app configuration, calling, call hold, channels, files,
feedback, recording rollout and notifications/feeds. App list fields accept the
complete intended list. Any read or merge is explicit caller work. Update
results contain the server resource and separate HTTP response; empty responses
return no invented resource. Tests assert the mutation request without a
preparation GET and retain response metadata on decode failure.

## Versioning and supported behaviour

Go SDK semantic versions are independent of the PowerShell version used by an
optional tenant comparison. API methods and fields follow real SDK operations;
API-version variants are exposed only where the service requires them. Review
public API compatibility before removing or changing exported symbols.

Use existing SDK code, service documentation and actual response observations
when changing an endpoint or payload. Standalone binary/CLR research, command
inventories and contract ledgers are not development or release prerequisites.
Keep supported functionality and missing permissions, licences or tenant fixtures
explicit in API documentation and the GitHub backlog. Commercial tenant results
do not establish sovereign-cloud support.

## Verification requirements

Use ordinary unit tests with controlled HTTP responses and service testdata JSON.
Cover malformed responses, error identifiers, trusted routing, throttling/retry
budgets, cancellation, continuation loops, async failures and partial batches as
appropriate. Resource acceptance tests exercise real tenant operations and verify
read-back and cleanup independently. Preserve useful existing PowerShell
comparisons inside selected scenarios without a separate qualification framework.

Release checks assess implemented SDK functionality, unit/quality checks and
available real-tenant results. A skipped or unavailable scenario is not a passing
operation. Voice administration is deferred until the required lab licensing is
available.
