# Voice applications policy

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_voice_applications_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`TeamsAdminAPI.TeamsVoiceApplicationsPolicies` implements the eight public pinned 8.1.0
parameter sets with caller context, complete owned RawFields/RawJSON snapshots,
local Identity/Tag wildcard selection and Global-first lists. Construction has no
network or auth side effects. 34 nullable settings: 25 booleans and nine strings for description, queue monitoring and metrics permissions. Source strings stay opaque; the inspected setters do not impose ranges or enums.

Assign selects exactly one user/tenant/group; individual native grant methods
remain available. Empty PolicyName clears, and the argument is required despite
optional public metadata. Group rank is signed optional Int32: the wrapper omits
zero; native AssignToGroup can explicitly send zero. Public Force is absent; the
lower tenant helper exposes its evidenced native force field. HTTP202 acceptance
is separate from HTTP204 and is not propagation proof. PassThru concerns
PowerShell output. No write replays or polls implicitly.

Both app-auth modes passed Global Get/List and owned unassigned CRUD with exact
sparse fields, all typed getter/omission checks, two pinned PowerShell comparisons,
list/delete and independent GET404/list-absence cleanup. Nine permanent sanitized
actual responses supply unit model/read/CRUD replay. Source/fault vectors are
separate from live server successes. All raw metadata is retained per response;
internal XML Key differences are not immutable state across separate reads.

The existing lab Teams Administrator application and secrets suffice. Successful
Grant persistence/clear, other setting persistence, delegated tenant flows and
other clouds remain unqualified. No existing policy or assignment changed.
See the [testing guide](../../../docs/guides/testing.md).


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
