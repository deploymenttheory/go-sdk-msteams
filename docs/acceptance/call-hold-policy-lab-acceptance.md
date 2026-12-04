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

The nonexecuting typed example runs locally with `go run ./examples/audio-call-hold`.
The safe writer is the journaled lab scenario above. The TenantGlobal-to-CallHold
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

The eight exported audio/CallHold payloads matched their manifest paths, hashes
and byte counts. Their original sanitization changed matching cross-service IDs
differently and collapsed the two descriptions, so those captures are not used as
composition regression evidence. A narrow follow-up preserves the reserved compact
audio placeholder and the existing fixed initial/updated descriptions, with privacy
regressions. A new capture must verify reference equality and distinct update
values before being promoted to ordinary SDK regression fixtures.
