# Teams meeting configuration

Use `sdk.TeamsAdminAPI.TeamsMeetingConfigurations` for the compiled public
MicrosoftTeams 8.1.0 Get-CsTeamsMeetingConfiguration and
Set-CsTeamsMeetingConfiguration cmdlets.

| Native operation | PowerShell behavior |
|---|---|
| `GetById` | Get Identity; explicit Global or full scoped identity |
| `List` | Get with omitted Identity; bare collection, exact Global first |
| `ListFiltered` | Get Filter; local Identity/Tag wildcard matching |
| `UpdateById` | One sparse PATCH with at least one bound setting |

Both commands are compiled Core cmdlets (`BaseTpmGetCmdlet` /
`BaseTpmSetCmdlet` over `TeamsMeetingConfiguration`) that use the direct PolicyRP
provider: GET `/Skype.Policy/configurations/TeamsMeetingConfiguration[/configuration/{Identity}]`
and PATCH on the selected identity. Requests send `MPACmdlet: true` and command
metadata, with no modern ConfigAPI discovery. The module has no ConfigAPI proxy
entry for this type. Scoped identities split at the first slash. Empty or
invalid identities, empty or malformed filters, and canceled contexts fail
before credentials are acquired. Filter whitespace remains literal.

`Configuration` has all 21 getters as nullable values: `LogoURL`, `LegalURL`,
`HelpURL`, `CustomFooterText`, `DisableAnonymousJoin`,
`DisableAppInteractionForAnonymousUsers`, `EnableQoS`,
`EnableAttributedTranscripts`, `EnableGraphTranscriptAccess`,
`EnableWorkIQTranscriptAccess`, the six `uint32` client port and port-range
settings, `ClientMediaPortRangeEnabled`, `LimitPresenterRolePermissions`,
`FeedbackSurveyForAnonymousUsers`, `ReportMeeting` and
`PublishedEntraAuthenticationContexts`. The context list is
constructor-initialized in the module, so it is never nil after decoding. Each
element keeps its received JSON for inspection. A dedicated typed writer sends
all seven known fields and drops unknown fields; it does not resend raw JSON. `Configuration` also keeps unknown `RawFields` and an owned `RawJSON`
snapshot.

`ScalarSettings` uses `policy.Field[T]` for the 20 scalar Set parameters, so
omission, explicit null and false, zero or empty values stay distinct. The
six port/range DTO setters accept null or 1 through UInt32 max and reject zero;
there is no invented 65535 ceiling. Other setters impose no URL, enum or length
rule; strings such as `Enabled`/`Disabled` are sent verbatim.

`UpdateRequest.Settings.PublishedEntraAuthenticationContexts` is the caller's
complete replacement list. Omission leaves it unchanged; bound null or a nil
replacement normalizes to `[]`. The SDK does not read or merge the current list.
Call `GetById` separately when the application needs to construct a replacement
from current values. The write model emits the seven known context properties
and does not resend unknown read fields.

An assigned element `Id` must match the retained setter pattern
`^c([1-9]|[1-9][0-9])$` (`c1` to `c99`, including the optional final LF).
Validation preserves the supplied Id exactly; CRLF and repeated final LF fail.
Null list members are allowed; an unassigned Id retains its constructor default.

`UpdateById` requires an explicit identity and sends it directly in the route
and body. Bound Force keeps the compiled string form. The method returns the
server configuration, or nil for an empty response, and retains the HTTP response
on decoding or remote errors. Reads and verification are separate caller operations. A 204 receipt does not show that a
setting persisted or took effect. Mutations never replay automatically. The
assigned baseline has no public create or delete command for this singleton.

The SDK lab identity has Teams Administrator. Certificate and client-secret
acceptance tests read and list Global and compare all 21 getters with pinned
PowerShell. They set `CustomFooterText` and `HelpURL`, verify that the other 19
getters are preserved, and restore the originals (an empty footer and an
explicit-null help link) with an independent read. Recovery journals the
originals before the mutation. CI serializes these Global reads and writes.
Permanent sanitized acceptance `testdata` supplies the unit response fixtures.

These tests do not qualify live writes of the other settings, authentication
context list edits (the lab list is empty), non-Global identities, effective
meeting behavior, delegated authentication or other clouds.

See [qualification](../../../docs/acceptance/meeting-configuration-lab-acceptance.md).

Zero port/range values fail validation before HTTP. Explicit null remains
distinct from omission.

The direct-update refactor was verified offline. Historical tenant results above
predate this change; no live acceptance run was performed for the refactor.
