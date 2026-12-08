# Teams Shifts app policy

Each native method sends its own API request. Resource creation and updates do not read the policy first, perform read-back, or poll for completion. Call `GetById` separately when you need to inspect stored values.

| Method | Behavior |
| --- | --- |
| `ListFiltered` | One collection GET and local identity filtering. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `UpdateById` | One sparse PUT using the supplied identity and bound settings; returns the initiating HTTP response. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty successful write can return a nil resource; errors retain the HTTP response, including decoding failures. Mutations are not automatically replayed.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_shifts_app_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`TeamsAdminAPI.TeamsShiftsAppPolicies` implements the public MicrosoftTeams 8.1.0
Get/Set Functions. CmdletConfig maps them to modern Get/Set-CsConfigurationModern.
Compiled classes with additional verbs are not public baseline exports for this
resource and do not determine its API family.

`GetById` reads one identity, `List` reads the bare array and stably orders
Global first, and `ListFiltered` applies the public wrapper's local Identity/Tag
wildcards. Blank filter selects all. Discovery and X-MS-Target-Uri use the shared
modern client; Filter is never invented as a server query.

GET requires HTTP200; PUT requires HTTP204 and has no response model. Errors retain
HTTP metadata; writes never replay. Construction performs no discovery or auth.
The read model retains nullable Identity/Boolean plus complete owned RawFields and
RawJSON, including unknown metadata. Context cancellation is preserved.

Both certificate/client-secret modes passed Global read/list and a journaled
Boolean toggle/restoration on 2026-11-22. The original value is required non-null,
journaled before PUT, compared with PowerShell before/after/restoration and
independently read back after recovery. Its CI reads and writes share the tenant
write lock. Recovery kind `shifts-app-configuration` restores only this Boolean on
Global. Actual sanitized bodies and the empty204 receipt supply unit fixtures.
No create/delete semantics or effective location behavior is claimed.

The tested permission is the dedicated Teams Administrator application role.
Delegated modes, other clouds, additional identities, identity-only persistence
and effective location behavior need separate qualification.

Primary sources: pinned public proxy Functions, CmdletConfig, modern merged helpers
and generated Get/Set-CsConfiguration methods. Current reference:
[Microsoft Set-CsTeamsShiftsAppPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/set-csteamsshiftsapppolicy?view=teams-ps).
