# Supported SDK behavior and known limitations

The SDK is in active development. Use the methods and request types documented
in each resource package; a service field does not imply that every related
Teams administration operation is supported. No supported-release claim follows
from successful client construction or a passing offline test.

## API families and examples

| Area | Implemented capabilities and entry points | Examples |
| --- | --- | --- |
| Microsoft Graph | Teams, channels, membership, sharing, group relationships, team lifecycle operations, app catalog and installation services in [GraphAPI](../../msteams/graph_api/services.go). | [Team creation and asynchronous completion](../../msteams/graph_api/team/example_test.go), [channel lifecycle](../../msteams/graph_api/channel/example_test.go). |
| Calling | Queues, auto attendants and drafts, schedules, audio prompts, templates, mainline attendants, compliance recording and resource accounts in [TeamsAdminAPI](../../msteams/teams_admin_api/services.go). | [Bounded queue inventory](../../msteams/teams_admin_api/call_queues/example_test.go), [attendant construction and inventory](../../msteams/teams_admin_api/auto_attendants/example_test.go), [audio and call-hold composition](../acceptance/call-hold-policy-lab-acceptance.md). |
| Policies and configuration | Typed lifecycle, configuration and assignment methods where the resource API supports them. Singleton configuration does not imply create/delete support. | [Meeting policy](../../msteams/teams_admin_api/teams_meeting_policy/example_test.go), [policy assignments](../../msteams/teams_admin_api/policy_assignments/example_test.go), [configuration status](../acceptance/policy-workflow-status.md). |
| Extensions | AI agents, diagnostics, Shifts, device and tenant reads, migration primitives and unified apps, subject to each backend's restrictions. | [Unified app metadata](../../msteams/teams_admin_api/unified_apps/example_test.go), [AI agents](../../msteams/teams_admin_api/ai_agents/example_test.go). |
| Authentication | Explicit application or delegated providers, supplied tokens and external providers; see the [provider and cloud boundaries](authentication.md). | [Credential-free construction](../../msteams/example_test.go), [workload identity](../../msteams/auth/workload_example_test.go). |

The examples compile in ordinary quality CI. Only examples with an `Output`
comment execute during Go example tests; real operations need the caller's
configured client and permissions. SDK consumers do not install PowerShell.
Selected lab tests use MicrosoftTeams 8.1.0 as an independent comparison tool.

## Operating systems, clouds and authorization

Build, unit, example and race CI cover Linux, macOS and Windows using the toolchain
in `go.mod`. Authentication is portable, but managed identity requires an Azure
host and supports the commercial profile only. Browser/device-code sign-in
requires caller callbacks; password authentication remains subject to tenant
policy and MFA restrictions.

Named cloud profiles are commercial, GCC, GCCH, DoD, China, France and Germany.
Endpoint/profile unit tests do not establish that every backend is available or
qualified in every cloud. The routine service lab uses commercial-cloud
client-secret authentication; the authentication partition separately exercises
certificate authentication. Delegated, managed identity, workload federation and
sovereign-cloud qualification must be assessed from their own actual results.

An acquired token does not establish permission to perform an operation. Graph,
ConfigAPI, PolicyRP and other service audiences remain isolated. The SDK does
not switch identity or authentication mode after a refusal. See
[AppCatalog permission boundaries](app-catalog-permissions.md) for an example
where published operations require delegated access.

## Current limitations and unfinished qualification

The [delivery backlog](https://github.com/deploymenttheory/go-sdk-msteams/issues/6)
tracks CALL, CORE, EXT, POL and LAB work. In particular:

- Voice-user, numbering, routing and emergency administration remains deferred
  under [#19](https://github.com/deploymenttheory/go-sdk-msteams/issues/19) because
  the lab lacks licensing. Existing calling-resource support does not qualify
  those separate voice workflows.
- Private-channel migration is excluded from routine lab acceptance at the
  owner's request. Native HTTP 401 and a failed comparison remain unqualified
  access, not evidence of successful migration.
- Privacy and tenant-abuse operations lack an authorized lab identity. Custom
  audio-conferencing prompts and assignment migration lack resource enablement.
  Denial comparisons establish the observed refusal only.
- Voicemail-validation writes are unqualified: native requests and the pinned
  comparison both returned PolicyRP40301. Changing credential type did not
  resolve the refusal. See [the recorded results](../acceptance/voicemail-validation-lab-acceptance.md).
- Graph lifecycle/membership, delegated policy packages and unified apps, and
  populated resource-dependent scenarios require their explicitly configured
  permissions, identities or fixtures. Pending tests and tests excluded by
  configuration are not passing operations.
- Selected policy assignment reads establish configured assignments, not
  propagation to every user or effective behavior in Teams clients. Populated
  template/provider/list writes and individual setting combinations retain their
  resource-specific limitations.

The maintained [pending scenarios](../../tools/acceptance/pending.json),
[configured exclusions](../../tools/acceptance/skips.json), resource API docs and
[tenant scenario notes](../acceptance/README.md) hold the exact current
prerequisites. Check revision-bound reports for executed results and independent
cleanup. Green selected CI does not mean every optional scenario ran.

## Upgrades and rollback

SDK semantic versions are independent of the optional PowerShell comparison
version. Release publication is currently disabled in
[Release Please](../../.github/workflows/release-please.yml); preparing release
notes is not a supported release or authorization to publish one.

Pin the SDK version or commit selected by your application in `go.mod` and retain
the corresponding `go.sum`. Review the [changelog](../../CHANGELOG.md), affected
resource API documentation and known limitations before updating. Run the
application's build and offline regressions, then its explicitly configured
acceptance scenarios before promoting an update.

To return to a previously verified dependency, use `go get` with that exact
version or commit and review the resulting `go.mod`/`go.sum` changes. Re-run the
same application checks. Restoring an older binary does not undo tenant
mutations: reconcile saved operation identities, finish independently verified
cleanup/restoration, and retain recovery journals for uncertain outcomes.
