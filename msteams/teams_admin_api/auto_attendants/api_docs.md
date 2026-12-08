# Auto attendants

Use `sdk.TeamsAdminAPI.AutoAttendants` for Teams auto attendants. Operations
use the shared client/auth/transport controls through the ConfigAPI backend
and need no PowerShell runtime. Constructing the root client or this service
performs no network I/O.

| Resource method | PowerShell command | Wire operation | Declared successful statuses |
| --- | --- | --- | --- |
| `List(ctx, options)` | `Get-CsAutoAttendant` | GET `/Teams.VoiceApps/auto-attendants[?First=&Skip=&ExcludeContent=&NameFilter=&SortBy=&Descending=&IncludeStatus=]` | 200 |
| `ListAll(ctx, options, limits)` | Explicit SDK traversal | Repeated list GETs using `First` and advancing `Skip` by returned item count | 200 per page |
| `GetById(ctx, identity)` | `Get-CsAutoAttendant -Identity` | GET `/Teams.VoiceApps/auto-attendants/{identity}` | 200 |
| `GetStatusById(ctx, identity, options)` | `Get-CsAutoAttendantStatus` | GET `/Teams.VoiceApps/auto-attendants/status/{identity}[?includeResources=]` | 200 |
| `Create(ctx, settings)` | `New-CsAutoAttendant` | POST `/Teams.VoiceApps/auto-attendants` | 200, 201 |
| `UpdateById(ctx, identity, settings)` | `Set-CsAutoAttendant` | PUT `/Teams.VoiceApps/auto-attendants/{identity}` | 200, 204 |
| `RefreshById(ctx, identity)` | `Update-CsAutoAttendant` | POST `/Teams.VoiceApps/auto-attendants/{identity}/refresh` | 200 |
| `DeleteById(ctx, identity)` | `Remove-CsAutoAttendant` | DELETE `/Teams.VoiceApps/auto-attendants/{identity}` | 200, 204 |
| `GetTenantInformation(ctx)` | `Get-CsAutoAttendantTenantInformation` | GET `/Teams.VoiceApps/information` | 200 |
| `ListSupportedLanguages(ctx)` | `Get-CsAutoAttendantSupportedLanguage` | GET `/Teams.VoiceApps/information` | 200 |
| `GetSupportedLanguageById(ctx, identity)` | `Get-CsAutoAttendantSupportedLanguage -Identity` | GET `/Teams.VoiceApps/supported-languages/{identity}` | 200 |
| `ListSupportedTimeZones(ctx)` | `Get-CsAutoAttendantSupportedTimeZone` | GET `/Teams.VoiceApps/information` | 200 |
| `GetSupportedTimeZoneById(ctx, identity)` | `Get-CsAutoAttendantSupportedTimeZone -Identity` | GET `/Teams.VoiceApps/supported-timezones/{identity}` | 200 |
| `DraftPrompt(ctx, prompt)` | `New-CsAutoAttendantPrompt` | POST `/Teams.VoiceApps/auto-attendants/prompts/draft` | 200 |
| `DraftMenuOption(ctx, option)` | `New-CsAutoAttendantMenuOption` | POST `/Teams.VoiceApps/auto-attendants/menus/menu-options/draft` | 200 |
| `DraftMenu(ctx, menu)` | `New-CsAutoAttendantMenu` | POST `/Teams.VoiceApps/auto-attendants/menus/draft` | 200 |
| `DraftCallFlow(ctx, flow)` | `New-CsAutoAttendantCallFlow` | POST `/Teams.VoiceApps/auto-attendants/call-flows/draft` | 200 |
| `DraftCallableEntity(ctx, entity)` | `New-CsAutoAttendantCallableEntity` | POST `/Teams.VoiceApps/auto-attendants/callable-entities/draft` | 200 |
| `DraftGroupDialScope(ctx, groupIDs)` | `New-CsAutoAttendantDialScope -GroupScope` | POST `/Teams.VoiceApps/auto-attendants/group-dial-scopes/draft` | 200 |
| `DraftCallHandlingAssociation(ctx, association)` | `New-CsAutoAttendantCallHandlingAssociation` | POST `/Teams.VoiceApps/auto-attendants/call-handling-associations/draft` | 200 |

Every method takes a context and returns the actual Resty response alongside
its value/error. Reads and drafts are replay-safe; create, update, refresh
and delete are never replayed automatically. Any other HTTP status is an
`*client.APIError`; an undeclared success status is `ErrResponse`. Invalid
input fails with `ErrInput` before discovery or credentials are used.

## Complete inventory traversal

`List` returns one page. `ListAll` explicitly collects offset pages through the
same ConfigAPI discovery/authentication path, retaining filters, sort order, `IncludeStatus` and
the initial `Skip`. A nil `First` selects 25; a bound `First` must be positive.
Short pages continue because the server may cap a requested page; an empty page
ends traversal. The caller's options are copied and never advanced in place.

