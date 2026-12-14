# Online voicemail policies

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `DeleteById` | One DELETE using the supplied identity. |
| `GetAssignmentOperation` | One explicit read of the returned assignment-operation identifier. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/online_voicemail_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`Client.TeamsAdminAPI.OnlineVoicemailPolicies` exposes compiled ConfigAPI policy
CRUD/list and separately generated assignment operations.

CRUD `Settings` contains all thirteen source fields. policy.Set/Null preserve
omitted/value/null, false and empty strings. ShareData remains represented in the
8.1.0 surface. Audio-file fields are references; the SDK never opens/uploads them.
No recording-length range, language-pair restriction or tenant default is inferred
from mutable documentation. Read snapshots preserve received fields and raw future
data. Ordinary formatting is redacted; callers retain HTTP metadata/raw responses.

TimeSpan stores the full signed .NET 100ns tick range. TimeSpanFromTicks and
TimeSpanFromDuration construct typed values; the latter rejects sub-tick precision.
JSON uses Newtonsoft's constant duration string, including signs/days/seven-digit
fractions. ParseTimeSpanConstant accepts that wire form with overflow checks;
broader CLR/PowerShell locale/input binding remains separate qualification. Null
duration is distinct from omitted/zero. No seconds/ISO-8601 substitution is made.

Compiled CRUD uses the shared direct-policy protocol, MPACmdlet, command name and
fresh UUID correlation, with first-slash scope escaping. The generated assignment
adapter uses lazy per-service forest discovery, a target-URI header and separately
escaped full route segments. Both share the injected Teams scope/session, token
lifecycle and destination/audience guards; the discovered forest is only a header.
CRUD calls do not bootstrap generated discovery or look up users through Graph.

User/tenant success is HTTP 200. Group submission accepts 202 or 204; 202 retains
acceptance and an optional capitalized OperationId. Missing ID stays missing, and
malformed accepted JSON preserves the result/response with ErrDecode. Operation
reads use a separate route and lower-camel status fields, retaining open status,
timestamp text, count presence and raw user/future fields. No terminal-state or
effective-assignment inference, implicit polling or job deletion is provided.
An HTTP 200 operation response containing JSON `null` is invalid and returns
`client.ErrDecode` with the actual HTTP response retained. Object responses may
omit fields or contain future status values; no required status enum is inferred.

### Executed owned CRUD

`TestAccOnlineVoicemailPolicyCRUD` passed with certificate and client-secret authentication.
It creates an owned unassigned policy, checks non-default read-back, updates a
setting while verifying omission, checks the list and independently verifies
selected HTTP404 and list absence after deletion. Each run has two public
MicrosoftTeams 8.1.0 read comparisons and one cleaned private journal entry.
The sparse description update preserves disabled transcription. The pinned
comparison covers Description, EnableTranscription and MaximumRecordingLength.

The actual HTTP201/204 replies, created/updated JSON, owned list and deleted404
body supply `TestUnitOwnedCRUDUsesAcceptanceResponses`. Unit checks retain exact
requests, typed settings, complete snapshots and typed errors. CI requires every
CRUD milestone, both comparisons and verified journal cleanup. Global, grants,
media behavior and remaining command/parameter variants are separate scenarios.

### Dedicated empty-group acceptance

`TestAccOnlineVoicemailPolicyGroupAssignment` uses the existing strict tenant-bound
empty group, two newly owned policies with disabled transcription, generic group
create/update/delete and typed `AssignGroup` with explicit rank1. Six pinned
PowerShell comparisons cover the unchanged-empty, created, updated, deleted,
native-granted and restored-empty configurations. No user/default/member change
or voicemail playback is inferred.

A family-specific durable barrier is planned before the native POST and depends
on both owned policy intents. HTTP202/204 alone cannot release it. Independent
complete exact owned Get/List read-back is required before its receipt is applied;
a lost/unknown submission with empty, foreign, denied or incomplete state retains
the barrier and both policies across reopening. Once the owned configuration was
observed, shared recovery restores empty state and guards policy deletion. The
normal group scenario cleans four journal entries (five including separate CRUD).

The optional operation getter is invoked only for a nonempty actual returned ID,
after the barrier's observed-state receipt is durable. Status text remains open;
neither a202 nor a batch status is counted as member propagation. A readonly
operation failure retains its original error while owned-state recovery proceeds.
The central recovery runner registers these fixture-bound handlers. The selected
CI step captures only fixed group/native/optional-operation response namespaces.

The service and aggregate checks passed in
[run 47436024936](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47436024936)
at `5c7fafc`. The checked source requires all six comparisons, four group
journals and independent cleanup. This qualifies the selected empty-group
configuration workflow; it does not establish user/default grants, operation
completion, member propagation or voicemail playback.


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
