# App catalog

Use `sdk.GraphAPI.AppCatalog` to list, publish, update and remove apps through
Graph `/v1.0/appCatalogs/teamsApps`, following the pinned compiled TeamsApp
commands. Constructors perform no authentication or network I/O.

| Method | Public source command | HTTP operation | Accepted statuses |
| --- | --- | --- | --- |
| `List` / `ListAll` / `NewPager` | `Get-TeamsApp` | GET collection; explicit aggregation follows trusted continuation | Any 2xx, then decode collection |
| `Create` | `New-TeamsApp` | POST collection, application/zip bytes | Any 2xx, then decode nullable app |
| `UpdateById` | `Set-TeamsApp` | PUT app ID path, application/zip bytes | Any 2xx, no model decode |
| `SubmitVersion` | Documented Graph app version update | POST `{id}/appDefinitions[?requiresReview=true|false]`, application/zip bytes | 201 for review, 204 for immediate publication |
| `WithdrawVersion` | Documented Graph review withdrawal | DELETE `{id}/appDefinitions/{definitionId}` | 204 |
| `DeleteById` | `Remove-TeamsApp` | DELETE app ID path | Any 2xx, no model decode |

These are HTTP acceptance rules, not proof of publishing completion, persistent
state or deletion. A malformed accepted response retains its receipt and reports
`client.ErrDecode`. After an empty synchronous Create response, the SDK reads
the manifest ID from the uploaded package and resolves the organization's catalog
entry by its external ID. Never replay an accepted/uncertain
write blindly, including after a decoding failure. Uploads and deletion are never
replayed automatically. Reads use the native shared replay-safe policy.

`List` returns one page and its next link. `ListAll` explicitly collects every page;
`NewPager` lets the caller advance pages. `Create` sends the upload once and retains
its response even if looking up the catalog app fails.

## Nullable response shape

This unreleased API corrects `TeamsApp.ID` from `string` to `*string`, and
`NewPager`/`List` entries from `TeamsApp` to `*TeamsApp`. A null row remains nil;
a nonnull model can have nil, empty or whitespace ID. Consumers must check both
the row and ID before reading or using an identity. Required safe mutation-ID
validation remains separate and unchanged.

All four source string fields preserve nullability and source primitive coercion.
Numbers become their exact JSON lexemes, including large opaque identifiers,
fractions and exponents; no float64 conversion occurs. Booleans become lowercase
text. Case aliases are accepted; scalar duplicates use the last wire value.
`RawFields` preserves the original document as a native extension, separately
from these projected fields; it never selects which case alias wins.

The resource-local page decoder follows case-insensitive `value` and
`@odata.nextLink` matching. Repeated collection aliases append arrays in wire
order; null resets the collection and a later array starts a new one. Missing/null
collections fail rather than reporting empty success. Whitespace-only continuation
text ends traversal; all other continuation values pass the existing trusted
operation/origin, cycle and paging bounds. Native partial items and the last
response remain available on failure; the source buffers every page before
emitting any output. An explicit native `Paging.ExpectedStatus` can narrow the
otherwise any-2xx read rule.

## Filters and packages

The four filters retain the source order: id, externalId, displayName,
distributionMethod. Whitespace-only values are omitted, including whitespace-only
control strings. Mixed controls remain data encoded by the query builder. The
SDK doubles literal OData quotes; source leaves them undoubled. Neither behavior
relaxes mutation path or continuation trust checks.

`CreateRequest.DistributionMethod` is required and must be organization in any
letter case. Source metadata is mandatory, its CLR default is null, and no
organization default is inferred. Omission, null and empty fail source binding;
other nonempty values bind but the processing body rejects them. The SDK rejects
unsupported values locally before authentication.

The source's required Path maps to caller-owned file I/O and `Package` bytes;
compiled examples retain that boundary. A nil package means omitted input and
fails locally. An explicit nonnil empty slice represents a loaded zero-length
file and is sent unchanged as application/zip, as the source permits. This does
not establish that Graph accepts an empty package. Required mutation IDs still
reject blank/control/path-navigation inputs. The dedicated lab's historical 403 results
are denials, not successful lifecycle qualification.

See [unit tests](service_test.go).

## Authorization and current protocol

Application catalog reads have documented AppCatalog.Read.All support. Current
publish/delete/update documentation instead requires delegated prerequisites
and marks application access unsupported. The pinned Set PUT is a separate
legacy source operation from the currently documented appDefinitions POST;
that newer permission table does not prove the legacy PUT's current auth support.
See the [sourced permission and protocol table](../../../docs/guides/app-catalog-permissions.md)
for operation-specific guidance. The SDK acquires no new consent/role and does
not switch identity or protocol automatically.

## Submit a version with the documented Graph API

`SubmitVersion(ctx, catalogAppID, VersionRequest)` explicitly uses
`POST /v1.0/appCatalogs/teamsApps/{id}/appDefinitions` as documented by
[Microsoft Graph](https://learn.microsoft.com/en-us/graph/api/teamsapp-update?view=graph-rest-1.0)
(reviewed 2026-12-08). Use the ID from the catalog, not the manifest's external
ID. The organization app must already exist. This method leaves the legacy
`UpdateById` PUT behavior unchanged and never switches protocol automatically.

`VersionRequest.Package` is the ZIP sent without transformation. Nil is unbound
input; Graph validates a supplied package. `RequiresReview` nil omits the query,
a pointer to false sends `requiresReview=false`, and true sends
`requiresReview=true`. Review submission requires HTTP 201 and a non-null
`AppDefinition` with an ID; the typed version/publishing state and original
`RawFields` remain available. A submitted state is not approval. The default
and explicit-false publication paths require HTTP 204. An empty response is
resolved by the version in the uploaded manifest and the app's catalog ID.
Unexpected success statuses and malformed accepted bodies retain their HTTP
receipts with `ErrResponse` or `client.ErrDecode`; reconcile before resubmitting.

This operation supports delegated organizational access only. Application mode
returns `auth.ErrUnsupportedOperationMode` before acquiring a token. Graph still
checks AppCatalog.Submit or the documented higher permission and a Teams Service
administrator or higher role. No role, consent or delegated login is created.
Microsoft documents this operation for the global, US Government L4 and L5
services, excluding China; no live cloud qualification is asserted here.

The upload is sent once, including on 401, 429 and 503; there is no identity
fallback, legacy PUT fallback, invented polling route or mutation replay.
The [compiled example](example_test.go) illustrates review submission. The
[version response fixture](testdata/version_submitted.json) is authored from the
published response shape and explicitly includes a synthetic future field.
It is not a live capture. The configured app-only lab cannot qualify this
operation; delegated access, an owned organization app package/version and
independent cleanup remain outstanding under #191.

`WithdrawVersion(ctx, catalogAppID, definitionID)` removes a submitted,
not-yet-approved definition using the [documented review-withdrawal route](https://learn.microsoft.com/en-us/graph/api/teamsapp-delete?view=graph-rest-1.0).
Use the definition ID returned by review submission. It requires delegated mode
and HTTP 204, preserves failures/receipts and never replays or falls back to
parent-app deletion. Graph enforces review state; AppCatalog.Submit permits
withdrawal only for definitions still in review. This explicit operation is
available for controlled cleanup; it is never invoked automatically on an
uncertain submission outcome.
