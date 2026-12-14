# Teams calling policies

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_calling_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsCallingPolicies` for the compiled MicrosoftTeams 8.1.0
TeamsCallingPolicy resource. No PowerShell runtime is required by the SDK.

Pass the full configuration identity explicitly, such as `Global` or `Tag:Lab`.
Compiled wildcard filtering keeps whitespace literal. Scoped identities encode
opaque segments independently. Read models keep nullable typed values, RawFields
and an owned RawJSON snapshot. Marshaling a read model returns its received
snapshot; use request settings to make changes.

## Settings and validation

All 39 baseline settings are exposed as `policy.Field[T]`. A zero Field omits the
setting, `policy.Set` binds a value, and `policy.Null` binds explicit JSON null.
Empty strings, false, zero and full signed Int64 values remain distinct. The
source model allows null settings; a public PowerShell binder is a separate seam.
CallingSpendUserLimit uses signed Int64 without an inferred local spend limit.
CallRecordingExpirationDays accepts null or 1..9999. The custom recording message
identifier accepts null or a hyphenated GUID, including the source-accepted final
LF. Other string choices, paths, lengths and cross-field rules are server
validated; future string values are retained.

Native JSON decoding requires actual string, Boolean and Int64 JSON types. The
source Newtonsoft model additionally coerces some numeric strings/fractions;
those coercions are observed in the fixture and are not performed by the SDK.
Typed settings can express their final accepted values without precision loss.

`Create` sends one POST. `UpdateById` sends one sparse PATCH with the supplied
identity in both the route and JSON body; it does not read or merge the stored
policy. It returns the actual `*Policy` body, or nil for an empty successful
response, together with the HTTP response. Errors retain that response, including
when a successful HTTP response has an invalid policy body. Use `GetById`
explicitly when you need read-back. Writes require appropriate tenant authorization.

Compiled grant PolicyName is `*string`: nil and empty remain distinct on the
wire. Group Rank is a required signed Int32, including zero. Tenant Force is a
Boolean; compiled CRUD bound Force serializes as a string. Empty/mixed scope
selection rejects before credentials/HTTP. Mutations never replay; there is no
implicit polling, restoration or elevation. Backend clear/effect semantics need
separate qualification.

## Testing

[Fixture-backed CRUD unit tests](service_crud_response_test.go) load the actual
responses from the owned unassigned-policy acceptance workflow. Certificate and
client-secret runs verify non-default creation, sparse updates, omitted-field
preservation, listing, deletion and independent absence, with PowerShell reads.
The dedicated empty-group workflow also verified `PolicyAssignments` create,
update, delete and independent absence, plus native `AssignGroup` at rank 1.
The native grant returned HTTP 204 without a Policy body. Its receipt and the
assignment service's actual read/list/error responses from
[run 47390264388](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47390264388)
are retained in ordinary SDK regression tests. All six pinned comparisons and
four partition cleanup entries passed, with no unresolved cleanup.

This proves configured assignment state on that empty group. User inheritance,
member propagation, alternate ranks and tenant-default assignment remain open
under #186. All five commands and nine parameter sets retain their mappings.

### Dedicated user grant and explicit null clear

The opt-in `TestAccCallingPolicyUserAssignment` is implemented with one owned policy,
a fresh same-run empty effective-user precondition and durable recovery intent before
the grant. Native `AssignUser(ctx,userID,&ownedName)` and `AssignUser(ctx,userID,nil)`
retain their existing name/null body protocol and optional Policy result on empty
HTTP receipts. Persistence and restoration require independent source-aware reads
and three pinned comparisons; sole Direct source plus exact owned name and bound
user/family establish ownership. Opaque nullable source type/reference are observed
privately and do not authorize restoration. Empty state is not a literal Global
grant. Policy cleanup blocks until independent empty-state confirmation. Two cleaned
journals are required. The Calling service in
[run 47414613497](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47414613497)
passed this scenario at `be9d68b`, including all three comparisons and both user
journals. Its complete five-suite partition cleaned six entries with zero
unresolved cleanup. The workflow aggregate failed after a separate unsafe audio
artifact was removed; this is selected Calling-service proof. See the
[acceptance details](../../../docs/acceptance/calling-policy-lab-acceptance.md).

The [typed assignment examples](example_test.go) show named user grants, explicit
null restoration for a qualified empty original, and a rank-1 group grant. They
retain the initiating HTTP response even when an acknowledgement has no Policy
body; applications must independently verify assignment state and restoration.

The direct CRUD method names and single-PATCH updates are verified offline; the
recorded tenant runs above predate this refactor. Runnable examples for every
service method are in [the examples directory](../../../examples/teams_admin_api/teams_calling_policy/README.md).
