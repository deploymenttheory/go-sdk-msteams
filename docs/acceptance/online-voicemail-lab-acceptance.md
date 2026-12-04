# Online voicemail lab acceptance

MSTEAMS_LAB_READ_ONLY=1 and MSTEAMS_LAB_IDENTITY_FILE enable
TestAccOnlineVoicemailReadOnly using the existing private dedicated identity.
MSTEAMS_LAB_AUTH_METHOD selects certificate (default) or client-secret. The test
reads Global and a locally filtered list. Both actual credential-mode attempts
returned resource HTTP 403; list and optional PowerShell comparison were not
reached. No unsupported mode or feature/RBAC cause is inferred from denial.

Optional MSTEAMS_LAB_POWERSHELL_ORACLE=1 and the absolute pinned module path enable
a certificate-authenticated Global read. The script checks Core/PolicyRp/baseline
hashes and tenant binding, and projects Description, EnableTranscription and the
constant duration string. Child output is bounded/cleared and never retained.
Mixed/incomplete/wrong-tenant projections fail locally. Scalar equality would not
establish voicemail delivery, audio-file resolution or effective assignments.

Future policy persistence acceptance requires an owned unassigned policy, explicit
mutation opt-in and a private tenant/identity-bound journal. Record intent before
Create; verify a non-default Boolean/duration, sparse update omission and explicit
null/zero, list, delete and confirmed absence. Audio references and languages must
use controlled fixtures with independently verified prerequisites. Resolve ambiguous
writes through ownership-bound reads instead of replay/compensation.

User/group/tenant assignment changes and Global edits require consequential opt-in,
controlled subjects, assignment snapshots and an explicit restore plan. Observe
group job status separately from policy/effective behavior, with bounded caller-chosen
waits and unknown states preserved. Native null/empty and Priority zero/omission need
separate cases from the PowerShell binding composition. User/tenant grants,
Global changes and broader binding scenarios remain unqualified under #186;
the selected owned CRUD and empty-group workflows are described below.


`TestAccOnlineVoicemailPolicyGroupAssignment` is a separate owned tenant
scenario using the existing dedicated empty group. It creates two owned policies,
checks generic assignment create/update/delete, then native rank1 grant and empty
restoration with six independent pinned comparisons. Four journal entries include
a durable native-submission barrier protecting both policies after interruption.
Unknown/lost native submission cannot be cleaned from empty reads alone; exact
owned Get/List reconciliation is required. Operation IDs remain optional and
operation status is not classified as batch completion or member propagation.
Use the central bound-journal recovery runner for interrupted scenarios. No user,
Global, membership, role or licence is modified.

[Run 47436024936](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47436024936)
passed the voicemail service and aggregate at exact source
`5c7fafc42da7ae8837986b889634f5762e402ca5`. Its immutable CI guards require six
group comparisons, all four group journals and independent cleanup, plus the
separate CRUD journal. Public checks passed; artifact counters and payload
fidelity were not separately inspected. This qualifies the selected group
configuration workflow, not user/default grants, operation completion or member
propagation. Broad #186 remains open.


With explicit mutation/journal opt-in, the pinned module/oracle and the existing
`MSTEAMS_LAB_GROUP_FIXTURE_FILE`, select the group scenario with:

```sh
go test -count=1 -run '^TestAccOnlineVoicemailPolicyGroupAssignment$' -v ./tests/integration/lab/online_voicemail_policy
```
