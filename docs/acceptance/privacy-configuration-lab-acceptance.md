# Privacy configuration lab acceptance

`MSTEAMS_LAB_READ_ONLY=1` and `MSTEAMS_LAB_IDENTITY_FILE` enable
TestAccPrivacyConfigurationReadOnly with the existing private dedicated lab identity.
MSTEAMS_LAB_AUTH_METHOD selects certificate (default) or client-secret. The test
reads Global and a locally filtered list. It changes no privacy setting, directory
permission or role. Actual success/denial must be recorded separately from offline
mode routing; neither a token nor an HTTP acceptance proves effective behavior.

On 2026-11-21, both actual credential modes returned resource HTTP 403 for Global.
List and the optional PowerShell comparison were not reached. No response payload
was retained. This establishes a denial with the configured identity, without
inferring an unsupported mode, exact role requirement or feature/license cause.

Optional MSTEAMS_LAB_POWERSHELL_ORACLE=1 with the absolute pinned module directory
enables a certificate-authenticated Global read. The script checks version and
Core/PolicyRp hashes and tenant binding, then projects the four nullable Boolean
settings. Go bounds/clears transient output and rejects mixed output, incomplete
fields, non-Boolean values or a different tenant/identity. No tenant data is retained
in contract reports. This comparison is unqualified until actually run successfully.

## Current authorization and update scenarios

Current delivery is tracked by [#185](https://github.com/deploymenttheory/go-sdk-msteams/issues/185).
Normal CI runs `TestAccPrivacyConfigurationAuthorizationDenied`, requiring exact
HTTP 403 / PolicyRP 40301 and the pinned PowerShell denial. Successful reads remain
pending; denial parity does not establish successful configuration access.

`TestAccPrivacyConfigurationUpdateRestore` now provides a pending scenario for a
separately authorized identity. It requires `MSTEAMS_LAB_READ_ONLY=1`,
`MSTEAMS_LAB_MUTATIONS=1`, `MSTEAMS_LAB_CONSEQUENTIAL=1`, a private
`MSTEAMS_LAB_JOURNAL_DIRECTORY` and the usual bound identity file. Run only in a
dedicated tenant during an exclusive mutation window: this setting is tenant-wide
and neither the service nor journal provides atomic compare-and-swap protection.

The test refuses mutation unless Global is readable and
`DisplayPublishedPhotoDefault` has a non-null original. It journals that Boolean
before submitting a sparse PATCH to invert it. Bounded independent reads verify
the changed value and the three omitted Boolean settings. Cleanup restores only
the journaled setting, and an independent read checks the complete known Boolean
projection. Optional pinned PowerShell comparisons cover original, changed and
restored snapshots. No effective photo-display behavior is claimed.

Cleanup uses a fresh bounded context after failure or cancellation. The
`privacy-configuration` handler is registered in the interrupted-run recovery
entry point. Malformed journals, foreign targets, unreadable current settings and
denied operations remain unresolved. An ambiguous PATCH is never automatically
replayed; recovery reads current state before deciding whether to restore.

The update test stays in `tools/acceptance/pending.json`, outside normal denied-
access CI. No successful tenant mutation is claimed. Synthetic offline recovery
tests cover both Boolean originals, sparse requests, already-restored state,
invalid journals and denied reads/PATCHes/confirmation. Explicit null writes,
other privacy settings, delegated authentication, other clouds and effective
client behavior remain unverified.
