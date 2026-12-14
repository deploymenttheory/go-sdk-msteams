# Meeting-template permission policies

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_meeting_template_permission_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsMeetingTemplatePermissionPolicies` for the five
public compiled MicrosoftTeams 8.1.0 commands and their nine parameter sets.

This family uses direct compiled PolicyRP routing for CRUD and grants. Grant's
parameterless Identity set has no source operation and rejects locally. User,
group and tenant scopes preserve nullable versus empty policy names. Group Rank
is a required signed Int32; zero and negative values are sent unchanged. The
tenant grant preserves the source's capitalized `PolicyName`, null
`additionalParameters` and Boolean `forceSwitchPresent`. HTTP acceptance does not
prove propagation or effective assignment.

`ScalarSettings` preserves omitted/null/value Description and
DefaultMeetingTemplateId. These source strings have no inferred enum, GUID or
length validation. `HiddenTemplate` preserves Identity, nullable/missing Id and
unknown response fields; an explicit null Id setter fails like the pinned class.
`NewHiddenTemplate` is a pure local constructor accepting a Go string.

The dedicated lab SPN uses Teams Administrator; no additional permissions were
granted for this service. Global read/list and owned create/read/update/list/delete
passed under certificate and client-secret authentication. Created/updated
getters matched the pinned module; a description-only update preserved the bound
empty hidden-template list. Deletion required GET404 and list absence. Tests use
uniquely named unassigned policies and private recovery journals.

See [qualification details](../../../docs/acceptance/meeting-template-policies-lab-acceptance.md).

## Populated-list authorization comparison

Populated-list create was also attempted using actual IDs read from the tenant's
first-party template configuration. With certificate and client-secret
application authentication, both the native SDK and pinned PowerShell 8.1.0
returned PolicyRP `40013` with an embedded downstream HTTP `401`. These matching
failures are not successful populated-list CRUD. The exact response is retained
as `testdata/create_populated_denied_400.json` and feeds a unit error test.

`TestAccMeetingTemplatePermissionPopulatedAccess` continuously checks that
specific native/module outcome and independently verifies absence for two
journaled SDK-owned intents. CI requires its native denial, pinned comparison
and cleanup markers, plus both cleaned entries. If the backend starts accepting
these requests, this check fails so qualification can be updated.

`TestAccMeetingTemplatePermissionPopulatedCRUD` retains the full nonempty-list
scenario: create with an existing ID, description-only update preserving that
ID, Add/Remove to another existing ID, clear, list and delete. It remains
explicitly pending, rather than being counted as a pass. Delegated
qualification is awaiting access to the signed-in browser; both the Chrome
connector and an approved local check encountered EPERM reading its debugging
connection file. No additional roles, permissions or licenses were changed.

The successful empty-list CRUD test separately checks the actual serialized
PATCH bytes, proving that the hidden list and default-template setting were
omitted from the description-only request. Its empty-list state alone is not
used to establish nonempty-list preservation.

[Microsoft's command reference](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamsmeetingtemplatepermissionpolicy?view=teams-ps)
requires existing template IDs. The test looks those up instead of assuming an
example ID exists in the lab.
