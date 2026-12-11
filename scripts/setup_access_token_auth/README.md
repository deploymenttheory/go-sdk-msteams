# Set up app-only Teams test access

Run this Go command from the repository root. It configures a single-tenant lab app, verifies one Microsoft Graph read and one Teams Admin policy read, and can pass the two access tokens to a child process.

## Set up a lab app

```powershell
go run ./scripts/setup_access_token_auth -tenant $tenantId -create 'Teams SDK lab validation' -grant
```

Use `-app-id $applicationId -grant` to finish or repeat setup for a specific existing app. The command prints the client ID when it creates the registration, then ensures the service principal, **Teams Reader** directory role, and the Microsoft Graph application permissions `Team.ReadBasic.All` and `Organization.Read.All`. Repeated runs skip existing assignments. The registration and grants persist in the tenant.

By default, the command uses the Azure CLI session for management. Sign in to the lab tenant with an identity authorized to create apps, consent to Microsoft Graph application permissions, and assign directory roles. To use a separate management app, inject `MSTEAMS_SETUP_ADMIN_CLIENT_ID` and `MSTEAMS_SETUP_ADMIN_CLIENT_SECRET` through your secret store. Its Graph token needs app management and app role assignment rights. Assigning Teams Reader also requires role management rights. Use `-azure-cli-rbac` to perform only the Teams Reader assignment with the signed-in Azure CLI identity when the management app lacks that authorization. [Create an application](https://learn.microsoft.com/en-us/graph/api/application-post-applications?view=graph-rest-1.0), [grant a Graph app role](https://learn.microsoft.com/en-us/graph/api/serviceprincipal-post-approleassignedto?view=graph-rest-1.0), [assign a directory role](https://learn.microsoft.com/en-us/graph/api/rbacapplication-post-roleassignments?view=graph-rest-1.0).

The command creates a one-hour app password in memory when provisioning without an existing `MSTEAMS_TEST_CLIENT_SECRET`. It removes that specific password when the command and any child process exit normally. An interrupted process can leave the password in the registration until it expires. For an existing app with a managed secret, inject `MSTEAMS_TEST_CLIENT_SECRET` and omit `-grant` to run the read checks without changing the registration.

## Connect with Teams PowerShell

The child process receives `MSTEAMS_GRAPH_ACCESS_TOKEN`, `MSTEAMS_ADMIN_ACCESS_TOKEN`, `MSTEAMS_TENANT_ID`, and `MSTEAMS_CLIENT_ID`. Use a child you trust with those bearer tokens. The command acquires the two tokens for the audiences expected by `Connect-MicrosoftTeams`. [Microsoft Teams application authentication](https://learn.microsoft.com/en-us/microsoftteams/teams-powershell-application-authentication).

```powershell
go run ./scripts/setup_access_token_auth -tenant $tenantId -app-id $applicationId -grant -- pwsh -NoProfile -Command '$null = Connect-MicrosoftTeams -AccessTokens @($env:MSTEAMS_GRAPH_ACCESS_TOKEN, $env:MSTEAMS_ADMIN_ACCESS_TOKEN); Get-CsTeamsMessagingPolicy -Identity Global'
```

The Entra operations use Microsoft Graph v1.0 endpoints and the repository's Azure Identity dependency. App registration, app role grants, and directory role assignments are all available in v1.0.
