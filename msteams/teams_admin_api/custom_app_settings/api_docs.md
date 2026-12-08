# Custom app settings

Use `sdk.TeamsAdminAPI.CustomAppSettings` for the tenant-wide Teams apps
settings, including whether users can interact with sideloaded (custom) apps.
Operations use the shared client/auth/transport controls through the ConfigAPI
backend and need no PowerShell runtime. Constructing the root client or this
service performs no network I/O.

| Resource method | PowerShell command | Wire operation | Declared successful statuses |
| --- | --- | --- | --- |
| `Get(ctx)` | enhanced native document read | GET `/Teams.MiddletierService/tenantWideAppsSettingsGlobal` | 200 |
| `GetSideloadedAppsInteraction(ctx)` | `Get-CsTeamsSettingsCustomApp` public projection | GET the same route; exact-key nullable bool â†’ false | 200 |
| `SetSideloadedAppsInteraction(ctx, enabled)` | enhanced convenience | GET, then PUT the same route | 204 |
| `Update(ctx, UpdateRequest)` | (the PUT the cmdlet sends) | PUT `/Teams.MiddletierService/tenantWideAppsSettingsGlobal` | 204 |

Every method returns the actual Resty response alongside its value/error. `Get`
is replay-safe; PUTs are never replayed automatically. Any other HTTP status is
an `*client.APIError`; an undeclared success status is `ErrResponse`.

## Reading

`Get` returns the whole document: the six `isâ€¦Enabled` switches, the `lobâ€¦`
branding strings, `appAccessRequestConfig` and the per-app `appSettingsList`,
with `RawFields` keeping every property. The cmdlet shows only
`isSideloadedAppsInteractionEnabled`. `GetSideloadedAppsInteraction` reads that
public projection directly, using exact raw-key nullable-bool semantics: missing,
null, wrong-case or malformed scalar values become false as in pinned source.
Unrelated enhanced-document fields cannot prevent that projection. Read/status
errors remain errors and must not be interpreted as a disabled setting.
`Settings.SideloadedAppsInteractionEnabled()` is the corresponding resource helper
when an enhanced document has already decoded successfully.
It reads the canonical raw key when raw fields are present, so an unexpected
uppercase alias cannot change the pinned public output. Native full-document
fields retain Go JSON matching and stricter wrong-type validation; they are an
explicit enhancement beyond the generated DTO/public one-property projection. The list
reflects the service-managed app catalog (thousands of entries in the lab) and
its length can change between reads.

## Writing

`Update` accepts a caller-supplied `UpdateRequest` and sends one PUT. It does not
read or prepare a document. The request is a replacement settings document;
callers provide the fields they want to retain.

`SetSideloadedAppsInteraction` is an explicitly named read/modify/write workflow:
it reads the settings, replaces the selected flag, and submits the document.
It returns the last HTTP response and an error; the two requests are not atomic.
There are no prepared tokens, frozen projections, or lifecycle receipts.

`SetSideloadedAppsInteraction` remains an enhanced convenience with
strict full-document decoding, preserved nested unknown properties and omitted
branding. Set is not yet marked contract-complete or live-qualified.
The earlier authorized lab observation that
an empty app list left managed entries unchanged is not a universal guarantee.

`Update` sends the given document unchanged (nil fields omitted, a nil
`AppSettingsList` sent as `[]`). The `Lobâ€¦` keys use the module's PascalCase
request names. Every list entry needs an `ID`.

The direct public flag projection also uses the private child Get header. The
enhanced full-document `Get`, `Update` and older convenience retain the SDK's
public-name header convention; that convention is a native extension, separately
from exact source request construction. Earlier Get qualification is withdrawn
until this correction has its own reviewed revision-bound replay proof.
