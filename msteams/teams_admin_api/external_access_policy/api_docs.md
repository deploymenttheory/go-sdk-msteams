# External access policies

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `DeleteById` | One DELETE using the supplied identity. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/external_access_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`Client.TeamsAdminAPI.ExternalAccessPolicies` uses the compiled provider's direct ConfigAPI
protocol for MicrosoftTeams 8.1.0. It shares the selected Teams audience and
client lifecycle. It adds MPACmdlet and per-request correlation/command metadata;
it performs no generated forest discovery or Graph identity lookup.

`policy.Set(value)` binds false, empty strings and numeric values. `policy.Null[T]()`
binds JSON null; a zero `policy.Field[T]` omits the property. Native list fields
use `policy.Strings(...)`: nil field omits, an empty value sends `[]`. Scalars and
full arrays are independent; no service defaults are inserted.

At least one family property must be bound for Update/Patch; Force alone is not
an update. Bound CRUD Force becomes string `"True"`/`"False"`; unbound Force is
absent. Caller code owns confirmation/planning; no implicit PowerShell WhatIf or
interactive prompt is implemented.

CommunicationWithExternalOrgs uses the evidenced numeric Int32 enum; unknown
numeric values remain representable. Null collection fields rejected by the
pinned model are decode errors, with the raw response retained. Assignment
PolicyName nil versus empty and tenant Force Boolean versus CRUD Force string
remain distinct. Group Rank is Int32 with no invented backend range. Assign's
zero/mixed scope rejects locally; it is not a fourth assignment type. Clear,
default/effective-policy and group propagation semantics remain unqualified.

Owned, unassigned create/read/update/list/delete is tested against the lab with
certificate and client-secret authentication, including non-default persistence,
omitted-field preservation, PowerShell comparisons and independent cleanup.
[Fixture-backed CRUD unit tests](service_crud_response_test.go) use those actual
responses. Assignment, effective-policy, delegated and other-cloud behavior
remain unqualified; issue #96 stays open.

An explicitly empty `ListFiltered` pattern is rejected before credentials or HTTP, matching the effective pinned Filter binder. Use `List` for an omitted filter; a whitespace pattern remains a bound wildcard expression.
