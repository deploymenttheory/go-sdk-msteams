# Teams files policies

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_files_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsFilesPolicies` for the compiled MicrosoftTeams 8.1.0
files policy resource. The SDK runs native Go without a PowerShell runtime.

All four settings are `policy.Field[string]`: NativeFileEntryPoints,
SPChannelFilesTab, DefaultFileUploadAppID and FileSharingInChatsWithExternalUsers.
The latter two Go names preserve source JSON tags DefaultFileUploadAppId and
FileSharingInChatswithExternalUsers. A zero Field omits a setting, `policy.Set`
binds a value and `policy.Null` binds JSON null. Empty and null remain distinct.
The source setters impose no enum, GUID, length or cross-field rule; server
constraints remain separately qualified. Native JSON requires actual strings and
does not emulate arbitrary shell coercion.

Pass the full identity explicitly. Compiled identities split at the first slash
and escape the remainder as one opaque name. Wildcard whitespace stays literal.
Read models preserve nullable getters, RawFields and owned RawJSON. Marshaling a
read model returns its received snapshot; use request settings for changes.
UpdateById sends one sparse PATCH using the supplied identity in its route and
Identity body field. It returns the server Policy, or nil for an empty response,
and retains the HTTP response on API or decode errors. Read back explicitly with
GetById when needed. Bound CRUD Force serializes as a string.

Compiled grants preserve nil versus empty PolicyName. User and tenant PATCH
include additionalParameters:null; tenant uses capitalized PolicyName and Boolean
forceSwitchPresent. Required group Rank is signed Int32 and always sent,
including zero/negative values. Empty/mixed scope rejects before credentials/HTTP;
a parameterless Grant is rejected locally without HTTP. Group 202 is decoded as the compiled policy model; raw future fields/HTTP
metadata remain available without inferred polling or effective assignments.
Mutations never replay automatically.

See [unit tests](service_test.go)
and [lab acceptance](../../../docs/acceptance/files-policy-lab-acceptance.md).
All five commands/nine sets have native mappings. Issue #120 stays open for full
command and successful tenant qualification.

### Executed owned policy CRUD

`TestAccFilesPolicyCRUD` passed with certificate and client-secret
authentication. Each run creates an unassigned policy, verifies non-default
read-back, applies a sparse update, checks its list entry and verifies deletion
through selected HTTP404 and independent list absence. Two pinned public
MicrosoftTeams 8.1.0 reads agree with the full canonical getter projection.
Creation verifies `NativeFileEntryPoints=Disabled` and `SPChannelFilesTab=Enabled`;
update changes `SPChannelFilesTab=Disabled` while preserving omitted native entry points.

The actual create/update/delete replies, created/updated reads, owned list and
missing-policy JSON supply `TestUnitOwnedCRUDUsesAcceptanceResponses`. The test
checks exact request bodies, omitted settings, the single PATCH and response handling,
typed fields and complete raw snapshots. CI requires all four CRUD milestones,
both oracle comparisons and one cleaned journal entry. Global is never edited.
Assignments, effective end-user behavior and remaining parameter variants are
separate acceptance scenarios; these CRUD results do not close the parity ticket.

The recorded tenant runs predate the direct UpdateById refactor. Offline tests
reuse their sanitized response fixtures; this change has not been rerun live.
