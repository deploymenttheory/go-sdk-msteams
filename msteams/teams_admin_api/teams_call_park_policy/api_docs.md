# Teams call park policies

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_call_park_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsCallParkPolicies`. Construction injects the root
client's shared Teams ConfigAPI backend without authentication or network I/O.

All five baseline exports use remoting/modern mappings. Calls share forest
discovery, Teams audience, command/correlation headers and replay controls.
ConfigAPI remains the credential destination; the discovered forest is a
routing header. No unconditional MPACmdlet, version query or PowerShell/TRPS
runtime fallback is introduced. PowerShell's default modern selection is
command/flight-dependent and tenant deployment remains separately qualified.

`Settings` has optional Description, AllowCallPark, ParkTimeoutSeconds,
PickupRangeStart and PickupRangeEnd. Nil omits a setting. Explicit empty, false,
zero and signed values stay present. The three numeric fields use Int64 pointers
through encoding and decoding; they never pass through float64 or native-size
int. PickupRangeStart/End remain independent fields. No local pickup ordering,
range or timeout rule is invented from permissive serializer observations.

The isolated public binder turns null Description into empty and null Int64
fields into zero; null Boolean and Int64 overflow fail. Native typed arguments
make the accepted wire values explicit. Numeric-string shell coercion does not
require a native PowerShell runtime. The serializer retains signed Int64 limits
and 9,007,199,254,740,993 exactly; this does not prove service acceptance.

Response Policy retains RawJSON/RawFields and projects known fields only when
the whole property is projectable. Missing/null values retain raw presence;
future/overflow shapes remain inspectable without projecting them as zero.
Marshaling a received policy returns the original raw snapshot. Write models
include only explicit known settings and do not copy unknown response data.

PolicyName is an explicit native string argument. Empty is the source clear
form; source bound null string binding becomes empty. Assign omits Rank nil/zero;
AssignToGroup can send explicit native priority zero. Tenant force is an option
of the mapped helper/DTO, although this public Grant wrapper does not expose it.
Bound PassThru true/false is rejected by the mapped modern function.

Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response. Malformed or empty 202 bodies return a decoding error with the HTTP response retained. Native mutations do not poll or retry automatically.

A historical Global read returned 403 with client-secret and certificate
credentials on 2026-11-21. Owned CRUD and empty-group configuration subsequently
passed as described below; that earlier denial is not a current permission
diagnosis. Broader cloud/flight availability, service ranges and effective
parking behavior remain separately qualified.
See [unit tests](service_test.go)
and [lab acceptance](../../../docs/acceptance/call-park-policy-lab-acceptance.md).

## Owned CRUD acceptance

`TestAccCallParkPolicyCRUD` creates a uniquely named unassigned policy, verifies
non-default read-back, updates the description, verifies omitted settings,
checks list membership, deletes the policy and confirms GET404 plus list absence.
Created/updated reads are compared with MicrosoftTeams 8.1.0. Certificate and
client-secret lab runs passed. CI runs both authentication modes and requires
verified cleanup and two PowerShell comparisons for each workflow.

Seven actual acceptance responses live in `testdata`; `TestUnitOwnedCRUDUsesAcceptanceResponses`
loads them to exercise requests, typed fields, update behavior, native statuses
and deleted-resource errors. The description-only update preserves `AllowCallPark: true` and `ParkTimeoutSeconds: 180`. User/tenant grants, native clear forms, effective client behavior,
delegated authentication and other clouds remain unqualified.

## Owned empty-group assignment scenario

`TestAccCallParkPolicyGroupAssignment` creates two owned policies with the existing
non-default Description, AllowCallPark=true and ParkTimeoutSeconds=180 settings,
records their independently observed identities, and exercises group configuration
create/update/delete plus native `AssignToGroup` with explicit rank pointer 1.
Six pinned PowerShell comparisons and selected/list reads qualify configuration
persistence; three private journals and shared guarded recovery verify cleanup.
HTTP 202 returns its native receipt; successful empty HTTP 204 returns nil. The response status remains available separately, with no inferred operation completion.
[Tenant run 47408466274](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47408466274)
passed at `f11d925`: six group comparisons, four cleaned partition journal entries,
zero unresolved cleanup and no skips. All 16 captured payloads matched their
manifest and are retained in ordinary SDK regression coverage. The actual native
grant returned HTTP 204 with no operation payload; the 202
variant remains offline coverage. Empty-group configuration does not prove
user inheritance, alternate ranks/cross-group ordering, licence eligibility, call
parking effects, user/tenant grants or default restoration semantics.

The [typed group-grant example](example_test.go) sends an explicit rank pointer
and retains both the native result and HTTP receipt. Record the original
assignment and verify configured state independently before restoring it.
