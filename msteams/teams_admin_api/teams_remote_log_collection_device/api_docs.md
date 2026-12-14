# teams remote log collection device

Use `sdk.TeamsAdminAPI.TeamsRemoteLogCollectionDevices`.

| Method | Result |
| --- | --- |
| `GetById` | `*Device, *resty.Response, error` |
| `List` | `[]*Device, *resty.Response, error` |
| `ListFiltered` | `[]*Device, *resty.Response, error` |
| `UpdateById` | `*Device, *resty.Response, error` |
| `Create` | `*Device, *resty.Response, error` |
| `DeleteById` | `*Device, *resty.Response, error` |

CRUD methods take the full backend identity, such as Global/{id}. CreateRequest.Settings requires DeviceID, UserID and ExpireAfter. The caller chooses the identity. The server validates DeviceId/UserId GUID formats and expiry values. After an empty create response, the SDK matches that identity and returns the saved device with the original POST response. An empty UpdateById response returns a nil device.

Updates send the caller-selected request directly. Resource methods do not fetch current settings, apply local list changes, perform read-back or poll for completion. Perform any read/verify/restore sequence explicitly in the calling application.

Omitted settings are preserved by the sparse request. Selected false, zero, empty and null values follow the request field type and its validation. Selected lists replace their full contents; omit a list to leave it unchanged.

Methods retain the HTTP response when the server rejects a request or its body cannot be decoded. Resource-returning mutations expose the actual server body, with nil for an empty acknowledgement. A successful HTTP response does not establish downstream propagation.

List reads one native response. Where supported, ListFiltered filters the received collection locally, preserves literal whitespace and rejects an explicitly empty pattern. There is no implicit pagination loop.

Requests use the compiled PolicyRP transport and selected Teams audience; there is no forest-discovery read for these endpoints.

See [manual examples](../../../examples/teams_admin_api/teams_remote_log_collection_device/README.md) and the package tests. Examples load the existing ignored `examples/config.local.json` through `msteams.LoadAuthConfigFromFile`.

The refactored sequence is verified offline. Historical response fixtures remain evidence of their recorded tenant runs; this refactor does not claim a new live qualification.
