# Teams client configuration lab acceptance

The 2026-12-08 refactor uses `GetById`, `Create`, `UpdateById` and `DeleteById`
where supported. Updates now issue one sparse PATCH; original reads and
verification belong to the caller. The historical tenant evidence below predates
this change. The refactor was checked offline and has not been rerun live.

On 2026-11-21, TestAccClientConfigurationReadOnly attempted a compiled
TeamsClientConfiguration Global read with the dedicated SPN in client-secret and
certificate modes. Both actual resource reads returned HTTP 403. No response
payload, tenant/client identifier or credential was retained in this repository.
Filter/list and the optional pinned comparison were not reached. No configuration,
client setting, role, consent or privilege changed.

Automatic approval review previously rejected the tenant-wide Teams Administrator
grant; explicit approval remains pending. No workaround or privilege change was
applied. This is unavailable evidence, not a successful read/update validation.

The read-only harness gates credentials, bounds execution and optional oracle
output, binds the oracle to the canonical tenant, requires all 17 typed settings,
and rejects missing/wrong/ambiguous Global and trailing output. Canonical
comparison follows typed getter values for case variants and later duplicates.
The optional oracle verifies module/Core/provider hashes, performs one Global
read and disposes the certificate and session. It performs no tenant updates.

Remaining qualification includes authorized reads/list/filter and pinned source
comparison; non-default update/read-back and restoration; null/empty and Force
semantics; server/cloud/flight availability and effective email, external file
providers, guest, resource account, people-search and unified-domain behavior.
No create/delete/grant operation is evidenced. Current delivery is tracked by
[#185](https://github.com/deploymenttheory/go-sdk-msteams/issues/185).

`TestAccClientConfigurationUpdateRestore` is registered for the exact manual
configuration selector. It requires readable Global with `AllowOrganizationTab`
true, journals only that Boolean, temporarily disables it by sparse PATCH and
independently verifies restoration. The other sixteen known settings must remain
unchanged; ContentPin and unrelated values never enter writes or journals.
Original/changed/restored getters require pinned comparison. Null/unsupported
originals and denied operations fail rather than becoming successful skips.
Routine CI does not plan this consequential update; no live success is claimed
before its revision-bound report passes. See the
[manual selector and recovery requirements](../../tools/acceptance/README.md).
