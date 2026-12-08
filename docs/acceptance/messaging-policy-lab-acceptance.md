# Teams messaging policy acceptance

Baseline: MicrosoftTeams 8.1.0. Implementation: issue #134.

Pinned assembly SHA256:

- Core: `68dbcb1f2392bc00d7f9f6ab457a6f49ef05dab387f448d39c23f455cf521e49`
- PolicyRP provider: `a5c8bc39cb6f43bd484bd6613549a6d0a2235f8d9b0b53b558828ab0aeb40e51`
- ConfigAPI: `8b7ccef9361ee1ffeaf05b79a2638f6a6b8ace39bba034edc630e0415e95ccb6`

On 2026-11-22, the dedicated lab SPN with Teams Administrator completed Global
read/list and owned policy create/read/update/list/delete under certificate and
client-secret authentication. All 39 getters were compared to the pinned
PowerShell output after create and update. Description-only updates preserved
`AllowGiphy: false`. Cleanup independently verified GET404 and list absence.
The permanent sanitized response bodies are in the service's `testdata` directory
and are used directly by its unit tests. There is no additional response store.

The original CRUD tests create only their uniquely named, unassigned policies. They do not
change Global, existing policies, assignments, directory roles or licenses.
The existing SDK SPN permissions suffice; no permission changes were made.

CI selects the read/CRUD scenarios using client-secret authentication; the auth
partition independently verifies certificate and client-secret support. The CRUD proof
requires create/read-back, update/read-back plus omission, list and deletion
milestones, two pinned comparisons and a resolved cleanup entry for every test.
This is selected-operation proof; current remaining delivery is tracked in #186.

The current `UpdateById` sends one sparse PATCH. The acceptance test owns
its separate reads before and after mutation; the SDK no longer reads the policy
inside Update. The historical lab runs above predate this simplification. Offline
request-sequence tests cover the direct PATCH contract; the refactor has not been
run against the tenant.

Still unqualified: live user/tenant grant and clear, assignment propagation,
effective meeting/chat behavior, the remaining bound/null/Force scenarios,
delegated flows, national clouds and flight/licensing differences. Unit tests
validate every source setting name/type and inject failures for native request
contracts; these are separate from live acceptance results.

## Empty-group messaging assignment workflow

`TestAccMessagingPolicyGroupAssignment` adds an opt-in workflow for the existing
dedicated empty security-group fixture. It creates two owned messaging policies
with non-default Description and `AllowGiphy: false`, verifies their persisted
read-back, then exercises group assignment create/read/list, policy-name update,
delete/absence and the messaging service's `AssignToGroup` grant. Rank is explicitly
1; the test does not claim cross-group precedence or member propagation.

The test requires the usual mutation gates and private journal directory plus
`MSTEAMS_LAB_GROUP_FIXTURE_FILE`. It validates the same tenant, exact dedicated
group label/nickname and empty/security/mail/role flags used by the existing
application-access scenario, and refuses a nonempty assignment baseline. It does
not create group members, modify Global or change licences, roles or consent.

The existing pinned PowerShell group-reader pattern is retained in a dedicated
messaging oracle. Six bounded comparisons cover the empty baseline, initial and
updated assignments, first removal, service grant and final removal. Successful
HTTP submission is checked separately from the independently observed assignment.

Three journal entries cover both policies and the empty original assignment state.
The restore snapshot records both exact owned policy names before any grant. It
only clears a currently observed assignment matching that group, policy type and
one of those names; foreign/denied observations remain unresolved. Policy deletion
is blocked until independent selected/list reads establish assignment absence.
Interrupted-run recovery needs the explicit private fixture and the
`FixtureRecoveryHandlers` registration. Keep the existing serialized tenant
mutation window; these read/write checks are not an atomic concurrency guard.

This scenario is implemented but has not yet run against the tenant. Its offline
recovery tests use explicitly synthetic JSON; they do not establish successful
live grant/clear behavior. Run the `teams_messaging_policy` partition after its
registry step is added and review actual revision-bound reports before claiming
tenant success.
