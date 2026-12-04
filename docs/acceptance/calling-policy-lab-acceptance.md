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
