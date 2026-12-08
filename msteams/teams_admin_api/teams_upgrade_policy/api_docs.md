# Upgrade policy

Each native method sends its own API request. Resource creation and updates do not read the policy first, perform read-back, or poll for completion. Call `GetById` separately when you need to inspect stored values.

| Method | Behavior |
| --- | --- |
| `AssignToUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignToGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty successful write can return a nil resource; errors retain the HTTP response, including decoding failures. Mutations are not automatically replayed.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_upgrade_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`TeamsAdminAPI.TeamsUpgradePolicies` implements the five public pinned 8.1.0 Get
and Grant parameter sets through modern ConfigAPI discovery. GetById, List
and ListFiltered preserve full owned snapshots and project Description, Mode,
NotifySfbUsers and Action. Unknown modern fields and shapes remain available raw.
Whitespace filters select the entire collection; Identity/Tag wildcard filtering
and stable Global-first ordering match the mapped helper.

Assign selects exactly one user, tenant or group. AssignToUser,
AssignTenantDefault and AssignToGroup expose the native operations. PolicyName
is a required string argument despite optional PowerShell metadata; empty clears.
Tenant Force is explicit. Group rank is optional signed Int32; Assign omits zero
like the wrapper, while AssignToGroup can explicitly send zero. Accepted group
operations preserve 202 separately from 204; submission does not prove propagation.
Writes never replay and share caller context and identity-bound transport.

A nonnil Assignment.MigrateMeetingsToTeams returns ErrMigrationParameterBinding
before HTTP for either true or false. The pinned public proxy exposes this field
but forwards it to a modern function that cannot bind it. Authenticated pinned
WhatIf comparisons reproduce this defect. Omit it to use native grants. No
successful meeting migration is claimed. PassThru concerns PowerShell output;
hidden dispatch overrides are not SDK authentication or resource settings.

Both app-auth modes passed actual Global Get/List and pinned getter comparisons.
Permanent sanitized service responses feed unit models, reads and filters. Grant
wire tests cover discovery, headers, escaping, Force, signed rank and failure
receipts; grant persistence remains unqualified. There are no public New/Set/Remove
exports for this policy in the baseline. The lab uses its existing Teams
Administrator application; delegated flows and other clouds remain unqualified.
See the [testing guide](../../../docs/guides/testing.md) for source evidence.


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
