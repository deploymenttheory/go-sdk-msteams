# Teams compliance recording

`sdk.TeamsAdminAPI.ComplianceRecording` manages recording policies, their applications and explicit policy grants.

| Methods | Native operation |
| --- | --- |
| `GetPolicyById`, `ListPolicies`, `ListPoliciesFiltered` | GET `TeamsComplianceRecordingPolicy` |
| `CreatePolicy`, `UpdatePolicyById`, `DeletePolicyById` | Native policy POST, sparse PATCH and DELETE |
| `GetApplicationById`, `ListApplications`, `ListApplicationsFiltered` | GET `TeamsComplianceRecordingApplication` |
| `CreateApplication`, `UpdateApplicationById`, `DeleteApplicationById` | Native application POST, sparse PATCH and DELETE |
| `Assign`, `AssignToUser`, `AssignTenantDefault`, `AssignToGroup` | Explicit modern ConfigAPI grant |

Policies use `Global` or `Tag:<name>`; policy Create accepts a bare name. Applications use the complete `<policy>/<resource-account-id>` identifier. Application Create validates the parent and GUID and sends Identity plus extracted Id. `NewPairedApplication` is a local builder that validates its GUID without any request.

Create and Update take `PolicySettings` or `ApplicationSettings`, plus `policy.Controls`. They return the actual typed resource, HTTP response and error. An empty policy create response with HTTP 201 triggers ListPolicies and GetPolicyById. The SDK returns the fetched policy and preserves the original POST response. An empty update returns a nil resource. Update sends one PATCH with only the supplied fields. Delete sends Identity and optional Force directly.

Fields use `policy.Set`/`policy.Null` to distinguish omission, value and null. `ComplianceRecordingApplications` and `ComplianceRecordingPairedApplications` are complete replacement arrays; a set nil list sends `[]`. Nested Id validation, false values, explicit nulls and uint32 invitation counts are preserved. The module's unused Priority parameter has no SDK field.

List methods consume the native array, with Global first and no invented continuation. Filtered methods apply Identity/Tag wildcards locally. Models preserve `RawFields`/`RawJSON`; ordinary formatting is redacted. HTTP responses remain available on decoding and server errors. Mutation retries and resource polling are not implicit.

Grant uses modern ConfigAPI discovery: user/tenant PATCH and group POST. Empty policy names clear a user or group grant. `Assign` omits a zero group rank like the module. Group responses expose their native operation receipt without waiting.

Earlier live captures show service rejection of non-resource-account application IDs, missing-resource 404 responses, and policy CRUD with application credentials. Those are pre-refactor protocol evidence, not a new acceptance run. See [unit tests](service_test.go) and [manual examples](../../../examples/teams_admin_api/compliance_recording).
