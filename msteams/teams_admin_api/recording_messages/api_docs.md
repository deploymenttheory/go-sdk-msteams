# Recording and transcription custom messages

Use `sdk.TeamsAdminAPI.RecordingMessages` with the full caller-supplied identifier, for example `Global/<uuid>`.

| Method | Native operation |
| --- | --- |
| `GetById`, `List` | `Get-CsTeamsRecordingAndTranscriptionCustomMessage` GET |
| `ListFiltered` | GET then local Identity/Tag wildcard filtering |
| `Create` | `New-CsTeamsRecordingAndTranscriptionCustomMessage`, one POST |
| `UpdateById` | `Set-CsTeamsRecordingAndTranscriptionCustomMessage`, one sparse PATCH |
| `DeleteById` | `Remove-CsTeamsRecordingAndTranscriptionCustomMessage`, one DELETE |

Create takes an identifier and `CreateRequest{Settings, Controls}`. Update takes an identifier and `UpdateRequest{Settings, Controls}`. Create returns the stored `*Message` and original POST response, using List and GetById after an empty 201. Updates return the initiating response and any supplied message body. The caller chooses the create UUID; Create sends Identity and its extracted Id metadata. Update and Delete send the full Identity.

`Settings.Description` uses `policy.Set`/`policy.Null` to preserve omission, empty text and null. `Settings.Localizations` is a complete replacement array. A set nil slice sends `[]`; a null array field is invalid. At least one setting is required by Update; Force alone is insufficient. Create permits empty settings. Force is the compiled True/False string when supplied.

`NewLocalization` is a local constructor. It requires a nonempty Language, owns copies of optional text pointers and preserves all six text fields, whitespace and unknown language names. No locale whitelist or text limit is added. Typed response decoding preserves raw presence/future fields and rejects invalid non-null Id, null localization lists and invalid Language setters. Writes use known fields only.

List reads the native bare array with exact Global first. There is no continuation contract. ListFiltered matches Identity/Tag wildcards locally; whitespace is literal and a bound empty pattern is invalid. Identifiers use the native first-slash scope/name route escaping.

The SDK sends create and update requests once. Malformed accepted responses return `ErrDecode` alongside the HTTP response. Calls use the selected Teams audience/origin and compiled headers. See [manual examples](../../../examples/teams_admin_api/recording_messages), [unit tests](service_test.go) and the [historical lab record](../../../docs/acceptance/recording-messages-lab-acceptance.md). Effective client display and current tenant authorization require separate manual validation.
