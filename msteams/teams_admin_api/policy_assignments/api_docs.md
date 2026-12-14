# Policy assignments

Use `sdk.TeamsAdminAPI.PolicyAssignments` for native group assignments, effective
user policies, batch operations and the conditional OCE endpoints. Each method
returns its typed server resource or receipt, the actual Resty response and an
error. The SDK sends the create or update once. After an empty group create,
it reads the assignment by group ID and policy type.
Client construction performs no I/O.

| Method | Operation |
| --- | --- |
| `GetGroupById(ctx, groupID, policyType)` | Read one group/policy assignment |
| `ListGroup(ctx, groupID)` | List the assignments returned for one group |
| `ListGroupsByPolicy(ctx, policyType)` | List assignments for a policy type; empty selects all |
| `CreateGroup(ctx, groupID, policyType, settings)` | PUT a group assignment |
| `UpdateGroupById(ctx, groupID, policyType, settings)` | PATCH caller-supplied group settings |
| `DeleteGroupById(ctx, groupID, policyType)` | DELETE a group assignment |
| `GetUser(ctx, identity, policyType)` | Read effective user policies and their sources |
| `ListBatches(ctx, status)` | List batch jobs using an optional status query |
| `GetBatchById(ctx, id)` | Read one job and its per-user outcomes |
| `CreateBatch(ctx, request)` | Submit one batch and return its receipt |

These operations use the session's configured Teams origin and audience. Generated
forest discovery supplies a cached routing header; it does not redirect credentials.
`UpdateGroupById` exposes the generated GroupSetPolicyAssignment PATCH endpoint;
it does not claim an additional exported PowerShell command.

`GroupSettings` omits unset and null fields. Selected empty names and zero or
negative priorities remain explicit values. `CreateGroup` requires a bound,
nonempty policy name; `UpdateGroupById` sends the selected partial settings.
`policy.Set(false)`, zero and empty values retain their presence where supported.

`BatchCreateRequest.Identities` must be supplied. An explicit empty slice is valid;
order and duplicates are retained. PolicyType and PolicyName are independently
selected fields. An empty OperationName omits the query parameter. AdditionalParameters
keeps the generated dictionary projection: object null members are omitted at
every depth, while array null entries become the string `"null"`. False, zero,
empty collections and raw numeric precision remain present. Malformed JSON fails
locally before credentials or discovery. No Graph lookup is performed.

Group creation accepts HTTP 201/204, update and delete accept 202/204, and batch
submission accepts 202. `OperationResult` contains the returned OperationID and
raw server fields. An empty create returns the saved assignment as
`OperationResult.Assignment` when the policy name and requested priority match.
The original response remains available if reading fails. Effective-policy
propagation requires separate verification.

Read models preserve nullable fields, unknown properties and timestamp text.
Marshaling a received model preserves its original server object. Effective sources
and batch outcomes retain service order without inferring a local precedence rule.
Lists expose the returned array without fabricating a cursor. HTTP and decode
errors retain the actual response.

## Conditional OCE operations

Every OCE method requires an explicit `OCEContext` containing the target tenant's
canonical GUID. An empty Environment selects the profile matching the session's
origin; an explicit environment must match that origin. Regions are caller inputs
for single-region batch reads and actions. OCE eligibility remains a service-side
requirement independent of ordinary tenant permissions.

| Method | Operation |
| --- | --- |
| `GetOCEBatchStatusById(ctx, oce, id, region)` | Read the actual batch status in one region |
| `GetOCEBatchDefinitionById(ctx, oce, id, region)` | Read the actual batch definition in one region |
| `ListOCEBatchStatuses(ctx, oce, region)` | Read one region's status array |
| `FindOCEBatchStatus(ctx, oce, id)` | Explicitly search the configured region order |
| `FindOCEBatchDefinition(ctx, oce, id)` | Explicitly search the configured region order |
| `ListOCEBatchStatusesAllRegions(ctx, oce)` | Explicitly aggregate status arrays across regions |
| `ReprocessOCEBatch(ctx, oce, id, region)` | Submit reprocessing once and return the service's operation ID |
| `GetOCEGroup(ctx, oce, groupID, policyType)` | Read one conditional group assignment |
| `ListOCEGroup(ctx, oce, groupID)` | Read one group's conditional assignments |
| `ListOCEGroupsByPolicy(ctx, oce, policyType)` | Read conditional assignments for one policy type |
| `ListOCEGroups(ctx, oce)` | Read the conditional assignment collection |
| `ListOCEGroupMembers(ctx, oce, groupID, all)` | Read group members with explicit All selection |
| `ListOCEUserMembership(ctx, oce, userID)` | Read user group memberships |
| `RefreshOCEGroupUsers(ctx, oce, groupID, region, options)` | Submit an explicit refresh |
| `ReprocessOCEGroupAssignment(ctx, oce, groupID, policyType, region)` | Submit explicit assignment reprocessing |
| `GetOCENgtProvFailoverStatus(ctx, oce, region)` | Read the provisioning failover response |
| `MoveOCENgtProvInstance(ctx, oce, region, sideAPercent, sideBPercent)` | Submit the supplied provisioning traffic split |

Single-region methods return the typed object or slice directly. The Find methods
stop at the first successful decoded response; HTTP failures advance the search,
and a malformed successful response stops it. If every region fails, the joined
error and last HTTP response are returned. The all-regions list retains statuses
from successful regions alongside any joined error; a decode failure stops further
processing. A nonnil error means the returned list may be incomplete. The resource's
Region identifies the selected request; RawFields retains the original wire object.

OCE requests use target-tenant and correlation headers without generated forest
discovery or generated command-name headers. Each regional request is sent once.
Status and definition reads require HTTP 200. Batch reprocessing requires HTTP 202
with a GUID response, returned as a minimal receipt. OCE group endpoints retain
their native successful-2xx handling and optional-object responses. No action
runs as a follow-up to a read or ordinary assignment.

Refresh always supplies userId and policyType query keys. An omitted UserID sends
Guid.Empty; an omitted PolicyType sends an empty value. NgtProv endpoints accept
NOAM, EMEA or APAC. Moving NgtProv changes service-wide provisioning traffic;
the SDK sends the caller's two percentages directly and never retries the action.

## Verification and examples

Historical application-access policy lab scenarios exercised dedicated user reads
and group create/read/update/delete with certificate and client-secret authentication.
Their captured responses support offline regressions. Batch and OCE tenant scenarios
still need suitable job fixtures and eligibility; this refactor made no live calls
and does not extend those qualification claims.

See the [lab plan](../../../docs/acceptance/policy-assignments-lab-acceptance.md) and
[manual examples](../../../examples/teams_admin_api/policy_assignments/README.md).
Each example loads authentication from the ignored `examples/config.local.json`
and invokes the selected SDK method with visible typed inputs.
