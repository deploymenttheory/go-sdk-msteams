# Team template permission policy

Each native method sends its own API request. Resource creation and updates do not read the policy first, perform read-back, or poll for completion. Call `GetById` separately when you need to inspect stored values.

| Method | Behavior |
| --- | --- |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `Create` | One POST; returns the actual policy body when present and the initiating HTTP response. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty successful write can return a nil resource; errors retain the HTTP response, including decoding failures. Mutations are not automatically replayed.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_template_permission_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `TeamsAdminAPI.TeamsTemplatePermissionPolicies` for the public compiled
MicrosoftTeams 8.1.0 Get/New/Set/Remove commands and their five parameter sets.
This resource manages team templates independently of meeting-template permissions.
No Grant command is assigned to this public resource surface.

Description is a nullable opaque string. HiddenTemplates is a constructor-initialized
read-only CLR collection: missing/null input retains an empty list; repeated array
properties append in wire order. Each HiddenTemplate owns Identity, nullable/missing
Id and complete raw fields. An explicit null Id setter fails like the pinned class;
`NewHiddenTemplate` is a pure local string constructor.

Both application auth modes passed empty-list and populated owned CRUD. Populated
IDs were read from the tenant's actual team-template inventory. The test preserves
the list on a description-only update, performs Add/Remove and clear, compares all
public getters with pinned PowerShell four times, lists/deletes and independently
requires GET404/list absence. Journal kind `template-permission-policy` is bound
to its owned resource. Existing templates, Global and assignments are untouched.

Twenty permanent sanitized responses supply unit tests, including full populated
CRUD/list-edit replay. A real populated read exposed an initially ignored JSON
field; that response produced a failing unit regression before the decoder fix.
No separate response store or synthetic successful fixture is used.

Tested permission: dedicated Teams Administrator application role. Additional
binding combinations, effective user visibility, delegated modes, locale-specific
filtering and other clouds remain separate qualification. Sources: pinned Core
TeamsTemplatePermissionPolicy/HiddenTemplate/HiddenTemplates, Get/New/Set/Remove,
PSListModifierHelper, BaseTpm, provider and nested bound-parameter resolver.
[Microsoft reference](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamstemplatepermissionpolicy?view=teams-ps)
requires existing template IDs. See [qualification](../../../docs/acceptance/sip-template-lab-acceptance.md).
