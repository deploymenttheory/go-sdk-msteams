# Teams room video teleconferencing policies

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
| `UpdateById` | One sparse PUT using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |
| `Create` | One POST; returns the actual policy body when present and the initiating HTTP response. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty successful write can return a nil resource; errors retain the HTTP response, including decoding failures. Mutations are not automatically replayed.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_room_video_tele_conferencing_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsRoomVideoTeleConferencingPolicies`. The public 8.1.0
Get/New/Set/Remove/Grant functions select modern ConfigAPI helpers. Compiled classes
in the same package do not replace the public proxy wire contract.

Settings includes optional Description, AreaCode, ReceiveExternalCalls,
ReceiveInternalCalls, PlaceExternalCalls and PlaceInternalCalls strings, plus
*bool Enabled. Nil omits a setting; empty/false remain explicit. Public Enabled
is non-nullable. There is no public Force setting; the low-level tenant grant can
represent the underlying helper's forceSwitchPresent, while Assign uses false.
Public PassThru controls PowerShell output; native operations return their
receipts directly. Group Rank is nullable Int32: Assign omits zero like the
wrapper, and AssignToGroup can explicitly send zero. A 202 receipt is distinct
from a 204 and from effective assignment.

The shared adapter performs tenant discovery and supplies X-MS-Target-Uri, Accept
and command metadata without MPACmdlet. Identities are escaped as whole segments;
blank filters select all. Mutations never replay. Typed nullable read projections
retain the complete owned RawJSON/RawFields, including unknown/unprojectable data.

Both application auth modes passed Global read/list and owned native CRUD:
non-default description creation with Enabled=false, a description-only PUT
preserving the Boolean, two pinned getter comparisons, list/delete and independent
GET404/list absence. Intent is journaled before create. The tested role is Teams
Administrator; policies remain unassigned and Global is not changed. Actual
sanitized responses feed unit tests. Grant persistence/propagation, effective room
calling, null/empty persistence, delegated modes and other clouds remain separate.

See [qualification](../../../docs/acceptance/room-shared-calling-lab-acceptance.md).


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
