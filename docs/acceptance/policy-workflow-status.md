# Remaining policy workflow work

This checkpoint retains the delivery history of closed
[#184](https://github.com/deploymenttheory/go-sdk-msteams/issues/184) and tracks
remaining [#185](https://github.com/deploymenttheory/go-sdk-msteams/issues/185) work.
It records scenario availability from services, suite registrations and pending
dispositions. Registration is not evidence that a tenant test passed. Ticket #185
remains open until its available workflows and completion checks are satisfied.
Use actual revision-bound tenant reports for execution results.

## Tenant verification of this checkpoint

[Acceptance run 47310946308](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47310946308)
passed at SDK revision `2284920ca4a5ba18649639be63021c51999dbb4b`, using the
repository secrets through the existing workflow. The authentication partition
passed; service tests used client-secret authentication in the commercial cloud.

- Recording messages: read scenario and both ID/full-identity CRUD scenarios
  passed; four mutation PowerShell comparisons, two cleaned journal entries and
  zero unresolved entries.
- Banner text: read scenario and both ID/full-identity CRUD scenarios passed;
  four mutation PowerShell comparisons, two cleaned journal entries and zero
  unresolved entries.
- Privacy: the authorization-denial scenario passed with HTTP 403 / PolicyRP
  40301 and pinned PowerShell comparison. Successful privacy access and the new
  update/restore scenario remain pending; no privacy mutation ran.

These results establish only the selected scenarios at that revision. They do
not close the remaining compound/configuration workflow gaps listed below.

## Compound workflows (#184)

The batch incorporates head `0a69790c5907145ec42e2982e796911ccd104f64` of
[PR #362](https://github.com/deploymenttheory/go-sdk-msteams/pull/362).
PR #362 merged on 2026-12-04. Its merge does not establish successful execution of
the separately qualified compound workflows below.

| Family | Implementation and remaining work |
| --- | --- |
| recording_messages | ID and full-identity owned CRUD acceptance, recovery and captured-response unit workflows included from #362. |
| teams_custom_banner_text | ID and full-identity owned CRUD acceptance, recovery and captured-response unit workflows included from #362. |
| assignment_migration | Capability-denial comparison exists; successful status reads require feature access. Assignment-changing scenarios need controlled group/policy fixtures and recovery design. |
| policy_assignments | Ordinary and OCE reads pending; qualify jobs, tenant/regional eligibility and assignment-changing fixtures separately. |
| policy_packages | Requires separately supplied delegated identity; application credentials cannot substitute. Custom package and assignment mutations remain unqualified. |
| federation | Existing scenarios retained; shared-state restoration restrictions and broader settings/authentication/cloud coverage remain explicit. |
| meeting_branding | Existing owned lifecycle/recovery retained; broader asset/policy and effective-client behavior remains separately qualified. |

## Configuration workflows (#185)

All twenty resource packages have implementations and offline tests. The table
describes registered acceptance, not full field or tenant coverage. The `teams_`
prefix is omitted below where present in the package name.

| Configuration family | Acceptance / remaining gap |
| --- | --- |
| application_meeting_configuration | Reads plus manual owned-app update/restore from an empty original list. |
| online_voicemail_validation_configuration | Reads plus manual Boolean update/restore; URI omitted from writes and checked independently. |
| privacy_configuration | Exact authorization denial in CI; successful reads pending. This batch adds pending consequential update/restore with durable recovery. |
| audio_conferencing_custom_prompts_configuration | Exact feature-unavailable outcome; successful reads and mutation need resource enablement and prompt fixtures. |
| client_configuration | Reads plus manual AllowOrganizationTab disable/restore from a true original; all other known settings preserved. |
| education_configuration | Reads plus manual EduGenerativeAIEnhancements disable/restore from an Enabled original; other education settings preserved. |
| first_party_meeting_template_configuration | Reads and update/restore; retain documented setting limitations. |
| guest_calling_configuration | Reads and update/restore. |
| guest_meeting_configuration | Reads and update/restore. |
| guest_messaging_configuration | Reads and update/restore; other Boolean/rating settings remain unverified. |
| meeting_broadcast_configuration | Reads and update/restore; enabling providers and populated provider settings remain unverified. |
| meeting_configuration | Reads and update/restore; retain list and external-provider limitations. |
| meeting_template_configuration | Read-only API; no unsupported mutation methods added. Nonempty nested templates need live fixtures. |
| messaging_configuration | Reads and update/restore; populated list replacement/delta/clear remains unverified. |
| migration_configuration | Reads and update/restore; retain documented setting/effective-behavior limits. |
| multi_tenant_organization_configuration | Reads and update/restore. |
| sip_devices_configuration | Reads and update/restore. |
| tenant_abuse_configuration | Exact authorization denial; successful reads and update/restore explicitly skipped with current identity. |
| upgrade_configuration | Reads and update/restore. |
| tenant_migration_configuration | Reads and update/restore from an enabled original only; enabling MMS from a disabled original remains unverified. |

See resource API docs and scenario notes for supported fields and restrictions.
No role, consent, licence or feature enablement changes are made. Missing
prerequisites, incomplete scenarios and unexecuted checks remain outstanding;
denial parity and offline JSON tests do not replace successful tenant workflows.

## Configuration completion review (#185)

The twenty listed families have typed read/update interfaces where supported,
compiled examples and ordinary JSON-backed regressions. The ticket's
`teams_audio_conferencing_custom_prompts_configuration` is implemented by package
`audio_conferencing_prompts` and service `AudioConferencingCustomPrompts`. Its
prompt/package constructors are local builders. Meeting-template configuration
remains read-only; no unsupported singleton create/delete routes are added.

The four manual update scenarios require three pinned read comparisons, one
private restore journal and independent restoration. Routine PR/main runs do not
plan these consequential steps. See the exact selector in the
[acceptance guide](../../tools/acceptance/README.md).

[Manual run 47379557748](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47379557748),
at `adadd325ad26544feee99b0c70ef05c89dcff915`, passed the application-meeting,
client and education configuration updates. Each passed three pinned comparisons
and cleaned its one restore journal, with zero unresolved cleanup. Voicemail
failed on PATCH HTTP 403 after the initial comparison; its one restoration
journal was independently cleaned. This run therefore finished failed.

Isolated journaled voicemail retries classified the native write rejection as
PolicyRP40301. [Certificate run 47392748877](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47392748877)
reproduced the same HTTP 403 with zero unresolved cleanup. This does not identify
a missing role or consent, and changing credential type did not resolve the
operation. The SDK update remains unqualified. The separate pinned PowerShell control on the diagnostic branch also failed its
original-value no-op Set with PolicyRP40301 in
[run 47401092250](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47401092250).
Its HTTP status was unavailable. No Boolean toggle ran, and fresh SDK/PowerShell
recovery confirmed the original pair with one cleaned journal and zero unresolved
cleanup. It retains `sdk_update_qualified=false`; resource-specific authorization
evidence or an already-qualified identity is still required. See the
[voicemail failure evidence](voicemail-validation-lab-acceptance.md).

Residual tenant prerequisites: custom prompts need resource enablement and real
prompt/package fixtures; privacy and tenant-abuse successful reads/writes need an
identity authorized for those resources. Populated meeting-template reads need a
real template fixture. First-party template-list replacement remains unrun
because modifying Microsoft-managed templates cannot guarantee restoration of
their service-update relationship. Broadcast SDN settings need a real provider
and credential. Populated meeting-context and messaging file-list writes remain
unrun, with typed replacement/delta/clear requests covered offline. Effective
client behavior, delegated flows, sovereign clouds and unselected individual
field persistence remain outside the selected commercial app-only evidence.
