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
ordered policy/source getter projection. Missing known fields fail as incomplete;
explicit null, empty strings and empty source arrays remain distinct. The received
SDK RawFields, future fields and oracle projection stay private. A bounded diagnostic
reports only row count, null/empty/nonempty name states, null/array source states,
source counts and Direct/Group/other presence flags. The fixed schema permits at
most eight rows, 64 sources per row, 128 sources total and 4096 bytes; its parser
rejects extra fields and never publishes names, references or identifiers. This
diagnostic describes observed shape and does not qualify a restore target. There is no response
fixture capture, journal, grant, user provisioning, licence qualification or inferred
restoration target. This read awaits its own selected tenant proof.

[Get-CsUserPolicyAssignment](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/get-csuserpolicyassignment?view=teams-ps)
reports effective direct/group assignments. Absence of an effective row indicates
tenant/system global fallback; it does not identify a direct Global assignment to
restore. Source order and an effective policy name do not authorize an assignment
write. A later calling user grant still needs an independently qualified baseline
and an exact, journaled restoration plan before mutation.
