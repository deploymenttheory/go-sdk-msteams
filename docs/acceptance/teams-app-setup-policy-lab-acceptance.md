# Teams app setup policy lab acceptance

`TestAccAppSetupPolicyReadOnly` reads Global and a locally filtered list, comparing
known scalar and six-list projections with MicrosoftTeams 8.1.0. Historical
2026-11-21 HTTP403 results describe that revision and identity; they do not
establish a current missing role or consent prerequisite.

`TestAccAppSetupPolicyCRUD` has executed with certificate and client-secret
credentials. It creates an owned unassigned policy, sparsely updates Description,
verifies omitted AllowUserPinning and app collections, and independently confirms
deleted404 and list absence. Its ordinary JSON regressions consume those receipts.

`TestAccAppSetupPolicyGroupAssignment` is implemented for the tenant-bound empty
security group. Mutation opt-in, a qualified private group fixture, and the pinned
read oracle are mandatory before any fixture writes; oracle opt-in is checked
before SDK credentials. It refuses any existing assignments, creates two owned
policies using only Description and AllowUserPinning=false, and records their
exact same-run names with the empty assignment snapshot. The test creates,
replaces, deletes, grants using native AssignGroup with rank 1, then removes the
assignment again. Typed selected/list reads and six independent pinned PowerShell
comparisons establish persisted configuration state. A native HTTP acknowledgement
may contain no Policy model; the separate read establishes the assignment.

The shared recovery helper rejects foreign snapshots/assignments and requires
selected404 plus a complete consistent list before deleting an owned policy.
Three private journal entries must recover cleanly, using caller-owned fresh
cleanup contexts. Installed apps, app catalogs, users, tenant defaults and Global
are not changed by this group scenario. No client layout or member propagation
claim follows from an empty-group configuration write.

The group scenario is locally checked and awaits its own selected tenant proof.
User assignment/clear/restoration, tenant-default grants, cross-group precedence,
every collection-edit/null/empty variant, client layout effects, other clouds and
broader authentication remain separate qualification work. A second controlled
group is needed for cross-group ordering. No broad issue #186 completion is claimed.

The primary [Grant-CsTeamsAppSetupPolicy reference](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/grant-csteamsappsetuppolicy?view=teams-ps)
defines the group and Int32 rank parameter set. The SDK keeps its existing native
request protocol and does not infer server rank limits or effective user state.
