# Teams feedback policies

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_feedback_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsFeedbackPolicies` for MicrosoftTeams 8.1.0 feedback
policy operations. CRUD/list use the observed compiled Core backend; exported
Grant uses the observed modern backend. Both share the injected Teams scope and
session. The SDK runs native Go without a PowerShell runtime.

All six settings use `policy.Field[T]`: string UserInitiatedMode and
ReceiveSurveysMode, and nullable Boolean AllowScreenshotCollection,
AllowEmailCollection, AllowLogCollection and EnableFeatureSuggestions. A zero
Field omits a setting, `policy.Set` binds a value, and `policy.Null` binds JSON
null. Empty strings, false and null remain distinct. The pinned setters impose no
enum, length or cross-field rule. Native JSON requires actual string/Boolean
types and does not emulate arbitrary shell coercion.

Select the full configuration identity explicitly. Compiled identities split at
the first slash and escape the remainder as one opaque name; wildcard whitespace
stays literal. Read models preserve nullable getters, RawFields and owned RawJSON.
Marshaling a read model returns its received snapshot; change settings through
request types. UpdateById sends one sparse PATCH using the supplied identity in
its route and Identity body field. It returns the server Policy, or nil for an
empty response, and retains the HTTP response on API or decode errors. Read back
explicitly with GetById when needed. Compiled bound Force is sent as a string.

Modern grants require a native policy name argument; an empty string sends the
captured clear form. The mapped PowerShell helper coerces null to empty. `Assign`
requires exactly one scope and omits group Rank zero like that helper.
`AssignToGroup` can explicitly send priority zero through a nonnil `*int32`.
Negative signed priorities remain representable. Group 202 acceptance and 204
completion remain distinct; malformed accepted bodies retain acceptance metadata.
Discovery responses cannot establish assignment acceptance. Raw operation fields
are retained without implicit polling or effective-assignment guarantees.

The public Grant wrapper exposes no Force parameter; `AssignTenantDefault` also
offers the Boolean accepted by the captured underlying tenant helper. PassThru and
omitted required helper arguments fail at the source binding boundary and are
not exposed as native operations. Mutations never replay automatically.

See [unit tests](service_test.go)
and [lab acceptance](../../../docs/acceptance/feedback-policy-lab-acceptance.md).
All five commands/eight sets have native mappings. Issue #119 remains open for
full command and successful tenant qualification.

### Executed owned policy CRUD

`TestAccFeedbackPolicyCRUD` passed with certificate and client-secret
authentication. Each run creates an unassigned policy, verifies non-default
read-back, applies a sparse update, checks its list entry and verifies deletion
through selected HTTP404 and independent list absence. Two pinned public
MicrosoftTeams 8.1.0 reads agree with the full canonical getter projection.
Creation verifies `UserInitiatedMode=Disabled` and `AllowScreenshotCollection=false`;
update changes `UserInitiatedMode=Enabled` while preserving omitted screenshot collection.

The actual create/update/delete replies, created/updated reads, owned list and
missing-policy JSON supply `TestUnitOwnedCRUDUsesAcceptanceResponses`. The test
checks exact request bodies, omitted settings, the single PATCH and response handling,
typed fields and complete raw snapshots. CI requires all four CRUD milestones,
both oracle comparisons and one cleaned journal entry. Global is never edited.
Assignments, effective end-user behavior and remaining parameter variants are
separate acceptance scenarios; these CRUD results do not close the parity ticket.

The recorded tenant runs predate the direct UpdateById refactor. Offline tests
reuse their sanitized response fixtures; this change has not been rerun live.


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
