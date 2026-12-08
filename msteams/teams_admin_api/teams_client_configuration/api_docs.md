# Teams client configuration

Use `sdk.TeamsAdminAPI.TeamsClientConfigurations` for the compiled
MicrosoftTeams 8.1.0 TeamsClientConfiguration resource. Its baseline exposes
read/list and update operations. SDK runtime calls require no PowerShell.

| Operation | API | Behavior |
|---|---|---|
| Read | GetById | One compiled GET with explicit full identity |
| List/filter | List / ListFiltered | Bare collection; exact Global first; local Identity/Tag wildcards |
| Sparse update | UpdateById | One compiled PATCH; at least one bound setting |

Select Global explicitly when reading/updating tenant settings. Compiled filters
keep whitespace literal. There is no evidenced create/delete/grant operation for
this configuration resource.

## Settings and snapshots

All 17 source settings have typed `policy.Field[T]` values: thirteen nullable
Booleans and four nullable strings. A zero Field omits a setting; `policy.Set`
binds a value and `policy.Null` binds null. Empty strings and false stay explicit.
RestrictedSenderList is opaque text. ContentPin, ResourceAccountContentAccess and
UseUnifiedDomain are also strings. The SDK adds no list splitting, sender/domain
normalization, numeric conversion, string enums, length or cross-field rule.
Future string values and ContentPin leading zeros remain unchanged.

```go
settings := teamsclientconfiguration.Settings{
    AllowEmailIntoChannel: policy.Set(false),
    RestrictedSenderList: policy.Set(""),
    UseUnifiedDomain: policy.Null[string](),
}
result, response, err := sdk.TeamsAdminAPI.TeamsClientConfigurations.UpdateById(
    ctx, "Global", teamsclientconfiguration.UpdateRequest{Settings: settings},
)
```

The example requires appropriate tenant authorization; server null/empty and
feature behavior remain separately qualified. Read models preserve nullable
known fields, RawFields and an owned complete RawJSON snapshot. Marshaling a read
model returns its received snapshot; use Settings to make changes. Known fields
require actual JSON string/Boolean types. Arbitrary source Newtonsoft primitive
coercions and public PowerShell binder behavior are separate boundaries.
AllowScopedPeopleSearchAndAccess uses the baseline JSON name
AllowScopedPeopleSearchandAccess.

## Partial updates and verification

`UpdateById` sends the supplied identity and only bound settings in one PATCH.
It returns the server configuration, or nil for an empty response, and retains
the HTTP response on decoding or remote errors. Read original settings explicitly
when needed for later restoration. A bound CRUD Force switch serializes as a
string, including false; Force alone is not a setting. Mutations never replay.
Read-back and restoration are separate caller operations. HTTP acceptance is
separate from persistence and effective client behavior.

See [unit tests](service_test.go)
and [lab acceptance](../../../docs/acceptance/client-configuration-lab-acceptance.md).
Both commands and all three exact parameter sets have native/test mappings.
Issue #112 and full command/tenant qualification remain open.

The direct-update refactor was verified offline. Historical tenant results above
predate this change; no live acceptance run was performed for the refactor.
