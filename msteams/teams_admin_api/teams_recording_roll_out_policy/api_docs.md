# Teams recording rollout policies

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_recording_roll_out_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsRecordingRollOutPolicies` for the pinned compiled
Get/New/Set/Remove/Grant surface. Public Go method names do not include a module
version.

MeetingRecordingOwnership is an opaque nullable source string, with
policy.Field[string] preserving omission/null/empty bindings. No enum restrictions
or deprecation behavior are invented locally. The lab demonstrated persistence
of MeetingInitiator and MeetingOrganizer; this does not establish where an
actual meeting recording is stored.

The shared compiled provider preserves first-slash identity escaping, exact Global
ordering, literal filter whitespace, MPACmdlet/command headers and optional string
Force. It performs no modern tenant discovery. Writes never replay automatically.
RawFields and owned RawJSON retain the full response. UpdateById sends one sparse
PATCH using the supplied identity in its route and Identity body field. It returns
the server Policy, or nil for an empty response, and retains the HTTP response on
API or decode errors. Read back explicitly with GetById when needed.
Grant requires one explicit scope and preserves nullable policy names, signed group
rank and tenant Force; propagation needs independent qualification.

Both application auth modes passed Global read/list and owned native CRUD. The
owned policy starts with MeetingInitiator and is updated to MeetingOrganizer;
read-back and two pinned PowerShell comparisons verify persistence. The test
checks that the actual sparse PATCH body contains only Identity and the selected
setting. It then lists, deletes and requires independent typed GET404 plus list
absence. Recovery intent precedes create. The tested role is Teams Administrator.
No Global/default assignment, user/group, license or privilege is changed.

Nine permanent sanitized service response files supply unit response fixtures.
Grant persistence, effective storage behavior, null/empty persistence, delegated
flows and other clouds remain separately unqualified. The pinned module/source
and actual API results are retained as the baseline contract; a current command
reference URL redirects to the general module index.

See [qualification](../../../docs/acceptance/personal-recording-lab-acceptance.md).

The recorded tenant runs predate the direct UpdateById refactor. Offline tests
reuse their sanitized response fixtures; this change has not been rerun live.
