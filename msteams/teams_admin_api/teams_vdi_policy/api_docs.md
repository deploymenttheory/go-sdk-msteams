# VDI policy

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_vdi_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`TeamsAdminAPI.TeamsVDIPolicies` implements the nine public pinned 8.1.0 parameter
sets through compiled PolicyRP, with injected scope and no constructor I/O.
GetById/List/ListFiltered retain complete owned response snapshots and
nullable typed getters. Local Identity/Tag wildcard filtering and exact Global-first
ordering follow the compiled provider.

Assign/AssignUser/AssignGroup/AssignTenantDefault preserve compiled scope-specific
casing, null additionalParameters, nullable PolicyName versus explicit empty,
required signed Int32 group rank and tenant Force. Missing/mixed scopes reject
before HTTP; the parameterless source Identity set reports an error and is not a
successful no-op. Group rank zero is sent explicitly. A successful HTTP submission
is distinct from persisted or effective assignment; Grant persistence is unqualified.

Both certificate/client-secret lab modes passed Global read/list and owned CRUD:
both disable flags true and optimization Disabled; sparse Set changes optimization to Enabled and preserves the flags. Each test verifies exact sparse fields, getter persistence, two pinned
PowerShell comparisons, list membership, delete and independent GET404/list absence.
Nine permanent actual sanitized response files feed model/read/filter/full CRUD
units. Fault and source-binding vectors are separate from live server successes.

The lab uses its existing Teams Administrator application. Existing/Global policies
and assignments remain unchanged. Other bind persistence, successful grants,
delegated flows and other clouds need separate qualification. See
the [testing guide](../../../docs/guides/testing.md) for source
and recovery details.
