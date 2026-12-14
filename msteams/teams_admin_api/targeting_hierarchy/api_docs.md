# Targeting hierarchy

`sdk.TeamsAdminAPI.TargetingHierarchy` owns the tenant's singleton operational
hierarchy. `NativeV1()` and `NativeV2()` expose independent resource primitives;
`UploadCSV`, `GetOperationById` and `Delete` expose the three pinned public command workflows.
`Version("1")` and `Version("2")` select service protocols; zero selects v1.
These names are independent of PowerShell release numbers.

| Native resource | Available operations | Contract boundary |
|---|---|---|
| Targeting v1 | ImportCSV, GetOperationById, Delete | Singleton update/import, status read and delete; no standalone hierarchy Create/Get/List established |
| Hierarchy v2 | Create, GetById, DeleteById, ImportCSV, GetOperationById | `Create` returns the saved singleton JSON and the original POST response. `GetById` and `DeleteById` use the tenant ID bound to the SDK session. |

V2 tenant paths and create body use the canonical GUID from the immutable client
session, with the evidenced `Operational Hierarchy` name. Callers cannot substitute
a tenant ID per operation. Configure a GUID tenant rather than a domain alias for
v2. Operation IDs remain opaque and escaped as one path segment; v1 requestId is
an encoded query value. Blank status selectors use latest. `Create` reads the
hierarchy back through `GetById` after an empty success. Both methods return raw
JSON for the hierarchy. Successful HTTP handling follows
the pinned helpers' 2xx behavior; status/import models must still decode correctly.

`CSV` takes ownership of its `io.ReadCloser` immediately on import/upload,
including validation, cancellation, unavailable profile and failed preparation.
It closes the body exactly once; `Close` must unblock `Read`. Supply a positive
`MaxBytes` for the whole multipart wire payload including framing. This is a
caller budget, not a claimed server maximum. Filename becomes a portable basename.
Bytes are streamed unchanged in `csvFile`, with the pinned `application/json`
part type. The SDK performs no CSV parsing, conversion or full-file buffering.

Native ImportCSV sends just that import. Composed UploadCSV selects v1 directly,
or for v2 reads the bound tenant hierarchy, creates only after a received 404,
then imports. All other failed reads stop. Local input/profile failures close the
source before a possible write. A CSV source read error while streaming can occur
after preparation or partial transmission. `UploadCSV` returns the native
`ImportResult`, the latest HTTP response, and an error. Callers decide how to
reconcile partially completed writes. V1 may omit requestId; v2 needs a
nonblank string id for a usable handle. Missing/invalid v2 id returns ErrDecode
with response/partial data, rather than fabricating an HTTP 400. Unknown response
map fields remain available, including shapes the pinned string dictionary rejects.

Create/import/delete are sent once. A timeout/failed response can leave remote
state and requires explicit reconciliation. The SDK never repeats a write,
deletes the singleton as compensation, restores prior contents, or polls silently.
GetOperationById performs one read; Graph's 31-second poll interval does not apply here.

Native status models retain raw timestamps/status, nullable fields, nested JSON
error text and future data. DecodeErrors explicitly interprets v1 error JSON.
`GetOperationById` returns `Operation.Retail` or `Operation.Hierarchy` with the
actual version-specific resource. Status strings remain unchanged, including future
values. Native errors and timestamps stay available without a normalized display
state, grouped diagnostic text, or workflow ledger. The HTTP response is separate.

Targeting v1 uses the commercial retail audience, including GCC's distinct retail
request origin. Hierarchy v2 uses the hierarchy origin and chatsvcagg audience.
Only the versioned closed cloud maps are enabled: targeting commercial/GCC,
hierarchy commercial. Fixed namespaces are enforced before token acquisition.
No ConfigAPI discovery/header, Graph/ConfigAPI token substitution, arbitrary
special-service override or commercial fallback is used. Unsupported local maps
are not evidence of remote service denial. Native providers use exact resource
`/.default` scopes; other services' explicit delegated scopes are not introduced.

The hierarchy guide requires a Teams service administrator for upload. Exact
per-operation grants, application eligibility, cloud feature deployment and role
enforcement remain unqualified. A valid token does not prove any of them. See
[unit tests](service_test.go)
and [unit tests](service_test.go).
Tenant import/delete require a separately reviewed singleton backup/restore
procedure; the prepared lab cases are read-only and unrun.
