# Call hold policy lab acceptance

`TestAccCallHoldPolicyReadOnly` requires `MSTEAMS_LAB_READ_ONLY=1` before it
reads the selected private identity file. It reads compiled Global and a Global
filtered list, selects one exact case-insensitive Global identity (allowing
Tag:Global as a separate match), and compares the four nullable string getters.
It performs no policy, assignment, directory, role or consent writes.

Use `MSTEAMS_LAB_IDENTITY_FILE` and `MSTEAMS_LAB_AUTH_METHOD=client-secret` or
`certificate`, with mutation/consequential opt-ins unset, then run:

```sh
go test -count=1 -run '^TestAccCallHoldPolicyReadOnly$' -v ./tests/integration/lab/teams_call_hold_policy
```

The earlier 2026-11-21 Global HTTP403 observations were superseded by later
successful selected reads and owned unassigned CRUD acceptance. The existing
`TestAccCallHoldPolicyCRUD` creates a unique policy using the dedicated
`call_hold_audio_file_id` fixture, checks non-default values, updates Description
alone while preserving audio/streaming fields, and independently verifies deletion.
It does not qualify assignments or playback.

Optional comparison additionally requires `MSTEAMS_LAB_POWERSHELL_ORACLE=1`
and an explicit pinned `MSTEAMS_LAB_MODULE_PATH`. The certificate oracle checks
the manifest/Core/PolicyRp hashes and tenant binding, invokes only compiled Get
Global, requires all four getter properties and disconnects. It neither invokes
modern Grant nor requests flight/role changes. The bounded decoder rejects
mixed/trailing output, unknown outer fields, wrong tenant/identity and incomplete
or non-string/non-null projections. Missing native wire properties use the
nullable Core getter presentation while complete raw snapshots remain available.

`TestAccAudioCallHoldComposition` adds a separate owned-upload composition in
`call_integration`. It imports generated WAV
under TenantGlobal, journals the upload and dependent unassigned policy before
writes, checks the returned audio ID through policy create/read and sparse update,
and establishes policy absence before audio soft deletion. It uses the existing
centrally registered recovery handlers after interruption. Five pinned read
comparisons include a Global comparison before the first write. No default,
account, user or group assignment is changed.

The composition needs the normal explicit mutation/journal/identity/module
configuration, but no pre-provisioned call-hold audio ID:

```sh
go test -count=1 -run '^TestAccAudioCallHoldComposition$' -v ./tests/integration/lab/call_integration
```

The [manual examples](../../examples/teams_admin_api/teams_call_hold_policy/README.md)
make one service call each; `Create` requires an uploaded audio file ID and
`UpdateById` sends one sparse PATCH. Read-back is a separate `GetById` call.
The journaled lab scenario above exercises the typed composition and verifies
restoration. Its offline regression runs with
`go test -run '^TestUnit' ./tests/integration/lab/call_integration`. The TenantGlobal-to-CallHold
scope follows [Import-CsOnlineAudioFile Example3](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/import-csonlineaudiofile?view=teams-ps#example-3).
Auto attendant and call queue imports use their separate application scopes.
Assignments, playback, explicit null updates and cloud/flight availability remain
separate qualification work. Offline examples and regressions do not prove them.

[Run 47408466274](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47408466274),
at `f11d925`, passed the audio/CallHold scenario with all six phase markers, five
pinned comparisons, two cleaned journal entries and zero unresolved cleanup.
The complete call-integration partition also passed its schedule/attendant case:
two tests, zero skips and five cleaned entries in total. No assignment or playback
qualification is implied.

Earlier captures changed matching cross-service IDs differently and collapsed the
two descriptions. A later review also found tenant identifiers in compact URL
paths, which the original privacy guard missed. Both affected audio artifacts
were removed after local encrypted recovery and cleanup evidence was preserved;
neither capture was promoted into source fixtures. The sanitizer now maps compact
URL-path identifiers into its reserved namespace, including escaped paths, and
the independent export guard rejects unsanitized compact path identifiers.

[Run 47422468352](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47422468352),
at `5a9b612`, passed both service and aggregate checks after the fix. Its eight
captures (5,218 bytes) matched every manifest path, SHA256 and byte count and
passed the strengthened privacy guard. Linked audio IDs match across upload,
read, deletion and policy responses; initial/updated descriptions remain distinct
and streaming/deletion transitions are retained. The audio scenario passed five
comparisons and cleaned two journals; the complete two-test partition cleaned
five entries with zero unresolved cleanup. These verified captures can support
ordinary response regressions; assignment and playback remain unqualified.
