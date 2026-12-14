# Teams call hold policies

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_call_hold_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsCallHoldPolicies`. One scope-bound service handles
the two exported baseline transports; construction performs no I/O.

Compiled CRUD includes MPACmdlet and command/correlation headers and performs
no forest discovery. Grant uses ConfigAPI discovery, the normalized forest root
in X-MS-Target-Uri and no unconditional MPACmdlet. Both share the same Teams
scope, token session and operation replay controls. Interleaved tests verify
that discovery/cache state and protocol headers do not leak into CRUD calls.

`Settings` has Description, AudioFileID, StreamingSourceURL and
StreamingSourceAuthType as `policy.Field[string]`. Unset omits, `policy.Null`
sends null, and `policy.Set("")` sends empty. No GUID, URL, auth-type enum or
discarded Description length limit is invented. Streaming URL values are data;
the SDK does not fetch them. The source accepts future strings and a 2,000
character description at its model layer; service acceptance remains separate.

Response Policy keeps nullable strings, complete RawJSON and last exact-key
RawFields. Known duplicate/case-varied scalar setters use the later value.
Marshaling a received policy returns its original raw snapshot; writes use
explicit known-field settings. Future data is not silently included in updates.
Arbitrary shell/Newtonsoft conversions remain unqualified.

`Create` sends one POST, with empty settings if requested. `UpdateById` sends
one sparse PATCH and requires at least one bound setting; Force alone is
insufficient. Both use the supplied identity in the JSON body. Compiled Force
distinguishes omission from string False/True. Updates do not read or merge the
stored policy. The returned `*Policy` is the actual response body, or nil for
an empty successful response. The HTTP response is retained on errors, including
decode failures. Use `GetById` separately for read-back. `DeleteById` sends one
DELETE with the compiled JSON body.

Grant requires an explicit native PolicyName string argument. Empty is the
captured clear form; the source string binder turns bound null into empty.
`AssignToGroup` can send explicit priority zero; `Assign` omits Rank nil/zero.
The mapped tenant helper/DTO supports a native force argument, although this
public Grant wrapper does not expose Force. Bound PassThru is rejected by the
mapped modern source function, including false. Default modern selection in
PowerShell is command/flight-dependent; the SDK has no PowerShell/TRPS fallback.

Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response. Malformed or empty 202 bodies return a decoding error with the HTTP response retained. Native mutations do not poll or retry automatically.

Compiled identity escaping separates its first scope slash and preserves the
remaining opaque identity. Modern grant identifiers are whole path segments;
tests normalize equivalent Go/.NET colon spellings per segment once. No server
requirement for a particular equivalent byte spelling is claimed.

Actual Global reads on 2026-11-21 returned 403 with client-secret and certificate
credentials. Successful authorization, cloud/flight availability, mutations,
read-back/cleanup and effective playback/grants remain open. See
[unit tests](service_test.go)
and [lab acceptance](../../../docs/acceptance/call-hold-policy-lab-acceptance.md).

## Owned CRUD acceptance

`TestAccCallHoldPolicyCRUD` creates a uniquely named unassigned policy, verifies
non-default read-back, updates the description, verifies omitted settings,
checks list membership, deletes the policy and confirms GET404 plus list absence.
Created/updated reads are compared with MicrosoftTeams 8.1.0. Certificate and
client-secret lab runs passed. CI runs both authentication modes and requires
verified cleanup and two PowerShell comparisons for each workflow.

Seven actual acceptance responses live in `testdata`; `TestUnitOwnedCRUDUsesAcceptanceResponses`
loads them to exercise requests, typed fields, update behavior, native statuses
and deleted-resource errors. Call-hold requires a real uploaded audio fixture; see [lab setup](../../../tools/acceptance/README.md). The non-default audio reference survives the description-only update. User/tenant/group grants, clear operations, effective client behavior,
delegated authentication and other clouds remain unqualified.

The direct CRUD method names and single-PATCH updates are verified offline; the
recorded tenant runs above predate this refactor. Runnable examples for every
service method are in [the examples directory](../../../examples/teams_admin_api/teams_call_hold_policy/README.md).
