# Remaining policy lifecycle and assignment work

This review addresses the resource families in
[#186](https://github.com/deploymenttheory/go-sdk-msteams/issues/186). It uses the
existing SDK methods, examples, service JSON, ordinary tests and tenant scenarios.
CRUD existence or a passing generic assignment scenario does not establish every
family's user/group/tenant assignment behavior.

The ordinary mutable families have resource lifecycle scenarios: application
access, online voicemail, app permission/setup, audio conferencing, call hold/park,
calling, channels, Cortana, encryption, events, feedback, files, media connectivity,
meeting/broadcast/template-permission, messaging, mobility, network roaming,
notifications/feeds, personal attendant, recording rollout, room video, shared
calling, Shifts, template permission, update management, VDI, virtual appointments,
voice applications, work load/location, AI, BYOD/desks and IP phone policies.
Their typed requests preserve omission/null/false/empty distinctions and retain
HTTP receipts in ordinary JSON regressions. Execution claims belong to the exact
scenario and revision in tenant reports, not this inventory.

Three distinct surfaces need their actual supported operations. Education
Assignments is Get/Set-only: the new manually selected MakeCode update/restore
fills its missing Set scenario without inventing tagged-policy CRUD or grants.
Shifts App Policy has Global read/update/restore. Media Logging exposes built-in
policies and grants; its existing dedicated user/group scenarios verify clear and
restoration. Upgrade is Get/Grant-only; the migration-option binding regression is
not live user/group/tenant grant proof, and no New/Set/Remove API is inferred.

Assignment proof currently includes application-access user and group scenarios,
media-logging user/group grants, and messaging group grant/configuration lifecycle.
Those proofs do not qualify grants for every other family. In particular, calling
policy still needs dedicated user/group grant, clear and rank scenarios. Existing
assignment source readers must verify direct versus group provenance rather than
infer effective precedence from HTTP acceptance or source-array order.

The next safe extension is a calling-policy group scenario on the bound empty
security group: two owned policies, journaled empty assignment, explicit rank 1,
selected/list read-back, pinned comparisons, clear and independent absence, then
guarded policy deletion only after assignment restoration. Per-family callbacks
must use the existing typed SDK methods and concrete settings; no new remote route
or reflection registry is required. A shared harness is a separate reviewed change.

User scenarios require a qualified baseline on the dedicated bound user and
restoration of its original direct assignment. Eligibility of that fixture for
one policy family does not prove eligibility for another. Cross-group precedence
needs a second controlled empty group or safely provisioned owned group with
independent cleanup; the currently supplied single-group fixture does not prove
priority ordering across groups. Tenant-default grants need an authoritative
original/default snapshot and independent read-back before a consequential test;
reading the Global policy resource alone is not proof of its assignment state.

Known external/populated prerequisites remain explicit. Shared-calling populated
policy tests need a real resource account and two unassigned emergency callback
numbers. Meeting-template-permission populated creates return the recorded
app-only denial and need separately qualified authentication/fixtures for full
success. Broader source-list edits, effective client behavior, user propagation,
delegated flows and other clouds retain their existing service-specific limits.
No licence, role, consent or caller-owned policy is changed to bypass a prerequisite.
