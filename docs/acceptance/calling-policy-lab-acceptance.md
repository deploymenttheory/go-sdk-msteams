# Teams calling policy lab acceptance

`TestAccCallingPolicyReadOnly` reads the compiled Global policy and compares its
39 typed settings with the pinned MicrosoftTeams 8.1.0 read oracle.
`TestAccCallingPolicyCRUD` exercises owned tagged policy lifecycle and cleanup.
Historical 2026-11-21 HTTP 403 reads describe that revision and identity; they do
not establish a current missing role or consent prerequisite.

`TestAccCallingPolicyGroupAssignment` adds the dedicated empty security-group
configuration lifecycle. It requires mutation opt-in, the private tenant-bound
empty-group fixture, and the pinned read oracle before SDK credentials. It refuses
any pre-existing group assignments, creates two journal-named calling policies,
and journals the empty assignment baseline and both exact owned policy names.
It creates an assignment, replaces its policy, deletes it, then uses the native
`TeamsCallingPolicies.AssignGroup` with explicit rank 1 and removes it again.
Each persisted selection is checked using typed `GetGroup` and `ListGroup` results.
Six independent PowerShell comparisons cover the baseline and five transitions.
An empty native grant HTTP response is an acknowledgement; independent reads
establish persisted assignment state. Three journal entries must recover cleanly.

Recovery refuses foreign groups, policies and unverifiable snapshots. Assignment
absence requires both selected HTTP 404 and list confirmation. Policy cleanup is
blocked while the group's calling assignment remains, including when recovery
continues after an earlier restoration failure. Cleanup uses a fresh context when
the test's context has been cancelled. The oracle runs only read commands; no
member, privilege, licence or effective user policy is changed.

The group scenario is implemented and locally checked; successful tenant proof
must come from its exact selected CI run. It does not prove member propagation,
cross-group precedence, user assignment/clear/restoration, tenant-default grants,
all server ranges/string choices, client calling/recording/transcription effects,
other clouds, or delegated authentication. Cross-group precedence requires another
controlled group. User and tenant cases require authoritative original assignment
snapshots and independent restoration checks before their writes.

Primary command references: [Grant-CsTeamsCallingPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/grant-csteamscallingpolicy?view=teams-ps)
and [Get-CsGroupPolicyAssignment](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/get-csgrouppolicyassignment?view=teams-ps).


`TestAccCallingPolicyUserAssignmentBaseline` adds a separate serialized read of the
strictly bound dedicated user, with pinned PowerShell enabled before SDK credentials.
It reads only `GetUser(...,"TeamsCallingPolicy")` and compares the complete nullable
ordered policy/source getter projection. Missing essential family/name/source fields fail as incomplete;
explicit null, empty strings and empty source arrays remain distinct in the getter
interface. Optional source type/reference can be absent in the wire snapshot but
normalize to null getters; SDK RawFields preserve that original presence privately.
Nullable getter parity does not prove wire absent/null equivalence. The received
SDK RawFields, future fields and oracle projection stay private. A bounded diagnostic
reports only row count, null/empty/nonempty name states, null/array source states,
source counts and Direct/Group/other presence flags. The fixed schema permits at
most eight rows, 64 sources per row, 128 sources total and 4096 bytes; its parser
rejects extra fields and never publishes names, references or identifiers. This
diagnostic describes observed shape and does not qualify a restore target. There is no response
fixture capture, journal, grant, user provisioning, licence qualification or inferred
restoration target.
[Run 47404038354](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47404038354)
passed this baseline at `8ecb0e9`, with one pinned comparison and the observed shape
`policy_row_count=0, rows=[]`. The four-suite partition had zero skips and four
cleaned journal entries with zero unresolved cleanup. This read result does not
qualify a user grant or replace a fresh same-run restoration snapshot.

[Get-CsUserPolicyAssignment](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/get-csuserpolicyassignment?view=teams-ps)
reports effective direct/group assignments. Absence of an effective row indicates
tenant/system global fallback; it does not identify a direct Global assignment to
restore. Source order and an effective policy name do not authorize an assignment
write. The user mutation below independently rechecks its baseline and records an exact
restoration plan before mutation.


`TestAccCallingPolicyUserAssignment` is implemented for the strict dedicated user.
It requires mutation opt-in and the pinned oracle before SDK credentials, then
freshly verifies the same-run empty SDK and PowerShell effective projection. One
owned policy uses the existing Description/AllowPrivateCalling=false settings and
must pass a persisted identity/read-back check. A second fresh SDK read must still
be empty before the private restore intent records the bound user, original empty
projection and exact journal-owned policy name. The grant uses native AssignUser
with that name. A complete effective row and sole explicit Direct source must both
name the owned policy; no source ordering or reference value establishes ownership.

Clear sends an explicit null PolicyName through native AssignUser. Recovery only
clears the exact owned Direct assignment; empty state is already restored and causes
no clear write. Foreign, mixed, wrong-family or incomplete ownership projections
refuse restoration before PATCH. Optional source type/reference stay private nullable
observations, with original RawFields retained; neither grants authority. Parent
policy deletion requires an independent complete empty user projection, including
when journal recovery continues after an earlier restoration failure. Cleanup uses
a fresh caller-owned context while the SDK remains open.

Initial, assigned and restored states require three independent pinned comparisons;
two private journals must recover cleanly. No user/tenant/default provisioning,
licence, role, consent or literal Global assignment is performed. Source responses
and user identifiers are not exported as fixtures.

[Run 47414613497](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47414613497),
at `be9d68b`, passed all five Calling suites with zero skips. The user mutation
passed all three comparisons and cleaned both of its journals; the complete
Calling partition independently cleaned six entries with zero unresolved cleanup.
Both service jobs passed, but workflow aggregation failed after the separate
audio artifact was removed to contain an improperly sanitized URL path. This is
proof of the Calling service scenario, not a green-workflow claim. Its same-run
empty baseline qualifies that selected grant/null-clear restoration only; it does
not establish licence eligibility, client effects, tenant defaults or other-user
behavior.
