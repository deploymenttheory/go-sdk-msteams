# Teams messaging policies

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `AssignToUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignToGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_messaging_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsMessagingPolicies`. The service runs native Go; PowerShell
8.1.0 is used only by opt-in acceptance comparisons.

All 39 settings from the pinned public New/Set parameter sets have typed
`policy.Field[T]` request fields and nullable read fields. Zero fields omit a
setting, `policy.Set` binds false/empty/zero, and `policy.Null[T]` binds JSON null.
A Force-only update is rejected before authentication. Bound CRUD Force uses the
compiled string representation. Read models preserve unknown properties in
`RawFields` and their complete owned `RawJSON`; marshal returns the received
snapshot. Build write requests from settings rather than modifying a read model.

Identities are explicit (`Global`, `Tag:Name`, or an evidenced scoped identity).
A scoped identity splits at the first slash; the remainder stays one escaped
route segment. `UpdateById` uses the supplied identity in both the route
and request body without reading the policy. It returns the policy sent by the
server, or nil for an empty response such as 204, together with the HTTP response
and error. The HTTP response remains available if decoding fails. To record
original settings or verify persistence, call `GetById` explicitly before
or after the update. Writes never replay automatically.

Grants follow the public wrapper's modern helper, including optional signed
Int32 group Rank. `Assign` requires exactly one scope and omits zero Rank as the
PowerShell wrapper does; `AssignToGroup` can explicitly send zero. Empty policy
names clear a direct assignment. Tenant `Assign` does not expose Force; the
lower-level tenant method maps `forceSwitchPresent`. Group 202 preserves an
operation receipt independently of 204; it does not prove effective assignment.

`TestAccMessagingPolicyReadOnly` reads Global and a filtered collection.
`TestAccMessagingPolicyCRUD` creates a uniquely named unassigned policy with a
non-default description and `AllowGiphy: false`, checks persistence, updates
only its description, checks the omitted Boolean survives, lists, deletes and
verifies both typed GET404 and list absence. Both created/updated reads compare
all 39 getters with the pinned module. Cleanup uses the private recovery
journal. Certificate and client-secret lab runs passed on 2026-11-22.

The service's unit tests use these acceptance responses in `testdata`, including
all typed settings, raw snapshots, CRUD status codes and the actual deleted
resource error. Injected empty authorization/throttling/server errors separately
check request contracts and replay safety for application/delegated sessions.
They do not claim live delegated or assignment qualification.

`TestAccMessagingPolicyGroupAssignment` adds a dedicated empty-group scenario:
two owned messaging policies, group create/update/delete, the service grant,
independent persisted reads and journaled restoration before policy deletion.
Its synthetic offline cleanup responses establish recovery regressions only;
successful tenant assignment is pending until the scenario runs with the configured
private group fixture. No group members or tenant defaults are changed.

See [acceptance details](../../../docs/acceptance/messaging-policy-lab-acceptance.md).
Issue #186 tracks remaining grant/clear persistence, effective behavior, remaining
parameter scenarios, delegated authentication and other clouds still require
qualification. No tenant-wide defaults or existing user/group assignments were
changed by the CRUD acceptance tests.


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
