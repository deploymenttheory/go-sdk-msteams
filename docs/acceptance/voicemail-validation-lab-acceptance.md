# Voicemail validation configuration lab acceptance

MSTEAMS_LAB_READ_ONLY=1 and MSTEAMS_LAB_IDENTITY_FILE enable
TestAccVoicemailValidationReadOnly with the existing private dedicated lab identity.
MSTEAMS_LAB_AUTH_METHOD selects certificate (default) or client-secret. The test
reads Global and a locally filtered list; it changes no validation setting or role.
Early credential-mode attempts returned resource HTTP 403 before list or
PowerShell comparison. Later baseline and focused runs passed Global reads and
pinned comparisons; current write failures are described below. No payload/URI is
retained in the report, and read success does not establish write authorization.

Optional MSTEAMS_LAB_POWERSHELL_ORACLE=1 with the absolute pinned module directory
enables a certificate-authenticated Global read. The script checks baseline and
Core/PolicyRp hashes plus tenant binding, and projects the nullable Boolean/URI.
Go bounds/clears transient output and rejects mixed/incomplete or wrong-tenant data.
The URI is a returned string, never a fetch target.

## Opt-in update and restoration

`TestAccVoicemailValidationUpdateRestore` now implements the Boolean-setting
scenario with an explicitly selected lab identity. It requires read-only, mutation
and consequential opt-ins plus a private bound journal directory. Run only in a
dedicated tenant with an exclusive mutation window: this changes tenant-wide
voicemail validation and has no atomic compare-and-swap guarantee.

Before writing, the test requires an exact Global identity and a readable,
non-null `AudioFileValidationEnabled` original. It journals that Boolean before
submitting one sparse PATCH with its opposite value. Independent bounded reads
confirm the changed Boolean and the exactly unchanged nullable
`AudioFileValidationUri`. The URI is not sent in the PATCH, fetched, normalized,
replaced or included in the minimal recovery snapshot. Mandatory pinned PowerShell
comparisons cover the original, changed and independently restored projections.

Cleanup uses a fresh bounded context after cancellation or failure. The
`voicemail-validation-config` handler reads current state before deciding whether
to restore the journaled Boolean. It preserves independently changed URI settings,
refuses malformed/missing/null snapshot originals and wrong or missing current
identities, and leaves denied reads/writes/confirmation unresolved. No failed or
ambiguous mutation is automatically replayed. Preserve private journals until
their outcomes are reconciled.

The scenario is registered for exact manual configuration-update selection in
the [acceptance guide](../../tools/acceptance/README.md). Routine CI does not plan
its consequential step; a selected manual run must execute all three comparisons
and clean its journal. No successful write is claimed until that revision's
report passes. Offline recovery tests
use clearly synthetic JSON responses; they verify both Boolean originals,
unchanged and null URIs, independent URI changes, sparse request bodies, invalid
journals and denial handling. They do not establish successful tenant mutations.
The strict canonical lab oracle rejects wrong Boolean/string field types while
the SDK's documented wire-read conversions remain unchanged.

Explicit null URI writes, other settings, effective validation behavior,
delegated authentication and other clouds remain unverified. Current delivery is
tracked in [#185](https://github.com/deploymenttheory/go-sdk-msteams/issues/185).

## Verified write failure and external prerequisite

The native SDK update failed on PATCH HTTP 403 after its original read/comparison
in [manual run 47379557748](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47379557748).
The classified client-secret retry identified PolicyRP40301, and the isolated
[certificate retry 47392748877](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47392748877)
reproduced that native HTTP 403/code. Each original-state recovery completed with
zero unresolved cleanup. Switching credentials did not resolve the operation.

A separate pinned PowerShell 8.1.0 control ran on diagnostic source
`4ef35c55e58fcf895b3599535c47569beb838589` in
[run 47401092250](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47401092250).
It independently compared the complete Boolean/URI original with SDK and
PowerShell reads, journaled the pair privately, and attempted an explicit
original-value no-op Set before allowing a toggle. The non-null URI preflight
passed, but that first Set failed at stage `set`, category `authorization`, with
PolicyRP40301. PowerShell did not expose an HTTP status; its reported status 0
means unavailable, not an inferred HTTP 403. No Boolean toggle ran. Fresh SDK and
PowerShell recovery confirmed the original pair: one journal cleaned, zero
unresolved cleanup. The separate report retains `sdk_update_qualified=false`.

The control refuses null-URI originals before any Set because the PowerShell
string binder cannot establish exact null preservation. That was not the cause
of this run's rejection. Diagnostic code remains separate from the production
SDK and does not substitute a PowerShell implementation for a passing SDK update.

Both native credential types and the canonical certificate PowerShell Set have
now encountered the authorization code. The response does not identify a missing
Entra grant, role, licence or feature. Successful write qualification still needs
resource-specific authorization evidence from Microsoft, or a separately approved
identity known to succeed on this resource. Repeating the same write or granting
broader roles without new evidence is not a fix. Ticket #185 remains open.
