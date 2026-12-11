# Client alignment with go-sdk-jamfpro-v2

Research date: **10 December 2026**. This report recommends changes; it does not implement a client migration.

## Recommendation

Adopt **Jamf-style service/client separation and its fluent request API**, alongside Resty v3. Resource methods should validate resource inputs, describe the endpoint/payload/result, and call `s.client.NewRequest(ctx).SetResult(...).Get(...)` or the corresponding verb. The client owns authentication, retries, cancellation, HTTP execution, response handling and decoding. Remove `ReplaySafe`, `DoExpected`, transport-readiness checks and manual response-body decoding from ordinary resource methods.

This is a client-boundary refactor as well as a dependency migration. Keep Microsoft-specific backend routing, token audiences, sparse payloads and partial pagination results behind that boundary. Further useful alignments include an SDK User-Agent, simpler configuration, optional request pacing and safe lifecycle diagnostics.

The immediate Resty target used by Jamf is **`resty.dev/v3 v3.0.0-rc.4`**, still marked as a prerelease. Adoption should therefore be an explicit prerelease dependency decision, or wait for a stable v3 release and repeat the compatibility checks. The API migration is substantial even though most resource logic can remain intact. [Jamf dependencies][J-mod], [Resty release][R-release]

### Evidence and boundaries

| Source | Pinned revision |
|---|---|
| Teams SDK inspected locally | [`9ca22fc7d093f7063e00f1f7e42f7fbc5e1e4a3a`][T-tree] |
| Current Jamf SDK, GitHub `main` at research time | [`93649a15dbde1cbf9630ffb3cb28ed952643c97e`][J-tree] |
| Earlier Jamf baseline named by Teams ADR 0001 | [`25714da557956da9e317f725ca3d22e8818ec77e`][J-baseline] |
| Resty v3.0.0-rc.4 | [`60029bb4d9ec70b042825a825d8ba45f5f67e113`][R-tree] |

The GitHub comparison reports 50 commits between the earlier and current Jamf baselines; this is not a comparison with an unrelated architecture. Teams already documents Jamf-style composition and explicitly makes Resty a public compatibility dependency. [Jamf comparison][J-compare], [Teams ADR][T-adr]

Findings below come from implementation source, supplemented by official release metadata. They describe the pinned versions, not all Jamf services or future Resty releases. Microsoft endpoint support, permissions, and live tenant correctness were not requalified. Suspected reference defects are identified as static findings unless a runtime check is stated.

## 1. Behaviour comparison

**Disposition:** **Aligned** = capability already exists; **Adopt** = useful direct alignment; **Adapt** = useful idea requiring different semantics; **Retain** = keep Teams behaviour; **Defer** = insufficient benefit/evidence for migration now.