Pass `client.PagingOptions` to bound collection. Only `MaxPages` and `MaxItems`
configure traversal: zero selects 1,000 pages and 100,000 items. Style must be
zero or `OffsetPaging`, Parameter empty and ExpectedStatus zero or 200. The
`client.ListResult[*AutoAttendant]` retains complete preceding pages and the last
HTTP response when a later request, decode or limit check fails. Never treat a
non-nil error as complete success. A page that exceeds `MaxItems` is not appended.

Missing attendant IDs fail decoding; repeated identities within or across
pages fail with `client.ErrContinuationLoop` rather than duplicating inventory.
Traversal is not a transactional snapshot: concurrent attendant changes can make an
offset list inconsistent. Use an appropriate change window and caller context.

## Missing identities and validation

An unknown attendant, language, time zone or dial-scope group is HTTP **404**
with code `100004`. A body the service rejects is HTTP 400 with code `100001`
on create and drafts (`100002` on update); `errorDetails[].ErrorCode` names
the rule, for example `Menu_PromptsMissingForUserActions` or
`CallHandlingAssociation_HolidayDisabled`.

## Building an attendant

The module's `New-CsAutoAttendant*` builders are not local constructors: each
posts its value to a `draft` route, where the service validates and
normalizes it without storing anything. In Go, build `Prompt`, `MenuOption`,
`Menu`, `CallFlow`, `CallableEntity`, `DialScope` and
`CallHandlingAssociation` values directly and pass them to `Create`; use the
`Draft*` methods when you want the service's validation (or a call flow ID)
up front. A call flow ID only links call handling associations to flows, so
any unique GUID you choose works as well as one from `DraftCallFlow`.

`DraftGroupDialScope` accepts existing Entra group IDs and returns a
`DialScope`, whose `GroupDialScope.GroupIDs` contains the selected IDs. The
native [New-CsAutoAttendantDialScope](https://learn.microsoft.com/powershell/module/microsoftteams/new-csautoattendantdialscope)
command uses `-GroupScope -GroupIds` and exposes the nested IDs as
`GroupScope.GroupIds`. Compare these values rather than assuming the Go
and PowerShell objects have identical property names. The returned `Type`
is an observed string, not a package enum.

The dedicated `TestAccAutoAttendantGroupDialScopeDraft` acceptance case uses
the existing tenant-bound empty-group fixture and requires the pinned
PowerShell oracle. It checks one HTTP 200 draft against the independent
native builder, without saving an attendant or changing group members,
assignments, resource accounts or voice settings. The service and aggregate
checks passed in
[run 47436024936](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47436024936)
at `5c7fafc`; the immutable CI guard requires the bound-draft assertion and
exactly one native comparison. This qualifies the selected draft normalization,
not effective dial-by-name routing. Its authored JSON fixture remains distinct
from a captured tenant response.

Enumerations are strings on the wire; use the package constants
(`PromptTextToSpeech`, `ActionTransferCallToTarget`, `DtmfTone1`,
`EntityExternalPstn`, `AssociationAfterHours`, …). Menus that accept caller
input need menu prompts, and an `Automatic` option must be the menu's only
option. Schedules are managed with the schedules service and referenced by
`CallHandlingAssociation.ScheduleID`.

## Settings and updates

`Settings` is the create and update body. Nil fields are omitted; a non-nil
empty list is sent as `[]`. `Create` needs `Name`, `LanguageID`,
`TimeZoneID` and `DefaultCallFlow`; the service picks the language's default
voice when `VoiceID` is nil. As in the module, `AutoRecordingTemplateID`
requires `MainlineAttendantEnabled`, and enabling the mainline attendant
turns `VoiceResponseEnabled` on. No resource account is needed to create an
attendant; associate one with the resource accounts service.

The service replaces the whole attendant on update, as
`Set-CsAutoAttendant -Instance` does. Start from `AutoAttendant.Settings`:

```go
attendant, _, err := sdk.TeamsAdminAPI.AutoAttendants.GetById(ctx, id)
settings := attendant.Settings()
settings.TimeZoneID = &zone
_, _, err = sdk.TeamsAdminAPI.AutoAttendants.UpdateById(ctx, id, settings)
```

`Settings()` copies every writable property, skipping nulls and empty lists;
schedules are carried as the raw objects read. The update reply carries the
attendant.

## Status

`GetStatusById` returns the provisioning status records (a non-nil empty
slice for a healthy attendant). The pinned module's
`Get-CsAutoAttendantStatus` parses these records but never writes them to
the pipeline; the SDK returns them. `IncludeResources` values (for example
`AudioFile`, `DialByNameVoiceResponses`) are sent comma-joined.

## Response fields

`AutoAttendant`, `StatusRecord` and `TenantInformation` type common
properties and keep every property, including nulls and unknown ones such as
`AutoRecordingThread`, in `RawFields`. The module renames tenant information
fields (`DefaultLanguage` → `DefaultLanguageId`, `DefaultTimeZone` →
`DefaultTimeZoneId`, `EnabledFeatures` → `FlightedFeatures`); the SDK keeps
the wire names.

[Manual examples](../../../examples/teams_admin_api/auto_attendants/README.md) provide one program per public remote method. Run from the repository root; authentication is loaded from the ignored `examples/config.local.json`. The examples supply typed inputs and call the selected method once.
