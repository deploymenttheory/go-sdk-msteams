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

Assignment proof includes application-access user/group, media-logging
user/group and messaging group scenarios. The dedicated Calling group workflow
also passed in [run 47390264388](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47390264388)
at `defdc95`: two owned policies, configured rank 1, assignment create/update/
delete and native grant, six pinned comparisons and four independently cleaned
partition journal entries with zero unresolved cleanup. Its 16 sanitized response
payloads were uploaded and their hashes and byte counts verified. The ordinary
SDK regressions retain these actual responses, including empty write receipts.

AppSetup now has its own typed group lifecycle, central recovery registration and
bounded capture at `05e8693`. [Its focused tenant run](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47399711665)
passed reads, CRUD and group assignment with zero skips, all six group
comparisons and four cleaned journal entries with zero unresolved cleanup. All 16
uploaded response payloads matched their manifest hashes and byte counts; the
ordinary SDK regression suite retains those reviewed responses. Calling,
Messaging and AppSetup use shared private fixture binding and recovery guards,
while family-specific requests retain concrete SDK types and settings. The shared
recovery refuses foreign assignments and prevents policy deletion until assignment
absence is independently established.

Call Park also passed its group lifecycle in
[run 47408466274](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47408466274),
at `f11d925`: six comparisons, four cleaned partition entries, zero unresolved
cleanup and no skips. Its 16 verified responses retain the ConfigAPI native
empty204/Accepted=false receipt and generic assignment reads/writes/errors in
ordinary SDK regression coverage.

Calling's dedicated user grant and explicit-null clear also passed in
[run 47414613497](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47414613497),
at `be9d68b`: three independent comparisons, two cleaned user journals and zero
unresolved cleanup. Its five-suite Calling partition cleaned all six entries.
The effective projection was freshly empty before mutation and independently
restored to empty; no literal Global grant was inferred. Both service jobs passed,
but aggregate reporting failed after the separate unsafe audio artifact was
removed. This qualifies the selected Calling user scenario rather than the
overall workflow or another family's grants.

The separate `TestAccCallingPolicyOwnedUserBaseline` tenant scenario is pending
live execution. It uses that same dedicated user only after fresh SDK and pinned
PowerShell reads agree on an empty effective assignment. Two same-run owned
policies provide the sequence empty → A → B → A → empty, with five independent
assignment comparisons. The B → A step invokes the native grant through a strict
owned Direct-assignment helper and compares the restored projection with the
actual A baseline. An ambiguous B write fails qualification without replay.
One durable outer snapshot, persisted before seeding A, records the actual empty
original, bound user and exact same-run A/B names. Interrupted recovery clears
only either exact owned Direct assignment to that original empty state. Both
owned policy deletions independently require empty assignment and confirm policy
absence. CI requires all five stages, five comparisons and three cleaned journal
entries; it exports no user response captures. This scenario does not qualify
journal restoration to an arbitrary pre-existing nonempty or inherited baseline.
No new fixture, user provisioning, licence or assignment to Global is introduced.

These workflows do not qualify every family's grants, alternate ranks, user
inheritance or tenant defaults. Source readers must distinguish direct and group
provenance rather than infer precedence from HTTP acceptance or source-array
order. Education Assignments MakeCode update/restore passed separately in
[run 47385527855](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47385527855),
at `db6ed70`, with three pinned comparisons, one cleaned journal and zero unresolved
cleanup. That Get/Set proof does not invent a grant surface.

User scenarios require a qualified baseline on the dedicated bound user and
restoration of its original direct assignment. Eligibility of that fixture for
one policy family does not prove eligibility for another. Cross-group precedence
needs a second controlled empty group or safely provisioned owned group with
independent cleanup; the currently supplied single-group fixture does not prove
priority ordering across groups. Tenant-default grants need an authoritative
original/default snapshot and independent read-back before a consequential test;
reading the Global policy resource alone is not proof of its assignment state.

Meeting Policy passed its dedicated-empty-group lifecycle/native grant scenario
in [run 47426328243](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47426328243)
at exact source `2513e5986128aa950120184cec7611854a5fe7f3`. It used the bound
fixture and shared recovery, with two owned policies containing Description and
AllowIPVideo=false. The group scenario passed six pinned comparisons and cleaned
three journal entries; the whole service cleaned four entries with zero unresolved
cleanup and no skips. All 16 uploaded payloads passed manifest hash/byte and privacy
checks and now drive ordinary response regressions. It does not qualify user grants,
defaults, propagation or rank precedence.

Online Voicemail also passed its owned empty-group workflow in
[run 47436024936](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47436024936)
at `5c7fafc`, including the service and aggregate checks. CI requires six group
comparisons, four group journals and independent cleanup, plus its separate CRUD
journal. A durable native-grant dependency prevents deleting the owned policies
after an ambiguous submission until exact owned group state is established.
This is selected group-configuration proof, not user/default grants or operation
completion; response payload fidelity and counters were not separately inspected.

Known external/populated prerequisites remain explicit. Shared-calling populated
policy tests need a real resource account and two unassigned emergency callback
numbers. Meeting-template-permission populated creates return the recorded
app-only denial and need separately qualified authentication/fixtures for full
success. Broader source-list edits, effective client behavior, user propagation,
delegated flows and other clouds retain their existing service-specific limits.
No licence, role, consent or caller-owned policy is changed to bypass a prerequisite.
