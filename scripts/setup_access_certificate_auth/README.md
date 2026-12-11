# Set up certificate-based Teams test access

Run from the repository root against a dedicated single-tenant lab app. The command uses a certificate to acquire separate Microsoft Graph and Teams Admin access tokens, then verifies a Graph organization read and a Teams Admin Global messaging policy read.

```powershell
go run ./scripts/setup_access_certificate_auth -tenant $tenantId -app-id $applicationId -grant
```

Use `-create 'Teams SDK certificate validation' -grant` to create a new registration. Both commands use the same [management identity and grants](../setup_access_token_auth/README.md#set-up-a-lab-app), including the optional `-azure-cli-rbac` flag. App registration and grants persist.

With `-grant` and no `-pem`, the command registers a one-hour certificate on an app with an empty certificate list. The private key stays in memory. The command removes the temporary certificate after the checks and any child process exit. Use a dedicated app without concurrent certificate updates because Graph replaces the entire certificate list when bootstrapping a certificate. If the command is forcibly stopped, the credential expires automatically. [Add a certificate using Microsoft Graph](https://learn.microsoft.com/en-us/graph/applications-how-to-add-certificate).

For an app with an existing registered certificate, pass a PEM file containing the certificate and its unencrypted private key. Omit `-grant` to leave the app registration and grants untouched.

```powershell
go run ./scripts/setup_access_certificate_auth -tenant $tenantId -app-id $applicationId -pem $certificatePath
```

To run an independent read check, put the child command after `--`. The child receives `MSTEAMS_GRAPH_ACCESS_TOKEN`, `MSTEAMS_ADMIN_ACCESS_TOKEN`, `MSTEAMS_TENANT_ID`, and `MSTEAMS_CLIENT_ID`. Use a child process you trust with the bearer tokens.

```powershell
go run ./scripts/setup_access_certificate_auth -tenant $tenantId -app-id $applicationId -grant -- pwsh -NoProfile -Command '$null = Connect-MicrosoftTeams -AccessTokens @($env:MSTEAMS_GRAPH_ACCESS_TOKEN, $env:MSTEAMS_ADMIN_ACCESS_TOKEN); Get-CsTeamsMessagingPolicy -Identity Global'
```
