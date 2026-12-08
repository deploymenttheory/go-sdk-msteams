# Conditional Teams app policy configuration

Use `sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations`. These Get/Set commands appear
in the pinned OCE manifest; a default-session root import does not export them.
Routing does not establish tenant availability or entitlement.

| Method | Request |
| --- | --- |
| `GetById` | GET one explicit configuration identity |
| `List` | GET the bare collection, ordering Global first |
| `ListFiltered` | GET and apply local Identity/Tag wildcard filtering |
| `UpdateById` | One sparse PATCH using the caller's identity and settings |

`UpdateRequest` contains `Settings` and `policy.Controls`. Update returns the API's
`*Configuration`, `*resty.Response` and error. There is no preparation GET, read-back,
polling or mutation replay. Empty responses return nil configuration. HTTP and decoding
errors retain the received response. Use a separate `GetById` to verify server state.

`AppCatalogURI` and `ResourceURI` use the wire keys `AppCatalogUri` and `ResourceUri`.
`policy.Field` distinguishes omission, selected values and explicit null. Empty and
non-HTTPS-prefix values fail before credentials. Validation follows the pinned
case-insensitive HTTPS-prefix expression, including its acceptance of one terminal LF;
these values are scalar data, never HTTP destinations. Force preserves an explicitly
bound false value; Force alone is not a setting.

Requests use the compiled PolicyRP protocol with `MPACmdlet` and `X-MS-CmdletName`.
The resource path is `/Skype.Policy/configurations/TeamsAppPolicyConfiguration`.
The service has no create, delete or grant API. ListFiltered rejects an empty pattern;
whitespace is matched literally.

`Configuration` preserves nullable typed properties and complete `RawFields`/`RawJSON`
responses. Known invalid values reject decoding; unknown properties and their null or
empty values remain available.

See [manual examples](../../../examples/teams_admin_api/teams_app_policy_configuration/README.md)
and [unit tests](service_test.go). No live mutation has been qualified for this resource.
