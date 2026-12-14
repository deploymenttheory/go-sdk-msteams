# Teams Shifts policy

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_shifts_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`TeamsAdminAPI.TeamsShiftsPolicies` implements the public compiled MicrosoftTeams
8.1.0 Get/New/Set/Remove/Grant commands through PolicyRP, independently of the
modern Shifts app policy resource. Construction performs no I/O.

`GetById`, `List` and `ListFiltered` return nullable typed fields plus an
owned complete raw snapshot, including server extensions such as ShiftNoticeMessage.
Lists retain stable Global-first ordering; filters are local Identity/Tag wildcards.
There is no evidenced pagination contract.

Settings are four nullable opaque strings (ShiftNoticeFrequency, ShiftNoticeMessageType,
ShiftNoticeMessageCustom, AccessType), nullable Int64 AccessGracePeriodMinutes and
nullable Boolean EnableScheduleOwnerPermissions. `policy.Field` distinguishes
omission, JSON null, empty strings, false and numeric zero. Pinned setters enforce
no local enum or numeric range; tenant validation remains authoritative. Current
Microsoft documentation describes supported values without changing that baseline
binding contract.

Grant methods support user, group with signed Int32 rank, and tenant default,
including explicit clears. `Assign` requires exactly one scope; the otherwise
unbound compiled Identity parameter set is rejected locally. Request shapes and
errors are contract-tested; grant persistence and effective user behavior remain
unqualified.

Both app auth modes passed Global reads/list and owned CRUD in the authorized lab
on 2026-11-22. The test creates Always/5 minutes/schedule-owner=true, updates only
the grace period to 10, preserves omitted settings, compares all six public getters
with pinned PowerShell twice, lists, deletes and independently verifies absence.
Actual sanitized responses in `testdata` supply unit tests. No assignments or
existing policies change. Recovery is bound to the private `shifts-policy` intent.

Permissions: the tested dedicated Teams Administrator application role, certificate
or client-secret credentials. Delegated credentials, other clouds, locale-specific
filters, explicit-null persistence and effective access behavior need separate lab
qualification; selected tests do not establish whole-ticket/release completion.

Primary sources: pinned TeamsShiftsPolicy and Get/New/Set/Remove/Grant Core classes,
BaseTpm/provider implementations and checked runtime metadata. See
[Microsoft New-CsTeamsShiftsPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamsshiftspolicy?view=teams-ps)
and the repository qualification document.
