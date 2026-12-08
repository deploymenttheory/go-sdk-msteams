# Teams custom banner text

`sdk.TeamsAdminAPI.TeamsCustomBannerTexts` manages the compiled `CustomBannerText` resource using full identifiers such as `Global/<uuid>`.

| Method | Native operation |
| --- | --- |
| `GetById`, `List` | `Get-CsTeamsCustomBannerText` GET |
| `ListFiltered` | GET then local Identity/Tag wildcard filtering |
| `Create` | `New-CsTeamsCustomBannerText`, one collection POST |
| `UpdateById` | `Set-CsTeamsCustomBannerText`, one sparse PATCH |
| `DeleteById` | `Remove-CsTeamsCustomBannerText`, one DELETE |

The caller supplies the complete identifier to Create, GetById, UpdateById and DeleteById. Create takes `CreateRequest{Text, Description, Controls}` and sends Identity plus its extracted Id metadata. Update takes `UpdateRequest{Settings, Controls}` and sends Identity plus only supplied settings. Delete sends Identity. Each returns the actual `*Banner`, HTTP response and error; empty successful bodies return nil.

Create requires nonempty Text. Update permits empty Text but rejects explicit null Text. Description uses `policy.Set`/`policy.Null` for omission, empty and null. Update requires a setting; Force alone is insufficient. Bound Force uses native True/False strings.

Models retain nullable/omitted properties, original JSON and unknown fields. Invalid non-null Id values and explicit null Text fail decoding. Writes contain known request fields only. The source's unused text/description length constants are not enforced.

List consumes one native bare array with exact Global first. ListFiltered performs local Identity/Tag wildcard matching; whitespace remains literal. Route selectors preserve first-slash scope/name escaping. Resource reads and verification are explicit; mutations perform no hidden GET, automatic retries, waits or recovery. Accepted malformed responses retain HTTP metadata and return `ErrDecode`.

Calls use the selected Teams origin/audience and compiled headers with fresh correlations. See [manual examples](../../../examples/teams_admin_api/teams_custom_banner_text), [unit tests](service_test.go) and the [historical lab record](../../../docs/acceptance/banner-text-lab-acceptance.md). Earlier captured live results do not establish current effective client display.
