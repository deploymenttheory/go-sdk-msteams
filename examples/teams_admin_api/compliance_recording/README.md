# Compliance Recording examples

Run these programs from the repository root after configuring the ignored `examples/config.local.json` auth file. Replace the placeholders in the selected program before running it. Each program makes one explicit service call and prints JSON.

Applications use the complete `Tag:<policy>/<resource-account-id>` identifier.

| Method | Run |
| --- | --- |
| `GetPolicyById` | `go run ./examples/teams_admin_api/compliance_recording/GetPolicyById` |
| `ListPolicies` | `go run ./examples/teams_admin_api/compliance_recording/ListPolicies` |
| `ListPoliciesFiltered` | `go run ./examples/teams_admin_api/compliance_recording/ListPoliciesFiltered` |
| `CreatePolicy` | `go run ./examples/teams_admin_api/compliance_recording/CreatePolicy` |
| `UpdatePolicyById` | `go run ./examples/teams_admin_api/compliance_recording/UpdatePolicyById` |
| `DeletePolicyById` | `go run ./examples/teams_admin_api/compliance_recording/DeletePolicyById` |
| `GetApplicationById` | `go run ./examples/teams_admin_api/compliance_recording/GetApplicationById` |
| `ListApplications` | `go run ./examples/teams_admin_api/compliance_recording/ListApplications` |
| `ListApplicationsFiltered` | `go run ./examples/teams_admin_api/compliance_recording/ListApplicationsFiltered` |
| `CreateApplication` | `go run ./examples/teams_admin_api/compliance_recording/CreateApplication` |
| `UpdateApplicationById` | `go run ./examples/teams_admin_api/compliance_recording/UpdateApplicationById` |
| `DeleteApplicationById` | `go run ./examples/teams_admin_api/compliance_recording/DeleteApplicationById` |
| `Assign` | `go run ./examples/teams_admin_api/compliance_recording/Assign` |
| `AssignToUser` | `go run ./examples/teams_admin_api/compliance_recording/AssignToUser` |
| `AssignTenantDefault` | `go run ./examples/teams_admin_api/compliance_recording/AssignTenantDefault` |
| `AssignToGroup` | `go run ./examples/teams_admin_api/compliance_recording/AssignToGroup` |

Create and update return only the resource supplied by the server; an empty successful response prints `null`. Call a read example explicitly to inspect persisted state.