| Area | Teams implementation | Jamf implementation | Disposition and effect |
|---|---|---|---|
| HTTP dependency | Resty v2.17.2, public `*resty.Response`. | Resty v3.0.0-rc.4, same response-return convention but a different Go type. | **Adopt, gated:** migrate dependency and public types together; see section 3. [Teams][T-mod] [Jamf][J-mod] |
| Composition | Root client wires Graph and Teams Admin collections around a shared session and backend scopes. | Root wires Classic/Jamf Pro services around one shared transport. | **Aligned:** preserve explicit service wiring and dependency direction. [Teams][T-root] [Jamf][J-root] |
| Request boundary | `client.Client.Do(ctx, Request, result)` plus resource `DoExpected`, readiness checks and manual decoding; Graph Team depends on concrete scope/session behaviour. | Services use `client.Client.NewRequest(ctx)` and a fluent builder. | **Adopt:** services describe a request; the client executes and handles it. Remove `DoExpected` and per-call transport declarations from services. Match the builder pattern without importing Jamf-specific RSQL/token/version requirements into the Teams interface. [Teams][T-http] [Teams][T-response] [Jamf][J-interface] [Jamf][J-builder] |
| Construction | Local validation only. Token acquisition and route discovery are lazy. | `SetupAuthentication` fetches a token during transport construction. | **Retain:** client construction remains usable offline and never prompts or authenticates. A constructor success is not a credential check. [Teams][T-root] [Teams][T-session] [Jamf][J-auth] |
| Configuration | Explicit/env constructors, client-secret JSON loader, copied settings, validated options. Explicit options can replace invalid environment values before final validation. | Explicit/env/file loading and functional options; many transport options simply assign values. Env constructor validates auth before passing transport options. | **Aligned/retain:** preserve Teams validation, copying and precedence. File loading already exists; do not propose adding it. [Teams][T-root] [Teams][T-file] [Teams][T-options] [Jamf][J-options] [Jamf][J-root] |
| HTTP timeout vs operation budget | Default HTTP timeout 30s; logical operation budget 2m includes auth, queueing, attempts and waits. Shorter caller deadline wins. | API timeout 120s; total retry duration optional. Auth uses another Resty client without the configured timeout or caller operation context. | **Retain**, optionally simplify option names. Do not collapse the two distinct Teams controls. [Teams][T-root] [Teams][T-retry] [Teams][T-http] [Jamf][J-transport] [Jamf][J-auth] |
| Retry safety | Every retryable operation declares `ReplaySafe`; other requests default to `ReplayNever`; 3 total attempts by default. | Method-based predicate in the client; services make normal request-builder calls; 3 retries configured, normally up to 4 attempts. | **Adapt:** remove the service-facing replay idiom. Client defaults retry GET/HEAD/OPTIONS; mutations, batch and streams are not retried by default. Documented exceptions belong in backend/client policy, not repeated service flags. [Teams][T-http] [Teams][T-retry] [Teams][T-policyresource] [Jamf][J-retry] |
| Retry statuses and delay | Replay-safe transport errors and 408/429/502/503/504; equal jitter, 500ms base, 30s backoff cap; valid `Retry-After` is not shortened. | Custom predicate includes 408/500/502/503/504 and excludes 429. Wait defaults 2s/30s, scheduled by Resty. | **Retain:** preserve 429 support and full server delay; do not import Jamf's status set as Microsoft's policy. [Teams][T-retry] [Jamf][J-retry] [Jamf][J-defaults] |
| Token handling | Providers isolated by identity/audience/scope; optional one-time noninteractive replacement on 401 only for replay-safe requests, within attempt budget. | Mutex-protected token refresh before expiry; explicit Jamf keep-alive/invalidation endpoints; no equivalent forced 401 refresh path in transport. | **Retain:** Jamf token endpoint semantics cannot be applied to Entra. Local `Close` is cancellation/cleanup, not remote token revocation. [Teams][T-session] [Teams][T-http] [Jamf][J-auth] |
| Concurrency | Default 16 API attempts shared across backends; permit released before retry backoff. | Semaphore only created when explicitly configured; declared recommendation/default constant 5 is not applied. Permit covers the whole executor, including retry waits and success delays. | **Retain:** expose the already-existing `WithMaxConcurrentRequests`; do not change default to 5 solely for Jamf parity. [Teams][T-retry] [Teams][T-http] [Jamf][J-transport] [Jamf][J-defaults] |
| Successful-request pacing | Retry delays and per-operation retry floor; no fixed pace for successful calls. | Optional fixed delay after successful responses; adaptive latency-based delay always wired, capped at 5s. | **Adapt:** optional pre-attempt pacing could help bulk use. A post-success sleep is neither a global start-rate limit nor a replacement for `Retry-After`. [Teams][T-http] [Jamf][J-transport] [Jamf][J-ratelimit] |
| Connection reuse | Fresh Resty wrapper per JSON attempt over the shared `http.RoundTripper`; transport pool is reused. Borrowed transport not closed by SDK. | Long-lived Resty API client and separate auth client; optional custom RoundTripper. | **Retain initially:** wrapper construction does not imply a new TCP/TLS connection. Benchmark before changing ownership/auth isolation. [Teams][T-http] [Teams][T-root] [Teams][T-session] [Jamf][J-transport] |
| TLS and proxies | Explicit proxy, copied verified TLS config, cloned owned transport; opaque transports reject incompatible TLS/proxy options. Default transport does not set `ProxyFromEnvironment`. | Resty's default transport uses environment proxies; explicit proxy/TLS/custom transport and insecure-skip option. | **Adapt deliberately:** retain verified TLS. Document current explicit proxy policy; consider opt-in environment proxy support, not an unnoticed migration side effect. [Teams][T-root] [Teams][T-options] [Jamf][J-options] [Resty][R-construction] |
| Destinations, redirects and cookies | Backend/cloud allowlists; credentials on a private request clone; redirects stopped; API cookie jar disabled. | Base URL override, cookie jar/custom cookies for sticky sessions, auth attached through request middleware. | **Retain:** no generic base URL, cookie or raw-Resty escape hatch that bypasses the Teams trust boundary. [Teams][T-routing] [Teams][T-http] [Jamf][J-transport] [Jamf][J-auth] |
| Headers and User-Agent | Protected global/request headers; request values override defaults. Explicit `WithUserAgent`; no SDK-branded default installed. | Global/per-request headers, configurable SDK-branded default User-Agent. | **Adopt:** a stable Teams SDK User-Agent default, while preserving caller override and keeping management defaults off token requests. Other header features already exist. [Teams][T-options] [Teams][T-diagnostics] [Jamf][J-transport] |
| Errors | Typed, redacted `APIError`, backend codes/IDs, `errors.Is` classifications and separate response metadata. | Typed API error includes method/path/message; parser can retain and log raw service body. Convenience status helpers use direct assertions. | **Adapt:** optional wrapped-error-aware status helpers; retain safe formatting and diagnostic fields. Avoid raw-message logging. [Teams][T-errors] [Jamf][J-errors] |
| JSON and success status | Resource methods call status helpers and decode raw bodies, alongside custom models. | Builder uses `SetResult`; the client executes, validates and decodes the response. | **Adopt:** use `SetResult` and client-owned response handling. Preserve evidenced backend status/body contracts in backend response handling and typed models; remove per-operation `DoExpected` calls. Sparse request serialization remains model-owned. [Teams][T-response] [Teams][T-team] [Teams][T-teammodels] [Teams][T-policymodels] [Jamf][J-buildings] |
| Paging | `List` one page; explicit lazy pager/`ListAll`, URL/token/offset styles, loop/page/item limits and partial results. | Buildings `ListV1` transparently gathers `{totalCount, results}` using zero-based pages, default size 200; service returns nil result on traversal failure. | **Retain:** Graph next links and partial-result contracts are already stronger fits. Do not silently turn `List` into `ListAll`. [Teams][T-pages] [Teams][T-team] [Jamf][J-pages] [Jamf][J-buildings] |
| Binary/multipart | Explicit bounded, non-replayed streaming via net/http; source ownership, close and partial-write contracts; synthetic Resty metadata. | Builder exposes multipart fields/progress and buffered raw-byte GET helpers. | **Retain initially; defer** progress API until needed. Resty v3 supports streams, but ownership/error compatibility must be proved before replacing the transfer path. [Teams][T-transfer] [Teams][T-multipart] [Jamf][J-builder] |
| Logs and tracing | No-op logger by default, caller-owned optional tracer provider, sanitized logical-operation/attempt events. | Production logger by default; raw Resty debug option; API RoundTripper always wrapped with OTel using globals. | **Retain:** optional tracing already exists. If adding HTTP-level tracing, use explicit providers and reviewed attributes; avoid duplicate spans and leaking URLs. [Teams][T-diagnostics] [Teams][T-options] [Jamf][J-transport] [Jamf][J-otel] |
| Endpoint lifecycle | No common `Deprecation`/`Sunset` event or generic server-version preflight in inspected request path. | Response middleware warns on lifecycle headers; transport also caches Jamf server version for lifecycle guards. | **Adapt:** sanitized lifecycle event is useful; retain Microsoft service-specific API versions and avoid a fictitious global Teams server version. [Teams][T-http] [Teams][T-diagnostics] [Jamf][J-transport] |

