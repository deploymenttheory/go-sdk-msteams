# Teams meeting broadcast policies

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
| `UpdateById` | One sparse PUT using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_meeting_broadcast_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsMeetingBroadcastPolicies`. The public 8.1.0
Get/New/Set/Remove/Grant-CsTeamsMeetingBroadcastPolicy functions are remoting
proxies whose `CmdletConfig.json` entries select the modern ConfigAPI helpers
(`ConfigType`/`PolicyType` `TeamsMeetingBroadcastPolicy`) and Grant-CsTeamsPolicy.

Settings has optional Description, BroadcastAttendeeVisibilityMode and
BroadcastRecordingMode strings plus *bool AllowBroadcastScheduling and
AllowBroadcastTranscription. Nil omits a setting; empty/false remain explicit.
The public Booleans are non-nullable. The pinned proxy declares no enum validation,
so mode strings are sent unchanged and server validation applies.

Grant selects one scope: user (`Identity` set), group (`GrantToGroup`, nullable
Int32 Rank) or tenant (`GrantToTenant`). There is no public Force setting; the
low-level tenant grant can represent the underlying helper's forceSwitchPresent,
while Assign uses false. Public PassThru controls PowerShell output; native
operations return their receipts directly. Assign omits a zero group Rank like the
wrapper; AssignToGroup can explicitly send zero. A 202 receipt is distinct from a
204 and from effective assignment.

The shared adapter performs tenant discovery and supplies X-MS-Target-Uri, Accept
and command metadata without MPACmdlet. Identities are escaped as whole segments;
blank filters select all. Mutations never replay. Typed nullable read projections
retain the complete owned RawJSON/RawFields, including unknown/unprojectable data.

Both application auth modes passed Global read/list/filter and owned native CRUD:
creation with AllowBroadcastScheduling=false and BroadcastRecordingMode=AlwaysDisabled,
a sparse description/attendee-visibility PUT preserving every other field, two
pinned getter comparisons, list/delete and independent GET404/list absence. Intent
is journaled before create. The tested role is Teams Administrator; policies remain
unassigned and Global is not changed. Actual sanitized responses feed unit tests.
Grant persistence/propagation, effective live-event behavior, null/empty
persistence, delegated modes and other clouds remain separate.

See [qualification](../../../docs/acceptance/meeting-broadcast-policy-lab-acceptance.md).


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
