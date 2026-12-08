# Teams meeting policies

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
| `Create` | One POST; returns the actual policy body when present and the initiating HTTP response. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty successful write can return a nil resource; errors retain the HTTP response, including decoding failures. Mutations are not automatically replayed.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_meeting_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsMeetingPolicies`. The service runs native Go; PowerShell
8.1.0 is used only by opt-in acceptance comparisons.

All 123 settings from the pinned public New/Set parameter sets have typed
`policy.Field[T]` request fields and nullable read fields. Zero fields omit a
setting, `policy.Set` binds false/empty/zero, and `policy.Null[T]` binds JSON null.
A Force-only update is rejected before authentication. Bound CRUD Force uses the
compiled string representation. Read models preserve unknown properties in
`RawFields` and their complete owned `RawJSON`; marshal returns the received
snapshot. Build write requests from settings rather than modifying a read model.

Identities are explicit (`Global`, `Tag:Name`, or an evidenced scoped identity).
A scoped identity splits at the first slash; the remainder stays one escaped
route segment. Update returns the server resource, or nil for an empty response.
The HTTP response is retained on decode and remote errors. Writes never replay
automatically. Reads and verification are separate caller operations.

Grants follow the public wrapper's modern helper, including optional signed
Int32 group Rank. `Assign` requires exactly one scope and omits zero Rank as the
PowerShell wrapper does; `AssignToGroup` can explicitly send zero. Empty policy
names clear a direct assignment. Tenant `Assign` does not expose Force; the
lower-level tenant method maps `forceSwitchPresent`. Group 202 preserves an
operation receipt independently of 204; it does not prove effective assignment.

`TestAccMeetingPolicyReadOnly` reads Global and a filtered collection.
`TestAccMeetingPolicyCRUD` creates a uniquely named unassigned policy with a
non-default description and `AllowIPVideo: false`, checks persistence, updates
only its description, checks the omitted Boolean survives, lists, deletes and
verifies both typed GET404 and list absence. Both created/updated reads compare
all 123 getters with the pinned module. Cleanup uses the private recovery
journal. Certificate and client-secret lab runs passed on 2026-11-22.

The service's unit tests use these acceptance responses in `testdata`, including
all typed settings, raw snapshots, CRUD status codes and the actual deleted
resource error. Injected empty authorization/throttling/server errors separately
check request contracts and replay safety for application/delegated sessions.
They do not claim live delegated qualification. The dedicated empty-group
workflow also passed in
[run 47426328243](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47426328243)
at `2513e59`: six independent group comparisons, four cleaned service entries
and zero unresolved cleanup. Ordinary regressions retain all 16 verified group
responses, including the native empty-204 receipt. The
[typed group-grant example](example_test.go) keeps that receipt separate from
persisted configuration and from HTTP202 acceptance.

See [qualification details](../../../docs/acceptance/meeting-policy-lab-acceptance.md).
Issue #186 tracks remaining user/tenant grants, effective behavior, parameter
scenarios, delegated authentication and other clouds. The group proof qualifies
only its owned empty-group configuration; no tenant-wide defaults, group members
or existing assignments were changed.

The meeting model includes `KnowledgeGenerationMeetingTypes`,
`TranscriptionWithMeetingAI` and `MeetingAI`. Signed expiration/opacity values
use `int64`; `MediaBitRateKb` uses `uint32`. Only evidenced setter constraints
are enforced: a bound non-null bit rate must be at least 1, and the three GUID
settings must match the source pattern. Null remains distinct. No enum, length,
opacity range or cross-field restriction is invented.

The direct-update refactor was verified offline. Historical tenant results above
predate this change; no live acceptance run was performed for the refactor.


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
