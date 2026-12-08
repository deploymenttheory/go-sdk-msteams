# Teams calling policies

Use `sdk.TeamsAdminAPI.TeamsCallingPolicies` for the compiled MicrosoftTeams 8.1.0
TeamsCallingPolicy resource. No PowerShell runtime is required by the SDK.

| Operation | Native API | Behavior |
|---|---|---|
| Read | GetById | One compiled GET |
| List | List / ListFiltered | Bare collection; exact Global first; local Identity/Tag wildcard filter |
| Create | Create | One POST; no implicit Global comparison/read-back |
| Update | UpdateById | One sparse PATCH; at least one setting required |
| Delete | DeleteById | One DELETE with Identity/optional Force JSON body |
| Assign | AssignUser / AssignTenantDefault / AssignGroup | Compiled scoped grants; exactly one scope via Assign |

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

```go
settings := teamscallingpolicy.Settings{
    AllowPrivateCalling: policy.Set(false),
    CallingSpendUserLimit: policy.Set(int64(0)),
    CallRecordingExpirationDays: policy.Set(int64(120)),
    Description: policy.Null[string](),
}
_, response, err := sdk.TeamsAdminAPI.TeamsCallingPolicies.Create(
    ctx, "Tag:Lab", teamscallingpolicy.CreateRequest{Settings: settings},
)
```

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