### Reference behaviour that should not be copied blindly

These are findings about the pinned Jamf source, not claims of production incidents:

- `WithRetryCount(0)` is converted to the default of 3 in transport construction. It does not disable retries. Most time/retry options also lack Teams-style range validation. [Options][J-options], [construction][J-transport]
- A context with **any** deadline skips Jamf's total retry duration, even when the existing deadline is longer. Fixed/adaptive success sleeps use `time.Sleep` and retain the semaphore permit. [Executor][J-transport]
- Adding a Resty retry condition does not replace the default conditions. The `DisableRetry` marker is checked by Jamf's predicate, but built-in retry decisions can bypass that predicate. This is a static composition concern; preserve Teams' single authoritative retry loop and disable Resty retries. [Jamf predicate][J-retry], [marker][J-noretry], [Resty execution][R-request]
- Auth and API are created with separate `resty.New()` calls. Their default cookie jars are separate despite comments suggesting the first auth exchange seeds API sticky sessions. Custom cookies are explicitly applied to both. Auth URL selection also continues to use `AuthConfig.InstanceDomain` when API `WithBaseURL` is overridden. [Auth][J-auth], [API construction][J-transport], [Resty construction][R-construction]
- Error helpers directly assert `*APIError`; wrapping with `%w` breaks those helpers. Cookie values appear in Info-level auth/completion logs, and error parsing logs service text. [Errors][J-errors], [auth][J-auth], [transport][J-transport]

Documentation is not always authoritative: Jamf's retry guide describes 429 retries and a 10s maximum wait, while the inspected predicate excludes 429 and defaults use 30s. Its tracing guide/README describe `EnableTracing`, while the inspected transport installs global-provider OTel instrumentation automatically. Recommendations here follow code. [Retry guide][J-retryguide], [tracing guide][J-otelguide], [retry predicate][J-retry], [defaults][J-defaults], [OTel implementation][J-otel]

## 2. Recommended client design and additions

### Ownership of behaviour

| Owner | Responsibility |
|---|---|
| Resource service | Resource input validation; endpoint, query, headers and typed payload; result target; one request-builder invocation and typed return. |
| Backend client/adapter, bound during construction | Backend route/audience selection, required discovery, protocol headers/envelopes, endpoint response contracts and exceptional retry rules. |
| Shared client/executor | Session/context validation, token acquisition/refresh, HTTP execution, retry eligibility/timing/budget, concurrency, limits, response buffering/closure, error normalization, typed decoding and diagnostics. |
| Models | JSON field representation, omission/null/false preservation and domain validation during decoding. |

The target service dependency is a narrow `client.Client` exposing `NewRequest(ctx)`. Its builder supports Jamf-style `SetHeader`, `SetQueryParam(s)`, `SetBody`, `SetResult` and HTTP verb methods. Keep its execution backend injectable for mocks. Backend identity is fixed at construction; ordinary resource methods do not inspect session state or configure retry policy. Existing constructor signatures can wrap the current scopes during transition, without carrying scope access into the target operation methods. [Jamf request builder][J-builder], [Jamf service][J-buildings]

`DoExpected` is removed from the target service API, rather than hidden behind a renamed per-call helper or `.SetExpectedStatus(...)` requirement. Central response handling validates status before decoding and returns the original response with failures. Backend-specific success codes and optional-body rules belong to the bound adapter; ordinary services supply a result target. This also brings decode failures into the client's observation scope.

Use one client-owned retry mechanism. GET/HEAD/OPTIONS are eligible by default for configured transient failures; writes/batches/streams are ineligible by default. Known read-only POSTs or operations with conditional version locks require backend-level exceptions. Keep those exceptions alongside the relevant backend protocol, not in a global cross-service registry or per-resource `ReplaySafe` declarations. Token rejection replacement follows the same eligibility policy and remains bounded.

| Priority | Change | Exact proposed behaviour and public impact | Effort / risk |
|---|---|---|---|
| 1 | Jamf-style service boundary | Add the request-builder interface/executor; move shared checks, response validation and typed decoding behind it. Convert service operations to normal fluent calls and remove service-facing `ReplaySafety`/`DoExpected`. | Cross-cutting, breaking request/mock boundary; ordinary consumer CRUD calls can keep their signatures apart from Resty v3 types. |
| 1 | SDK-branded default User-Agent | Management requests default to `go-sdk-msteams/<release-version>`; caller global/request User-Agent overrides it. Use a deliberate version source, with a development fallback; do not add an auth request header through management defaults. | Small; observable header change, no service signature changes. |
| 1 | Retry option conveniences | Add `WithRetryCount(n)`, `WithRetryWaitTime(d)`, `WithRetryMaxWaitTime(d)`, `WithTotalRetryDuration(d)` as validated setters over existing `RequestPolicy`. Retry count means **additional attempts**: accept 0..99 and store `MaxAttempts=n+1`. Positive wait/budget values only; final combined policy validation enforces max >= base. Later options win, and `WithRequestPolicy` replaces the complete policy. | Small; additive API, no default/retry-safety changes. Document that total duration also includes auth and queueing. |
| 2 | Safe HTTP-status helper | Add `client.IsStatus(err, status)` implemented with `errors.As` to `*APIError`; match the first APIError in the error tree, including when wrapped or joined with budget errors. Retain existing `errors.Is` credential classifications and raw response access. | Small; additive convenience, not required for v3. |
| 2 | Lifecycle observations | At the shared boundary, detect `Deprecation`/`Sunset` presence and emit a sanitized event with backend/method/status and presence flags. Do not log arbitrary header values, URLs or bodies. | Small/medium; no extra HTTP calls, no service changes. |
| 3 | Optional request pacing | Add `WithMinimumRequestInterval(d)`: zero disables, negative rejected. Shared session controller spaces API attempt start slots, including retries, using context-aware waiting inside the operation budget. Queueing for pace holds no in-flight permit; an actual permit must still be acquired before sending. Check cancellation/closure at both stages. | Medium; additive, disabled by default; affects throughput only when enabled. |
| Defer | Adaptive latency throttling, raw client access | Use the adopted builder over a controlled executor. A raw-Resty escape hatch is not required for Jamf-style service code; latency alone does not establish Microsoft's throttle budget. | Uncertain policy benefit or bypass of shared client controls. |
| Defer | Resty-independent response type | Evaluate only if transport independence is a product goal. A new wrapper/interface changes every public return and mock boundary and needs a documented replacement for body/status/headers/timing/request metadata. A type alias to v3 does **not** restore v2 compatibility. | Large public API decision; not a prerequisite for v3. |

