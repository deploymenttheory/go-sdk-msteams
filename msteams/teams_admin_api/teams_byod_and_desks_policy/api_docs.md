# Teams BYOD and desks policy

Each native method sends its own API request. Resource creation and updates do not read the policy first, perform read-back, or poll for completion. Call `GetById` separately when you need to inspect stored values.

| Method | Behavior |
| --- | --- |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `Create` | One POST; returns the actual policy body when present and the initiating HTTP response. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty successful write can return a nil resource; errors retain the HTTP response, including decoding failures. Mutations are not automatically replayed.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_byod_and_desks_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`TeamsAdminAPI.TeamsBYODAndDesksPolicies` implements the public compiled
MicrosoftTeams 8.1.0 Get/New/Set/Remove/Grant-CsTeamsBYODAndDesksPolicy
commands through PolicyRP (`/Skype.Policy/configurations/TeamsBYODAndDesksPolicy`).
Construction performs no I/O.

`GetById`, `List` and `ListFiltered` return the nullable typed
`DeviceDataCollection` string plus an owned complete raw snapshot, including server
fields such as Key, ConfigMetadata and ConfigId. Lists keep a stable Global-first
order; filters are local Identity/Tag wildcards. There is no evidenced pagination
contract.

The only setting is the nullable opaque string `DeviceDataCollection`. The pinned
New and Set cmdlets bind it as `System.String` with no enum; the lab Global value
is `Enabled`, an owned policy accepted `Disabled`, and tenant validation stays
authoritative. `policy.Field` distinguishes omission, JSON null and empty strings.

`Create` sends one POST; `UpdateById` sends one sparse PATCH.
The supplied identity is used directly in the route and request body. Both return
the server resource, or nil for an empty response, with HTTP response metadata
retained on errors. Reads and verification are separate caller operations. An empty Set
or Force alone is rejected before authentication. Optional Force keeps the
compiled string encoding. DELETE includes its compiled Identity/control body.
Mutations never replay automatically; all methods preserve caller context.

The service sends through the shared compiled policy transport
(`internal/policytransport`) and reuses the shared PolicyRP identity, body and
decode helpers; its route is bound to the single `TeamsBYODAndDesksPolicy`
configuration name in this package.

Grant methods support user, group with signed Int32 rank, and tenant default,
including explicit clears, through the shared compiled policy-assignment routes
(`users/{id}/policies`, `groupPolicyAssignments/{id}/policyTypes`,
`tenants/policies`) and the shared `policy.Assignment` model. `Assign` requires
exactly one scope; the otherwise unbound compiled Identity parameter set is
rejected locally. Request shapes and errors are contract-tested; grant
persistence and effective user behavior remain unqualified.

Both app auth modes passed Global read/list/filter and owned CRUD in the
authorized lab on 2026-11-23. The test creates `DeviceDataCollection=Disabled`,
updates it to `Enabled`, requires every other returned field to stay unchanged,
compares the public getter with pinned PowerShell twice, lists, deletes and
independently verifies GET 404 and list absence. Sanitized responses in
`testdata` supply the unit tests. No assignments or existing policies change.
Recovery is bound to the private `byod-and-desks-policy` intent.

Permissions: the tested dedicated Teams Administrator application role, with
certificate or client-secret credentials. Delegated credentials, other clouds,
locale-specific filters, explicit-null persistence, grants and effective device
data collection behavior need separate lab qualification.

Primary sources: pinned TeamsBYODAndDesksPolicy and Get/New/Set/Remove/Grant
Core cmdlet classes, BaseTpm provider implementations and checked runtime
metadata. See [Microsoft New-CsTeamsBYODAndDesksPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamsbyodanddeskspolicy?view=teams-ps)
and the repository qualification document.

The direct-update refactor was verified offline. Historical tenant results above
predate this change; no live acceptance run was performed for the refactor.
