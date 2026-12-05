# Deployment and migration lab acceptance

The project owner has excluded private-channel migration from this lab's default
acceptance scope. Both the backend-authentication probe and status-read test are
explicitly listed in `tools/acceptance/skips.json`; reports retain their skip
reasons and provide no successful migration acceptance evidence. They remain
available through exact manual `include_tests` selection. Private-channel
migration occurs within a tenant, so a single tenant can support a status read;
that read does not exercise the platform-managed migration lifecycle. Other
service acceptance and base application-authentication checks remain enabled.

Private-channel migration status reads have executed and remain failing. Both
native client-secret and certificate reads return HTTP 401; the pinned PowerShell
8.1.0 certificate read also fails before producing an observation. Its HTTP status
is not retained, so the PowerShell failure alone does not establish a matching 401.

The [isolated identity diagnostic](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47377785451)
confirmed, for both credential paths, an enabled application, a direct tenant-wide
Teams Administrator assignment, and no granted Skype/Teams Tenant Admin API
application roles or delegated permissions. All these metadata reads succeeded.
The [exact Graph-grant check](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47378624553)
also confirmed the `Organization.Read.All` application grant for both credentials.
These observations rule out those specific missing-grant or role hypotheses;
they do not prove the cause of the backend rejection or establish successful
migration access.
These historical failures remain recorded here; the configured exclusion does
not resolve their cause or qualify migration support.

Batch deployment and delegated multi-geo cases remain prepared, with the explicit
fixtures described below. These cases grant nothing, create no account/team,
send no notification email and perform no migration. No ambient signed-in browser
or alternative identity is used to bypass the explicitly selected identity.

All cases require `MSTEAMS_LAB_READ_ONLY=1` before credentials/fixtures are read.
Batch and private migration use the existing explicit private lab identity.
`TestAccBatchDeploymentStatusReadOnly` also requires private JSON at
`MSTEAMS_LAB_BATCH_STATUS_FILE`, with tenant_id and a known existing
orchestration_id. Tenant must match the selected identity. It reads one raw
status and does not poll, submit or interpret Completed as success.

`TestAccPrivateChannelMigrationReadOnly` reads the bound tenant observation and
checks the returned tenant identity. Optional `MSTEAMS_LAB_POWERSHELL_ORACLE=1`
and absolute `MSTEAMS_LAB_MODULE_PATH` enable the existing hash-guarded read-only
child for these two cases. It executes only the selected Get status command,
uses certificate app auth without prompts, bounds/transiently consumes stdout,
discards stderr and publishes no IDs/tokens/status/error contents. Batch text and
selected migration tenant/status/detail fields are compared; this does not claim
live timestamp normalization or every parameter/error branch.

`TestAccMultiGeoRegionReadOnly` requires a separate private
`MSTEAMS_LAB_REGION_FILE`; when absent it explicitly skips, even if other read-only
tests are enabled. Its JSON contains tenant_id, identity_id (selected user GUID),
cloud (commercial/gcc), entity_id, entity_type (User/Group), and tokens. The token
inventory must contain exactly the key returned by
`auth.TokenRequest{Audience: audience, Scope: audience+"/Region.Read.All"}.TokenKey()`
for audience https://migrationsvc.teams.microsoft.com, with access_token and
RFC3339 expires_at. Keep this private data outside the repository. Opaque token
claims/consent are not inferred; the caller explicitly provisions the delegated
identity and server remains authoritative. The app SPN cannot satisfy this case.
A matching delegated PowerShell session/oracle remains further qualification.

With explicitly selected private inputs, run only the intended case:

```sh
go test -count=1 -run '^TestAccBatchDeploymentStatusReadOnly$' ./tests/integration/lab/batch_deployment
go test -count=1 -run '^TestAccPrivateChannelMigrationReadOnly$' ./tests/integration/lab/private_channel_migration
go test -count=1 -run '^TestAccMultiGeoRegionReadOnly$' ./tests/integration/lab/region
```

Never automate deployment submission merely to obtain a status fixture. Before
consequential acceptance, settle disposable teams/users, licensed owners,
notification recipients, a pre-write journal, accepted/lost-response recovery and
evidence-backed cleanup. No orchestration cancellation/deletion or per-team status
grammar has been assumed. Native tokens, configured cloud routes, offline tests
and empty/failed reads do not establish permission, feature availability or success.