These are proposed interfaces, not currently available methods. Implement the builder/executor once, then convert representative Graph and Admin services before the remaining services. Review optional defaults/pacing separately from that refactor and the v3 compatibility work. Request pacing deliberately differs from Jamf's post-success delay; it is best-effort start spacing within the SDK controller, not a guarantee about remote packet arrival times or server-wide quotas.

## 3. Resty v3 migration and compatibility

### Size of the change

At the pinned Teams revision, **310 tracked Go files import Resty v2**:

| Location | Files |
|---|---:|
| `msteams` production | 214 |
| `msteams` tests | 52 |
| Integration/lab tests | 40 |
| Root `internal` helpers/dependency tests | 4 |
| Manual `examples` | 0 |

Inventory: `git grep -l -F 'github.com/go-resty/resty/v2' HEAD -- '*.go'`. These are affected files, not estimates of method changes or engineering days. Manual examples mostly infer response types, so absence of a direct import does not prove runtime compatibility. Existing docs and dependency checks name Resty v2 too. [Dependency guide][T-development], [dependency compile check][T-dependency]

The old and new `*resty.Response` are distinct types. Explicitly typed callers, function types, mocks and injected implementations must migrate. Most inferred consumer service calls retain their spelling. Changes must include the new builder-based `client.Client`, transfer/pagination response fields, resource methods, backend adapters and test fixtures together. Removing `DoExpected`/`ReplaySafety` and replacing `Do`-based mocks are additional API changes beyond the dependency upgrade. Retain CRUD method names, typed request models and native request counts. [Request boundary][T-http], [transfers][T-transfer], [pager][T-pages], [service][T-team]

### Required changes and traps

| Concern | v2 usage here → required v3 work |
|---|---|
| Module | `github.com/go-resty/resty/v2 v2.17.2` → `resty.dev/v3 v3.0.0-rc.4`; update go.sum and remove v2 only after all imports are migrated. Do not use the historical `github.com/go-resty/resty/v3` path. [Resty][R-mod] |
| Success predicate | `IsSuccess()` → `IsStatusSuccess()`; audit any `IsError()` uses for `IsStatusFailure()`. Preserve backend status contracts within client response handling; v3's failure-state predicate is not a replacement for treating redirects as failure. [Resty][R-response] |
| Body access | v2 `Body()` returns bytes; v3 `Body` is an `io.ReadCloser` field and `Bytes()` reads it. `Bytes()` discards read errors. A blind global rename changes when errors occur. [Resty][R-response] |
| Eager reading and repeat access | `SetResponseBodyUnlimitedReads(true)` forces eager buffering, but has the limit/cleanup issues below. Recommended approach: SDK-owned bounded response middleware, cache bytes before returning, and close on every path. Leave Resty debug/unlimited-read flags off so they do not read ahead. [Resty][R-client] [Resty][R-middleware] |
| Size limit | `SetResponseBodyLimit` remains; `resty.ErrResponseBodyTooLarge` becomes `resty.ErrReadExceedsThresholdLimit`. The isolated runtime probe confirmed built-in limit 4 rejects both 4-byte and 5-byte bodies. Disable that built-in boundary and enforce inclusive `MaxResponseBytes` in SDK middleware with a cap+1 probe. [Resty][R-stream] |
| GET and DELETE payloads | `SetAllowGetMethodPayload(true)` → `SetMethodGetAllowPayload(true)`. Also enable **`SetMethodDeleteAllowPayload(true)`**: v3 otherwise omits DELETE bodies. Teams policy DeleteById sends Identity/optional Force JSON; this is a real wire-compatibility requirement. [Resty][R-client] [Resty][R-middleware] [Teams][T-messaging] |
| Retry ownership | Keep `SetRetryCount(0)` and additionally `SetRetryDefaultConditions(false)` for explicitness. Do not add a second Resty retry engine under Teams' existing operation loop. [Resty][R-request] [Teams][T-http] |
| Timeout composition | Retain `context.WithTimeout(operation, policy.Timeout)` and the copied net/http client timeout. Do not replace them with only Resty's `SetTimeout`: rc.4's request timeout wrapper applies only if context has no existing deadline. [Resty][R-request] [Teams][T-http] [Teams][T-root] |
| Transfer metadata and fixtures | v3 removes response `SetBody`; synthetic buffered metadata needs a populated `Response.Body` and nonnil `Response.Request`. Set `Body = io.NopCloser(bytes.NewReader(content))`; keep `IsRead` false until `Bytes()` fills the cache. Setting only `RawResponse.Body` is insufficient. [Resty][R-response] [Teams][T-transfer] |
| Result decoding | Move typed decoding behind the builder's `SetResult`. It may use the existing JSON decoders inside the client; it need not expose Resty's automatic middleware directly. Preserve model validation, backend empty-body rules and error/response retention while removing manual decoding from services. [Resty][R-middleware] [Teams][T-teamdecode] |
| Pool/lifecycle | `NewWithClient` still accepts the copied HTTP client and uses its transport. Plain construction creates no unconditional worker; `Close` does not close borrowed transport idle connections. Preserve Session's owned/borrowed cleanup and guards. Do not make a pool rewrite a migration prerequisite. [Resty][R-construction] [Resty][R-client] [Teams][T-session] |
| Streaming | Keep the existing net/http transfer/multipart implementation initially. V3's improved `io.Reader` support is an opportunity, not proof that immediate source ownership, cancellation, limits, no replay, and partial writes match this SDK. [Resty][R-middleware] [Teams][T-transfer] [Teams][T-multipart] |
| Compression metadata | V3 can advertise gzip/deflate and removes Content-Encoding/Content-Length after decompression. Check returned raw metadata as well as decoded bytes. Retaining NewWithClient avoids importing Resty's default environment proxy, but does not disable its response middleware behaviour. [Resty][R-response] [Resty][R-construction] |

