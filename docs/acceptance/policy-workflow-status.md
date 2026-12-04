# Remaining policy workflow work

This checkpoint covers [#184](https://github.com/deploymenttheory/go-sdk-msteams/issues/184)
and [#185](https://github.com/deploymenttheory/go-sdk-msteams/issues/185).
It records scenario availability from services, suite registrations and pending
dispositions. Registration is not evidence that a tenant test passed. Both tickets
remain open until their available workflows and completion checks are satisfied.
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
The PR is pending merge; this branch does not merge or close it.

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
| application_meeting_configuration | Read-only; allow-list update/restore acceptance remains absent. |
| online_voicemail_validation_configuration | Reads plus a pending consequential update/restore scenario with Boolean-only journaling, URI preservation and registered recovery. Successful tenant mutation remains unqualified. |
| privacy_configuration | Exact authorization denial in CI; successful reads pending. This batch adds pending consequential update/restore with durable recovery. |
| audio_conferencing_custom_prompts_configuration | Exact feature-unavailable outcome; successful reads and mutation need resource enablement and prompt fixtures. |
| client_configuration | Read-only; tenant-wide update/restore acceptance remains absent. |
| education_configuration | Read-only; tenant-wide update/restore acceptance remains absent. |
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
