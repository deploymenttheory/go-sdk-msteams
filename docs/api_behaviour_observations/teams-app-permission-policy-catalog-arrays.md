# Teams app permission policy catalog arrays

Live observation from December 14, 2026 in one Microsoft Teams lab tenant. The tests used the Go SDK’s Teams Admin API client with an application token issued by Microsoft Entra. The initial List returned one policy, `Global`. All three catalog arrays were empty in both Get and List.

## Write and read-back results

`A` and `B` are two distinct app IDs within the catalog under test. The Default catalog used the OneNote and Microsoft Lists IDs. The Global catalog used the TaskList and OnePlan IDs. The Private catalog used the custom app IDs in Microsoft’s examples. [Microsoft Teams PowerShell examples](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/set-csteamsapppermissionpolicy?view=teams-ps)

| Catalog | Write | Submitted IDs | HTTP | Raw Get and List arrays |
| --- | --- | --- | --- | --- |
| `DefaultCatalogApps` | Create with `BlockedAppList` | `[A, B, A]` | 201 | `[A, B, A]` |
| `DefaultCatalogApps` | Update with `AllowedAppList` | `[A, B]`, `[B, A]`, `[A, B, A]` | 204 each | Each array matched its submitted sequence |
| `GlobalCatalogApps` | Update with `AllowedAppList` | `[A, B]`, `[B, A]`, `[A, B, A]` | 204 each | Each array matched its submitted sequence |
| `PrivateCatalogApps` | Update with `AllowedAppList` | `[A, B]`, `[B, A]`, `[A, B, A]` | 400 each | The distinct-ID control also failed. Duplicate handling remains unverified. |

Teams persisted the exact duplicate within a single array and preserved the submitted order for the two catalogs with successful controls. The uppercase variant of `A` in `[A, B, uppercase(A)]` received HTTP 400 with service code `40013` in both catalogs. The exact duplicate had already succeeded, so the case-variant result leaves case handling unresolved.

Both identities used in the investigation received HTTP 403 on the Microsoft Graph organization app catalog read. This prevented verification of tenant-specific app IDs for the Private catalog. The two test policies were unassigned and deleted. Get returned 404 for each after deletion, and List confirmed their absence.

## Terraform schema implications

In the version reviewed, PR #5120 defines each catalog as `set(string)`, deduplicates exact IDs when reading state, and sorts IDs before writing. A policy read from Teams with `[A, B, A]` therefore appears in Terraform state with two members. Use `list(string)` when import and refresh must retain the stored order and duplicate entries. Use `set(string)` when the resource deliberately represents membership and documents that it collapses duplicates and ignores order. [Provider PR #5120](https://github.com/deploymenttheory/terraform-provider-microsoft365/pull/5120) · [Terraform collection types](https://developer.hashicorp.com/terraform/plugin/framework/handling-data/attributes)

The tests measured storage and read-back. Whether order or repeated entries affect actual allow/block enforcement remains unverified. If enforcement depends only on membership, rejecting duplicates or returning a deduplicated array would give clients a clearer contract.
