# Education assignments app policy lab acceptance

On 2026-11-21, TestAccEducationAssignmentsReadOnly attempted a compiled
TeamsEducationAssignmentsAppPolicy Global read using the dedicated lab SPN with
client-secret and certificate authentication. Both actual resource reads returned
HTTP 403. No response payload, tenant/client ID, API key or credential was retained
in the repository. Filter/list and optional pinned comparison were not reached.
No policy, assignment app setting, role, consent or privilege changed. This
authorization failure does not establish server availability or successful CRUD.

These historical denials apply to the named revision and identity. Current
execution reports establish current resource access; no role, consent or licence
change is implied by the tests.

The read-only harness gates credential access, bounds execution and optional
oracle output, binds source comparisons to the canonical tenant and requires all
five typed nullable settings. It rejects wrong/missing fields, wrong tenant,
invalid URL models, trailing output and missing/ambiguous Global selections.
Canonical comparisons use typed getter projections, including last valid
case-insensitive property values, rather than received key spelling. The optional
certificate oracle pins the 8.1.0 module/Core/PolicyRp baseline, performs one
Global read, and disposes its certificate/session. No writes run.

Remaining qualification includes authorized read/list/filter and pinned comparison;
non-default setting updates/read-back and restoration; source URL/null/empty/Force
and server validation; cloud/authentication coverage and effective parent digest,
MakeCode and TurnItIn behavior. The public baseline has Get/Set only; private Core
New/Remove/Grant classes do not imply public create/delete/assignment operations.
Current delivery is tracked by [#186](https://github.com/deploymenttheory/go-sdk-msteams/issues/186).

## Manual MakeCode update and restoration

`TestAccEducationAssignmentsPolicyUpdateRestore` supplies the missing supported
Set scenario. It requires explicit consequential enablement, a private bound
journal, and the pinned read oracle before credentials are loaded. A readable
Global original must have `MakeCodeEnabledType=Disabled`. The test journals only
that string, sets `Enabled` through one sparse PATCH, verifies preservation of
the other four known fields, then restores `Disabled` and independently checks
the original getter projection. Three pinned comparisons are mandatory: original,
changed and restored. No successful live execution is claimed by registration.

Microsoft documents the two test values in
[Set-CsTeamsEducationAssignmentsAppPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/set-csteamseducationassignmentsapppolicy?view=teams-ps).
They are fixture preconditions; the SDK's source-compatible strings remain open.
No MakeCode activity, parent digest, TurnItIn operation or partner URL is invoked.
TurnItIn URL/key values are compared transiently but never written, journaled or
logged. Effective assignment-app behavior and EDU licensing remain separate from
persisted configuration proof.

Recovery gets a fresh bounded context after failure or cancellation, reads current
state and refuses null/foreign/unsupported originals or independent current values.
It writes only the journaled MakeCode setting; independent changes to other fields
survive. The existing tenant mutation lock and an exclusive lab window are required
because reads and writes are not atomic. Retain journals until verified cleanup.