The following bounded buffering pattern was compiled and exercised against the exact v3 pin in an isolated module; it has **not** been installed or integration-tested as `Scope.attempt`:

```go
// Proposed code in package client; keep the existing guarded HTTP client.
bufferResponse := func(_ *resty.Client, response *resty.Response) error {
    body := response.Body
    defer body.Close()
    content, err := io.ReadAll(io.LimitReader(body, MaxResponseBytes+1))
    if len(content) > MaxResponseBytes {
        err = ErrResponseTooLarge
    }
    if err != nil {
        content = nil // Preserve v2's discarded content on read/size failure.
    }
    response.Body = io.NopCloser(bytes.NewReader(content))
    response.Bytes() // Cache bounded memory for subsequent service reads.
    return err
}

restyClient := resty.NewWithClient(&httpClient).
    SetLogger(quietLogger{}).
    SetRetryCount(0).
    SetRetryDefaultConditions(false).
    SetResponseBodyLimit(0). // SDK middleware below enforces the inclusive cap.
    SetMethodGetAllowPayload(true).
    SetMethodDeleteAllowPayload(true).
    SetResponseMiddlewares(bufferResponse)
r := restyClient.R().SetContext(operation)
r.Header = headers.Clone()
if hasBody {
    r.SetBody(body) // Existing bytes serialized once before the retry loop.
}
response, err := r.Execute(method, destination)
if response != nil && response.Body != nil {
    // Covers setup/decompression failures that bypass response middleware too.
    defer response.Body.Close()
}
// Preserve errors.Is(err, ErrResponseTooLarge) before generic ErrTransport.
// Continue existing context, HTTP status and JSON-result classification.
```

This fragment omits final error/status handling and assumes the existing authenticated HTTP client setup. `SetResponseMiddlewares` deliberately replaces Resty's automatic result/file middleware because this SDK already owns JSON decoding. Resty decompression still precedes it, so the cap bounds decompressed bytes. Keep debug/unlimited-read flags disabled. In particular, response data must be fully buffered/closed before clearing the private token and releasing an in-flight permit. If native body-limit middleware is retained instead, map its new sentinel but also resolve its exact-cap incompatibility. Full service/transport migration remains unimplemented. [Response execution order][R-client], [stream wrappers][R-stream]

### Release approach

1. Add the configuration conveniences independently on v2, if accepted; keep defaults unchanged.
2. Implement the builder/executor and convert representative Graph/Admin services, then migrate the remaining service methods and mocks. Coordinate the v3 changes to execution, transfer metadata and public signatures; avoid publishing an intermediate mixed-v2/v3 API.
3. Run the regression matrix below against the migration; compile all examples and integrations without invoking live API mains. Update ADR 0001 and dependency/consumer upgrade docs.
4. Publish as an explicitly incompatible **v0 minor/pre-release**, with an upgrade note. The newest observed SDK tag is v0.2.0; v0.3.0-rc.1 is a suitable proposed migration release if still unused when publishing. Keep the module import path at v0. If the SDK reaches stable v1+ first, incompatible API changes instead require the corresponding major module/import path. [SDK tag][T-release], [Go module version guidance][G-version]
5. Recheck upstream Resty release status and relevant issues at implementation time. Do not replace the pinned release with a moving branch.

## 4. What a representative service would look like

The recommended target is **Jamf-style request construction with client-owned execution**. These proposed service examples are illustrative and have not been installed or compiled as a migrated SDK. They use `resty.dev/v3` and a new builder-based `client.Client`; the existing SDK does not yet expose this interface.

### Graph Team: before

The existing service mixes its resource description with session checks, a replay declaration, response-status handling and manual decoding. `s.do` calls `client.DoExpected`. [Service][T-team], [helper][T-response], [decoder][T-teamdecode]

```go
// Current package team, using github.com/go-resty/resty/v2.
func (s *Service) GetById(ctx context.Context, id string) (*Team, *resty.Response, error) {
    if err := s.ready(ctx); err != nil {
        return nil, nil, err
    }
    if !identifier.UUID(id) {
        return nil, nil, client.ErrRequest
    }
    req := request(http.MethodGet, "teams", id)
    req.Replay = client.ReplaySafe
    response, err := s.do(ctx, req, http.StatusOK)
    if err != nil {
        return nil, response, err
    }
    value, err := decodeTeam(response.Body())
    return value, response, err
}
```

### Graph Team: proposed Jamf-style service

The service receives a backend-bound client. Constructing that client establishes the Graph route/audience and response handling once. Local UUID validation stays in the service; context/session/auth checks and HTTP result handling are performed when the client executes the request. [Jamf equivalent][J-buildings], [builder pattern][J-builder]

```go
// Proposed fields; public constructor compatibility can be handled during wiring.
type Service struct {
    client client.Client
}

func (s *Service) GetById(ctx context.Context, id string) (*Team, *resty.Response, error) {
    if !identifier.UUID(id) {
        return nil, nil, client.ErrRequest
    }

    var result Team
    response, err := s.client.NewRequest(ctx).
        SetHeader("Accept", "application/json").
        SetResult(&result).
        Get("/v1.0/teams/" + id)
    if err != nil {
        return nil, response, err
    }
    return &result, response, nil
}
```

The UUID validator makes this particular path concatenation safe; services accepting opaque identifiers still escape their path segments. The method supplies no retry setting, expected-status flag, session lookup or response decoder. The client's Graph response handling checks the endpoint's success contract before decoding, including a required body for this GET. `Team.UnmarshalJSON` continues to validate identity and preserve raw fields. Empty/malformed bodies therefore remain errors with the HTTP response available, without additional service code. [Current model requirements][T-teammodels]

