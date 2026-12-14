# Teams audio conferencing policies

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_audio_conferencing_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsAudioConferencingPolicies`. The service uses the
root client's shared Teams ConfigAPI backend and forest discovery. Constructor
injection performs no I/O and requires a backend bound to the Teams audience.

This family is exported through the remoting/modern path. Its Core classes are
not the selected baseline export. Updates use PUT and send server-side list
operators; there is no implicit read/edit/PATCH. Ordinary modern selection in
the PowerShell module is command/flight-dependent. The native service calls the
evidenced REST operations directly and has no PowerShell/TRPS runtime fallback.
Deployment, authorization and behavior still require tenant qualification.

`Settings.AllowTollFreeDialin` is a pointer: nil omits it and `new(false)` sends
false. The public source parameter is a non-nullable Boolean. Nil
MeetingInvitePhoneNumbers omits that field. `ReplacePhoneNumbers()` sends `[]`;
`ChangePhoneNumbers(nil,nil)` sends `{}`. Nonempty Change Add/Remove arrays are
sent to the service without a local collection read or deduplication.
`ReplacePhoneValues` and `ChangePhoneValues` retain compatible string/legacy
object entries and remove the source metadata keys. Null/numeric items fail
locally; serializing a legacy object does not prove backend acceptance. Empty,
whitespace and future strings are preserved without an invented phone regex.

Response `Policy` retains the complete received RawJSON and RawFields. Known
Boolean/list projections are populated only if the entire field is projectable;
future shapes remain available in raw data without a misleading partial value.
Marshaling a received policy returns its raw snapshot. Writes are explicit
known-field request models and do not copy unknown response data implicitly.

PolicyName is a required native string argument. Empty is the source clear form;
the mapped source binder converts an explicitly bound null string to empty.
`AssignToGroup` sends an explicit nonnil Int32 priority, including zero. `Assign`
uses Rank semantics and omits nil/zero. Tenant force is an explicit native option
of the mapped helper/DTO; this public command's wrapper does not expose Force.
Public PassThru is rejected by the mapped modern function, including bound false.

Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response. Malformed or empty 202 bodies return a decoding error with the HTTP response retained. Native mutations do not poll or retry automatically.

Identity is escaped as one complete path segment. Tests normalize the valid
Go/.NET colon spellings per segment once, retaining escaped slashes. No tenant
evidence establishes a byte-spelling-specific server requirement. No version
query, unconditional MPACmdlet, client ETag or implicit setting default is added.

On 2026-11-21 actual Global reads returned 403 using client-secret and certificate
credentials. Successful authorization, cloud/flight availability, writes,
read-back, cleanup and effective invite/assignment changes remain open. See
[unit tests](service_test.go)
and [lab acceptance](../../../docs/acceptance/audio-conferencing-policy-lab-acceptance.md).

### Executed owned CRUD

`TestAccAudioConferencingPolicyCRUD` passed with certificate and client-secret authentication.
It creates an owned unassigned policy, checks non-default read-back, updates a
setting while verifying omission, checks the list and independently verifies
selected HTTP404 and list absence after deletion. Each run has two public
MicrosoftTeams 8.1.0 read comparisons and one cleaned private journal entry.
Creation disables toll-free dial-in and explicitly sets an empty invite phone
list. A sparse PUT enables toll-free dial-in while retaining that empty list.
Both modern getter fields match the pinned public ForceModern read. No phone
numbers, calls or assigned users are involved.

The actual HTTP201/204 replies, created/updated JSON, owned list and deleted404
body supply `TestUnitOwnedCRUDUsesAcceptanceResponses`. Unit checks retain exact
requests, typed settings, complete snapshots and typed errors. CI requires every
CRUD milestone, both comparisons and verified journal cleanup. Global, grants,
media behavior and remaining command/parameter variants are separate scenarios.
