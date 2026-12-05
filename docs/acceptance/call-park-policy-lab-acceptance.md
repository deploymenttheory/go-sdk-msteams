# Call Park policy lab acceptance

`TestAccCallParkPolicyReadOnly` reads Global and a filtered list, compares all five
known properties with the pinned MicrosoftTeams 8.1.0 getter and preserves exact
Int64/null projections. Historical 2026-11-21 HTTP403 reads describe that revision
and identity; they do not establish a current missing role or consent prerequisite.
Subsequent owned CRUD runs passed with certificate and client-secret credentials.
Actual CRUD responses supply ordinary SDK regressions for non-default read-back,
sparse Description update, omission preservation, list and deleted404/absence.

`TestAccCallParkPolicyGroupAssignment` is implemented for the strict tenant-bound
empty security-group fixture. It requires mutation opt-in and the pinned read
oracle before SDK credentials. It refuses any existing group assignments, creates
two journal-named owned policies with the proven Description/AllowCallPark=true/
ParkTimeoutSeconds=180 settings, and independently verifies each persisted policy
identity before journaling that identity for cleanup. Pickup settings are omitted.

The test creates, replaces and deletes group configuration, then calls native
`AssignToGroup` with explicit rank pointer 1 and removes the assignment again.
Selected/list reads and six independent pinned PowerShell comparisons verify the
baseline and each transition. Native ConfigAPI acknowledgements retain their actual
protocol: HTTP202 has Accepted=true and an asynchronous receipt; successful empty
HTTP204 has Accepted=false. Neither acknowledgement establishes persistence without
the separate typed assignment reads. No operation completion is inferred from the
presence or absence of an operation identifier.

Three private journal entries cover both policies and the original empty assignment.
Shared recovery rejects foreign snapshots/assignments and guards policy deletion on
selected404 plus complete consistent list absence. Cleanup uses caller-owned fresh
contexts. The dedicated group has no members: this scenario does not provision or
change users, licences, tenant defaults, Global, active calls or directory membership.

[Run 47408466274](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47408466274)
passed the group scenario at `f11d925`: all five phase markers, six pinned
comparisons and three cleaned group journals. The complete service partition
passed reads/CRUD/group with zero skips, four cleaned entries and zero unresolved
cleanup. All 16 uploaded payloads matched their manifest paths, hashes and byte
counts. The actual native grant returned empty HTTP 204 with Accepted=false;
HTTP 202 remains covered offline without a tenant completion claim. Reviewed
responses now supply ordinary SDK read/list/write/error regressions.
User grants/clear/restoration, tenant defaults, alternate rank values/cross-group
precedence, licence eligibility, timeout/pickup server limits, effective parking,
other clouds and delegated behavior remain separate qualification work. No broad
issue #186 completion is claimed.

The primary [Grant-CsTeamsCallParkPolicy reference](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/grant-csteamscallparkpolicy?view=teams-ps)
exposes the Group and Int32 Rank parameter set. This scenario leaves the family
serializer's distinct direct-priority and generic Rank-zero omission behavior intact.