The write follows the same pattern:

```go
// Proposed package team, using resty.dev/v3.
func (s *Service) UpdateById(ctx context.Context, id string, settings Settings) (*resty.Response, error) {
    if !identifier.UUID(id) {
        return nil, client.ErrRequest
    }
    return s.client.NewRequest(ctx).
        SetHeader("Content-Type", "application/json").
        SetBody(settings).
        Patch("/v1.0/teams/" + id)
}
```

The client handles this PATCH as a mutation and does not retry it by default. It validates the backend response and returns metadata; no result target means no invented resource. The model continues to preserve explicit false/empty settings. There is one native request and no hidden resource GET. [Current request/model contract][T-team], [settings][T-teamsettings]

### Pagination

`List` constructs query parameters from typed options and uses `SetResult` for the typed page. The shared pagination implementation follows the backend continuation protocol and owns further HTTP calls. `ListAll`/pagers remain explicit, retain loop/page/item bounds and return collected prefixes on error. Resource operation methods stop reading `response.Body()`/`Bytes()` or manipulating session scopes. This adopts the Jamf client/service split while preserving Microsoft's opaque continuations and the existing one-page versus aggregate public distinction. [Current paging contract][T-pages], [Jamf pagination boundary][J-pages]

### Teams Messaging Policy

The policy backend binds direct compiled-policy routes, protocol headers and response rules. Generated ConfigAPI discovery/grants remain a separate backend adapter. Resource methods retain policy identity validation, nullable settings and payload construction, then invoke the same request builder. The following fragment starts after the existing delete identity/payload construction; `endpoint` is the correctly escaped route and `body` contains Identity/optional Force:

```go
// Proposed policy write fragment; SetResult permits a nil resource where
// the bound policy backend defines a successful empty response.
var result *Policy
response, err := s.client.NewRequest(ctx).
    SetHeader("Content-Type", "application/json; charset=utf-8").
    SetBody(body).
    SetResult(&result).
    Delete(endpoint)
return result, response, err
```

DELETE payload permission is configured once in the client, and DELETE is not retried by default. This keeps the method focused on the policy resource and preserves successful empty responses without fabricating a policy. `policy.Field[T]` remains responsible for omission/null/value semantics. `policyrp` may retain shared domain serialization, while HTTP execution, status checks and result decoding move into the bound policy client. [Policy service][T-messaging], [models][T-policymodels], [current resource adapter][T-policyresource], [current protocol transport][T-policytransport]

### Implementation consequence

This change is broader than changing imports or wrapping the existing helpers with fluent names. Add the injectable builder/executor, bind backend behaviour during construction, move response decoding/validation into it, and then remove service-level `ready`/`DoExpected`/replay declarations. Existing errors and edge-case behaviour need a deliberate compatibility audit at that boundary. Shared client tests cover execution policy; service tests assert endpoint/query/payload/result mapping through a mock executor.

## 5. Observable caller impact

### Construction and retry configuration

Current API, compile-checked against the pinned Teams SDK:

```go
func configuredClient(cfg *msteams.AuthConfig, logger *zap.Logger) (*msteams.Client, error) {
    return msteams.NewClient(cfg,
        msteams.WithHTTPTimeout(30*time.Second),
        msteams.WithRequestPolicy(client.RequestPolicy{
            MaxAttempts: 4, Timeout: 90*time.Second,
            BaseDelay: 2*time.Second, MaxDelay: 30*time.Second,
            MaxConcurrent: 5,
        }),
        msteams.WithLogger(logger),
    )
}
```

With the **proposed additive options**, the equivalent configuration would be:

```go
// Illustrative only: these retry convenience functions do not yet exist.
return msteams.NewClient(cfg,
    msteams.WithHTTPTimeout(30*time.Second),
    msteams.WithRetryCount(3), // 3 retries = 4 total attempts; 0 disables retries.
    msteams.WithTotalRetryDuration(90*time.Second),
    msteams.WithRetryWaitTime(2*time.Second),
    msteams.WithRetryMaxWaitTime(30*time.Second),
    msteams.WithMaxConcurrentRequests(5),
    msteams.WithLogger(logger),
)
```

Both spellings configure the same client-owned retry policy; neither enables mutation retries by default. Client creation remains local. The owner calls `sdk.Close()` when finished, and still owns its logger/tracer and any borrowed transport.

### Typed reads, errors, sparse writes and partial paging

These functions use the **current API** and were compile-checked without contacting Microsoft. Imports are `context`, `errors`, `fmt` and the SDK's `msteams`, `auth`, `client`, and Graph `team` packages.

```go
func readTeam(ctx context.Context, sdk *msteams.Client, id string) (*team.Team, error) {
    value, response, err := sdk.GraphAPI.Teams.GetById(ctx, id)
    if err != nil {
        if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
            return nil, err
        }
        if errors.Is(err, auth.ErrForbidden) {
            return nil, fmt.Errorf("team read forbidden: %w", err)
        }
        var remote *client.APIError
        if errors.As(err, &remote) && response != nil {
            // Inspect remote.Codes / RequestIDs explicitly when needed.
            // Formatting err stays redacted; raw response can contain tenant data.
            return nil, fmt.Errorf("team read returned HTTP %d: %w", response.StatusCode(), err)
        }
        return nil, err
    }
    return value, nil
}

func disableTeamMentions(ctx context.Context, sdk *msteams.Client, id string) error {
    enabled := false
    _, err := sdk.GraphAPI.Teams.UpdateById(ctx, id, team.Settings{
        MessagingSettings: &team.MessagingSettings{AllowTeamMentions: &enabled},
    })
    return err // One native PATCH; no hidden read or automatic mutation retry.
}

func collectTeams(ctx context.Context, sdk *msteams.Client) ([]team.Team, error) {
    result, err := sdk.GraphAPI.Teams.ListAll(ctx, team.ListOptions{
        Top: 50, MaxPages: 20, MaxItems: 1000,
    })
    if err != nil {
        return result.Items, fmt.Errorf("team collection incomplete after %d pages: %w", result.Pages, err)
    }
    return result.Items, nil
}
```

