# Go development foundation

The module targets Go **1.27.5**, pinned exactly in `go.mod` and consumed by setup-go.
This version was verified against the [official Go download metadata](https://go.dev/dl/?mode=json).
CI uses that installed toolchain with `GOTOOLCHAIN=local` so an unexpected dependency
cannot silently switch the compiler. Go dependency resolution still checks the public
module checksum database, and `go.sum` is checked in.

## Dependencies

| Dependency | Pin | Purpose |
|---|---|---|
| Resty v3 | 3.0.0-rc.4 | Shared HTTP request implementation and public response type |
| Zap | 1.28.0 | Structured logging |
| OpenTelemetry / trace | 1.47.0 | Optional tracing interfaces |
| MSAL Go | 1.10.1 | Portable delegated and application authentication adapters |
| Azure Identity | 1.15.0 | Managed identity and workload identity adapters |
| govulncheck | 1.10.0 | Reachability-based vulnerability check, pinned as a Go tool |
| golangci-lint | 2.15.0 | Pinned CI lint binary; version-2 configuration |

Versions were resolved from the [Go module proxy](https://proxy.golang.org/) and their
published `go.mod` files checked against the selected compiler. The [MSAL release](https://github.com/AzureAD/microsoft-authentication-library-for-go/releases/tag/v1.10.1)
and [golangci-lint release](https://github.com/golangci/golangci-lint/releases/tag/v2.15.0)
provide upstream provenance. `resty.dev/v3` provides the public response metadata type. Use `response.Bytes()` to read the SDK's buffered response.

`internal/dependencycheck/dependencies_test.go` references the portable dependency types
so they compile on all supported platforms alongside the production adapters. These are
compile gates; provider tests verify authentication behavior. They do not construct credentials,
start browser sign-in, read tenant environment variables or contact Microsoft services.
Provider tests cover acquisition, caching, cancellation and audience isolation independently of this dependency check.

The root provides local client construction and session lifecycle. Authentication
providers and shared transport are implemented under `msteams/auth` and `msteams/client`.
Resource packages contain concrete operations; consult their API docs for supported behavior
and the [support guide](support.md) for qualification boundaries.

## Shared service helpers

Keep public request and result types in their resource packages. Share execution
and wire-format code where the existing endpoint contracts match:

| Owner | Responsibility |
|---|---|
| `Client.NewRequest` and `SetResult` | Bind the request and result type. The client handles context, authentication, retries, accepted statuses, and response decoding |
| `client.GetGraphPage` and `client.NewGraphPager` | Read one Graph collection page or traverse its opaque next links |
| `configapi.CollectOffsetPages` | Traverse Teams Admin `First`/`Skip` collections with duplicate detection and partial results |
| `client.DecodeFields`, `client.DecodeProperty` | Decode typed/raw object fields and required non-null envelope properties |
| `internal/identifier` | UUID syntax, opaque identities and slash-free path segments, with distinct validation rules |
| `teams_admin_api/internal/policyrp` | Compiled policy CRUD, nullable assignments, ordered property decoding and compiled identity rules |
| `teams_admin_api/internal/policygrant` | Generated ConfigAPI assignments, rank omission and native group receipts |
| `teams_admin_api/internal/configapi` | Generated cmdlet headers and cached forest discovery for one root client's service collection |

Services using both compiled operations and generated ConfigAPI operations take
the direct scope and the shared generated backend in their `NewService` constructor.
The root collection supplies both. Root client construction and manual example
configuration remain unchanged. Discovery is lazy and isolated to each root client.

Compiled and generated policy protocols remain separate: casing, null policy
names, rank zero, identity escaping and successful empty responses differ.
Keep unique rules such as Upgrade Policy's migration binding and tenant Force,
and Enhanced Encryption's whitespace identity handling, in their services.
Shared helpers do not add resource reads, polling, result hydration or mutation
replay. The existing transport still owns authentication and request retry policy.

Custom service clients implement `NewRequest(context.Context) *client.RequestBuilder`. Tests can inject an executor with `client.NewRequest(ctx, executor)`. Resource operations specify their route, payload and output model using the builder. A Team read binds its existing model directly.

```go
var result Team
response, err := scope.NewRequest(ctx).
    SetHeader("Accept", "application/json").
    SetPathSegments("v1.0", "teams", id).
    SetResult(&result).Get("")
```

The former `DoExpected` call supplied accepted status codes at the service call site. The bound Graph client applies the status contract and decodes into `Team`. Bind a `*string` with `SetResult` to receive original response text from a text endpoint.

## Local checks and CI

```sh
go mod download
go mod verify
go mod tidy
go test -count=1 -shuffle=on -run '^(TestUnit|Example)' ./msteams/... ./internal/... ./scripts/... ./tests/...
go test -race -count=1 -shuffle=on -run '^(TestUnit|Example)' ./msteams ./msteams/auth ./msteams/client ./internal/lab
golangci-lint run ./...
go tool govulncheck -test ./...
```

Use golangci-lint 2.15.0 locally. The lint workflow checks types, runs the configured
analyzers including vet, and reports formatting differences for the entire module.
Linux runs the behavioral suite and focused race tests. The Windows job checks the
lab's file and journal behavior.

The [manual API examples](../../examples/README.md) use an ignored local credential
file. Run their commands individually when you intend to make a live API call.
Tests and examples are included; the old template exclusions and zero error-exit code
have been removed. The dedicated lint workflow replaces the template's duplicate
Super-Linter Go checks, ensuring one pinned configuration is authoritative.

Every PR receives build, vet, ordinary tests, race checks and example execution on
Linux/macOS/Windows. CI verifies `go mod tidy` produces no tracked changes. The Linux
security job runs the module-pinned `go tool govulncheck -test ./...`; a finding fails
the job. SAST runs through gosec in golangci-lint. All ordinary jobs use read-only
repository permissions and require no tenant credentials.

SDK build and unit tests have no PowerShell dependency. Real-tenant acceptance
tests are explicitly configured and use `TestAcc`; selected scenarios can retain
existing PowerShell comparisons. Standalone discovery/research workflows are removed.

Release Please now uses the Go release type. Tag/release publication remains disabled
with `skip-github-release` until QUAL establishes complete coverage and release readiness;
release-note PRs can still be prepared. This is independent of upstream PowerShell
versioning. No first-supported-release claim follows from these foundation checks.

The SDK entry point is `github.com/deploymenttheory/go-sdk-msteams/msteams`. Keep public
client code and its tests in `msteams/`; repository-root files are project metadata and
configuration. Examples import the SDK subpackage.
