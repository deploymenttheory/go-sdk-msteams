# tenant_identity

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed request values directly in each `main.go`.
See the [service API documentation](../../../msteams/teams_admin_api/tenant_identity/api_docs.md)
for permissions, support-only restrictions and exact response semantics.

| Call | SDK method | Effect |
| --- | --- | --- |
| [SearchGroups](SearchGroups/main.go) | `SearchGroups` | Reads group matches |
| [GetTenant](GetTenant/main.go) | `GetTenant` | Reads the extended tenant record |
| [GetOnlineDirectoryTenant](GetOnlineDirectoryTenant/main.go) | `GetOnlineDirectoryTenant` | Returns a local deprecation error; no service call |
| [GetAadTenant](GetAadTenant/main.go) | `GetAadTenant` | Support-only tenant read |
| [GetAadUser](GetAadUser/main.go) | `GetAadUser` | Support-only user read |
| [GetCloudTenant](GetCloudTenant/main.go) | `GetCloudTenant` | Support-only tenant read |
| [GetCloudUser](GetCloudUser/main.go) | `GetCloudUser` | Support-only user read |
| [ListHostingProviders](ListHostingProviders/main.go) | `ListHostingProviders` | Reads hosting-provider configurations |
| [ListHostingProvidersFiltered](ListHostingProvidersFiltered/main.go) | `ListHostingProvidersFiltered` | Reads and locally filters hosting providers |
| [GetHostingProviderByIdentity](GetHostingProviderByIdentity/main.go) | `GetHostingProviderByIdentity` | Reads a hosting provider |
| [ListTenantLicensingConfigurations](ListTenantLicensingConfigurations/main.go) | `ListTenantLicensingConfigurations` | Reads licensing configurations |
| [ListTenantLicensingConfigurationsFiltered](ListTenantLicensingConfigurationsFiltered/main.go) | `ListTenantLicensingConfigurationsFiltered` | Reads and locally filters licensing configurations |
| [GetTenantLicensingConfigurationByIdentity](GetTenantLicensingConfigurationByIdentity/main.go) | `GetTenantLicensingConfigurationByIdentity` | Reads a licensing configuration |
| [RemoveUserLicenseGracePeriod](RemoveUserLicenseGracePeriod/main.go) | `RemoveUserLicenseGracePeriod` | Immediately ends a user's license grace period |

Example: `go run ./examples/teams_admin_api/tenant_identity/GetTenant`

SearchGroups requires a search query; the service requires at least three
characters. The example caps results at 20. Configuration filters are local
wildcard matches over the full returned list, not server-side filtering.
Configuration examples print RawFields so the settings remain visible without
serializing HTTP requests or responses. Copy actual configuration identities
from the corresponding List call before running identity reads.

GetOnlineDirectoryTenant is deprecated and always returns
ErrOnlineDirectoryTenantDeprecated locally after configuration/client setup.
Its nonzero exit is the documented result, not a failed remote tenant read.
Use GetTenant for the supported extended tenant record.

GetAadTenant, GetAadUser, GetCloudTenant and GetCloudUser are support-only routes.
The documented app-only Teams Administrator identity receives HTTP 403; loading
client-secret credentials does not grant access. These examples preserve that
error rather than substitute another operation or claim a successful read.

RemoveUserLicenseGracePeriod immediately ends the selected user's grace period
and cannot be undone. Choose the user and capabilities explicitly; this is not
routine fixture cleanup. Review licensing state before running it and verify
the intended effect independently in tenant licensing administration. There is
no automatic restoration or compensating call in this service. Other examples
are reads and require no cleanup. Keep returned tenant/user data private.