These call sites can retain their source after a minimal v3 migration because they infer the response type. The owner of `collectTeams` must treat returned items as partial whenever error is nonnil; this is existing behaviour. Caller contexts still bound the operation, including authentication, queueing and retries. [Team service][T-team], [pager][T-pages], [retry boundary][T-http]

Explicit Resty references do change:

```diff
-import "github.com/go-resty/resty/v2"
+import "resty.dev/v3"

 func responsePayload(response *resty.Response) []byte {
     if response == nil { return nil }
-    return response.Body()
+    return response.Bytes()
 }
```

Both versions require an explicit decision before printing raw payloads. This v3 fragment describes SDK-returned, already-buffered responses; arbitrary raw Resty responses may still have unread bodies/read errors. A mock implementing `Do(...) (*v2.Response, error)` no longer implements the migrated interface. Updating only the import in an application while leaving the SDK on v2 will not bridge that type mismatch.

## 6. Validation and migration acceptance

### Performed for this report

- Read the pinned local client, service/adapters, models, architecture decisions and tests; fetched pinned Jamf client/buildings sources and inspected Resty release/source evidence. Compared current Jamf against the baseline named by ADR 0001.
- Counted tracked Resty imports rather than estimating migration scope from one service.
- Ran the existing offline baseline successfully with Go 1.27.4:

  ```text
  go test -count=1 -run '^(TestUnit|Example)' ./msteams/client ./msteams ./msteams/graph_api/team ./msteams/teams_admin_api/teams_messaging_policy
  ```

- Compile-checked the current-API caller examples separately; no credentials loaded or live API calls made. Proposed resource changes and retry convenience APIs remain illustrative. This is not a passing test result for a migrated SDK.
- Ran an isolated Resty rc.4 probe using the exact tag checkout with the SDK-selected cached `x/net v0.63.0` and `x/text v0.44.0`. All assertions passed. The probe confirmed the lazy-read, exact-cap, DELETE-body and read-error-close hazards, then validated the custom middleware for cap-1/cap/cap+1 plain/gzip bodies, repeated byte reads and body closure. This validates an upstream transport pattern, not the full SDK migration or rc.4's minimum transitive dependency versions.

| Isolated probe | Observed result |
|---|---|
| JSON body length 5, native limit 4, lazy default | Execute succeeds without reading; later Bytes returns 4 bytes and hides the threshold error. |
| Eager native reads, native limit 4 | Length 3 succeeds; lengths 4 and 5 both return the threshold error. |
| Eager read with a non-EOF source failure | Execute returns the read error, but the original body requires an explicit close. |
| DELETE body, payload permission off/on | Empty body without permission; exact JSON payload with permission. |
| Proposed custom bounded middleware, cap 4 | Lengths 3/4 succeed, 5 fails, for plain and gzip; repeated Bytes returns the same data and original bodies close. |

### Required before accepting an implementation

| Area | Required scenarios |
|---|---|
| Service boundary | Service methods contain input validation, request description and typed returns; no DoExpected, replay flags, session checks or manual HTTP decoding. Mock builders delegate through an injectable executor; shared execution tests establish policy once. |
| Wire compatibility | Graph escaped IDs/query and expected 200/204; policy DELETE retains Identity/Force body; omitted/null/false/zero/empty requests; generated discovery/grants preserve their separate envelopes. |
| Retries | Client-inferred GET/HEAD/OPTIONS retries with frozen payload, no default mutation/batch/stream retries; backend exceptions for read-only POST/version locks; zero retries is one attempt; 429/503 `Retry-After` seconds/date/overflow; no shortened server delay; attempt exhaustion and transport errors; per-operation retry floor. |
| Deadlines and auth | Caller deadline shorter **and longer** than operation budget; per-attempt HTTP timeout; auth/queue time included; bounded client-owned 401 replacement for eligible requests; rejected token not replaced with another audience/scope; cancellation during queue/backoff/read. |
| Responses | Client-owned status/body validation and SetResult decoding; correct and unexpected 2xx; redirect rejection; 4xx/5xx typed errors; empty/malformed JSON; repeated byte access; cap-1/cap/cap+1 including gzip; truncated/read-failing body; body close on error. Restore the current exact limit contract rather than accepting v3 off-by-one behaviour. |
| Isolation and lifecycle | Concurrent token/header/result isolation, returned metadata free of bearer tokens, cookie suppression, destination rejection before auth, Close cancellation and owned/borrowed cleanup; no log/trace secrets. |
| Paging | Opaque continuation preserved; headers/query/body frozen; loop and page/item bounds; unexpected page status; transport/decode failure retains collected prefix/last response; List never aggregates implicitly. |
| Transfers | Streaming reaches server before source finishes; exactly-once source close including validation/early response; cancellation unblocks reader; no replay; bounded download and partial writes; synthetic v3 metadata supports repeat reads. |
| Additive conveniences | Options compose in order with whole-policy replacement; invalid ranges rejected; User-Agent override; status helper handles wrapped/joined error; lifecycle events sanitized; disabled pacing adds no delay and enabled pacing remains cancellable without holding a permit while waiting. |

Useful existing coverage includes retry/deadline tests in `msteams/client/retry_test.go`, routing/size/response tests in `transport_test.go`, streaming tests in `transfer_test.go`, and partial-result tests in `pagination_test.go`. Root diagnostics/transport-option tests cover redaction and borrowed configuration. Their presence and the baseline run reduce uncertainty, but new v3-specific cases above are still needed. [Client tests][T-clienttests], [root diagnostics tests][T-logtests]

