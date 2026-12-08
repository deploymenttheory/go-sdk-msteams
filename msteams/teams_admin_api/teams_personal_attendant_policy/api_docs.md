# Teams personal attendant policies

Each native method sends its own API request. Resource creation and updates do not read the policy first, perform read-back, or poll for completion. Call `GetById` separately when you need to inspect stored values.

| Method | Behavior |
| --- | --- |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `Create` | One POST; returns the actual policy body when present and the initiating HTTP response. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty successful write can return a nil resource; errors retain the HTTP response, including decoding failures. Mutations are not automatically replayed.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_personal_attendant_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsPersonalAttendantPolicies` for the pinned compiled
Get/New/Set/Remove/Grant surface.

All eight source settings are nullable strings: PersonalAttendant, CallScreening,
CalendarBookings, InboundInternalCalls, InboundFederatedCalls, InboundPSTNCalls,
AutomaticTranscription and AutomaticRecording. policy.Field[string] distinguishes
omission, JSON null and bound empty strings. The source setters do not impose
local enums. Current service restrictions stay server-side and retain API errors.

The tested service returns an unprefixed owned identity, rather than Tag:Name.
Use the identity returned by reads; the SDK does not insert a Tag prefix. Unit
fixtures check that shape and its filter behavior explicitly. Scoped route names
still follow the shared compiled first-slash escaping contract. Filter whitespace
is literal. MPACmdlet/command headers are direct, without modern discovery.

Certificate and client-secret lab CRUD use an unassigned SDK-owned policy:
AutomaticRecording=Disabled and AutomaticTranscription=EnabledUserOverride on
create, then a transcription-only update to Disabled. Read-back must preserve the
omitted recording setting; all eight getters match PowerShell twice. List/delete,
typed GET404 and collection absence independently verify cleanup. Intent is
journaled before create. The tested lab role is Teams Administrator.

[Microsoft's current reference](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/set-csteamspersonalattendantpolicy?view=teams-ps)
describes a limited preview and temporary restrictions on the other six settings;
the acceptance scenario uses the two recording/transcription controls. No Global,
user/group assignment, license or role is changed. Full grant/effective behavior,
null/empty persistence, delegated modes and other clouds remain unqualified.
Permanent sanitized TestAcc responses feed the unit tests.

See [qualification](../../../docs/acceptance/personal-recording-lab-acceptance.md).
