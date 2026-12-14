# Meeting branding policies

`sdk.TeamsAdminAPI.MeetingBrandingPolicies` manages the compiled `TeamsMeetingBrandingPolicy` resource.

| Method | Native operation |
| --- | --- |
| `GetById`, `List` | `Get-CsTeamsMeetingBrandingPolicy` GET |
| `ListFiltered` | GET then local Identity/Tag wildcard filtering |
| `Create` | `New-CsTeamsMeetingBrandingPolicy`, one collection POST |
| `UpdateById` | `Set-CsTeamsMeetingBrandingPolicy`, one sparse PATCH |
| `DeleteById` | `Remove-CsTeamsMeetingBrandingPolicy`, one DELETE |
| `Assign`, `AssignUser`, `AssignTenantDefault`, `AssignGroup` | One explicit Grant scope |

Create takes `CreateRequest{Identity, Settings, Controls}`. Update takes the caller's identifier and `UpdateRequest{Settings, Controls}`. Create returns the saved policy and original POST response, using List and GetById after an empty 201. An empty update returns a nil policy. Delete returns the HTTP response and error.

`Settings.Fields` uses `policy.Set`/`policy.Null` for presence, including false and empty strings. Asset lists are complete replacement arrays: nil pointers omit a setting; `Assets[T]()` sends an empty array. Order, duplicates and supported null elements are preserved. `NewBackgroundImage`, `NewBrandingTheme`, `NewAssuranceSlate` and `NewReaction` are local constructors. They perform no upload or network request.

Nested writes contain known public properties and nullable defaults. Unknown response fields and original JSON are retained on reads and excluded from writes. Existing HTTPS and model validation remain in place; no extra asset dimensions, size, color or ordering limits are inferred.

User/group/tenant assignment preserves null and empty policy names, tenant Force and Int32 rank. Mutations retain HTTP responses on server or decoding errors and do not retry automatically. Compiled operations use the selected Teams origin/audience and fresh correlation headers. CRUD Force uses the native True/False strings.

See [manual examples](../../../examples/teams_admin_api/meeting_branding), [unit tests](service_test.go) and the [historical lab acceptance record](../../../docs/acceptance/meeting-branding-lab-acceptance.md). Earlier live results qualify the captured protocol and tenant at that time; the refactored API has only been checked offline.