After focused checks, run the repository's documented build, vet, offline unit/example, race, lint, dependency and example-build checks on the supported platforms. Compile integration/lab packages; do not substitute unconfigured tenant tests for successful acceptance. Live qualification, if later performed, should record the actual cloud/auth flow and backend operations exercised. [Development checks][T-development]

## 7. Suggested implementation order

1. **Adopt the Jamf-style client boundary as the target.** Define the injectable request builder and central execution/response contract. Remove the assumption that services must declare execution policy.
2. **Convert Graph Team and Teams Messaging Policy first.** Demonstrate reads, a bodyless PATCH result, a DELETE body/optional policy result and explicit paging. Move existing session/status/decode/retry work into their bound clients, then migrate the remaining services and mocks.
3. **Coordinate the Resty v3 migration.** Address DELETE payloads, bounded buffering, synthetic metadata and public response types. Keep changes reviewable in stages, and publish the combined incompatible API only after regression checks. Confirm prerelease/stable dependency policy before publication.
4. **Add configuration conveniences and diagnostics** in separate reviewable changes, with no unrelated retry/default changes.
5. **Assess optional pacing separately** using bulk-operation needs and recorded throughput/throttling; do not enable Jamf's adaptive latency delay by default.

Expected result: service code follows the Jamf approach, with resource request construction in services and client behaviour in the client. Resty v3 compatibility, Microsoft backend rules and public consumer impact remain explicit parts of the migration.

## Sources

External code links are pinned. Relative local links refer to the Teams files inspected at the revision above and remain convenient when reading this report in the repository. Release/docs guidance is identified separately.

[T-tree]: https://github.com/deploymenttheory/go-sdk-msteams/tree/9ca22fc7d093f7063e00f1f7e42f7fbc5e1e4a3a
[T-release]: https://github.com/deploymenttheory/go-sdk-msteams/tree/v0.2.0
[T-mod]: https://github.com/deploymenttheory/go-sdk-msteams/blob/9ca22fc7d093f7063e00f1f7e42f7fbc5e1e4a3a/go.mod
[T-adr]: ../decisions/0001-client-and-service-composition.md
[T-root]: ../../msteams/client.go
[T-file]: ../../msteams/config/file.go
[T-options]: ../../msteams/transport_options.go
[T-session]: ../../msteams/client/session.go
[T-http]: ../../msteams/client/transport.go
[T-retry]: ../../msteams/client/retry.go
[T-routing]: ../../msteams/client/routing.go
[T-errors]: ../../msteams/client/errors.go
[T-response]: ../../msteams/client/response.go
[T-pages]: ../../msteams/client/pagination.go
[T-transfer]: ../../msteams/client/transfer.go
[T-multipart]: ../../msteams/client/multipart.go
[T-diagnostics]: ../../msteams/client/diagnostics.go
[T-team]: ../../msteams/graph_api/team/service.go
[T-teamdecode]: ../../msteams/graph_api/team/decode.go
[T-teammodels]: ../../msteams/graph_api/team/models.go
[T-teamsettings]: ../../msteams/graph_api/team/settings.go
[T-messaging]: ../../msteams/teams_admin_api/teams_messaging_policy/service.go
[T-policymodels]: ../../msteams/teams_admin_api/teams_messaging_policy/models.go
[T-policyresource]: ../../msteams/teams_admin_api/internal/policyrp/resource.go
[T-policytransport]: ../../msteams/teams_admin_api/internal/policytransport/client.go
[T-development]: ../guides/development.md
[T-dependency]: ../../internal/dependencycheck/dependencies_test.go
[T-clienttests]: ../../msteams/client/retry_test.go
[T-logtests]: ../../msteams/diagnostics_test.go
[J-tree]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/tree/93649a15dbde1cbf9630ffb3cb28ed952643c97e
[J-baseline]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/tree/25714da557956da9e317f725ca3d22e8818ec77e
[J-compare]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/compare/25714da557956da9e317f725ca3d22e8818ec77e...93649a15dbde1cbf9630ffb3cb28ed952643c97e
[J-mod]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/go.mod
[J-root]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/jamfpro.go
[J-options]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/with_options.go
[J-interface]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/interface.go
[J-builder]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/request_builder.go
[J-transport]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/transport.go
[J-auth]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/auth.go
[J-retry]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/retry.go
[J-defaults]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/defaults.go
[J-ratelimit]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/ratelimit.go
[J-noretry]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/no_retry.go
[J-errors]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/errors.go
[J-pages]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/pagination.go
[J-buildings]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/jamf_pro_api/buildings/crud.go
[J-otel]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/jamfpro/client/otel.go
[J-retryguide]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/docs/guides/timeouts-retries.md
[J-otelguide]: https://github.com/deploymenttheory/go-sdk-jamfpro-v2/blob/93649a15dbde1cbf9630ffb3cb28ed952643c97e/docs/guides/opentelemetry.md
[R-tree]: https://github.com/go-resty/resty/tree/60029bb4d9ec70b042825a825d8ba45f5f67e113
[R-release]: https://github.com/go-resty/resty/releases/tag/v3.0.0-rc.4
[R-mod]: https://github.com/go-resty/resty/blob/60029bb4d9ec70b042825a825d8ba45f5f67e113/go.mod
[R-construction]: https://github.com/go-resty/resty/blob/60029bb4d9ec70b042825a825d8ba45f5f67e113/resty.go
[R-client]: https://github.com/go-resty/resty/blob/60029bb4d9ec70b042825a825d8ba45f5f67e113/client.go
[R-request]: https://github.com/go-resty/resty/blob/60029bb4d9ec70b042825a825d8ba45f5f67e113/request.go
[R-response]: https://github.com/go-resty/resty/blob/60029bb4d9ec70b042825a825d8ba45f5f67e113/response.go
[R-stream]: https://github.com/go-resty/resty/blob/60029bb4d9ec70b042825a825d8ba45f5f67e113/stream.go
[R-middleware]: https://github.com/go-resty/resty/blob/60029bb4d9ec70b042825a825d8ba45f5f67e113/middleware.go
[G-version]: https://go.dev/doc/modules/version-numbers
