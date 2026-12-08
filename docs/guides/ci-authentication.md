# Authentication in Linux CI

Use explicit application authentication for unattended runs. SDK consumers need
Go and their own approved tenant identity; they do not need Windows, a broker,
an OS certificate store or PowerShell. The credential-free build and unit jobs
should run without tenant secrets.

## Certificate credentials

Provision an application's public certificate and permissions outside the SDK.
Store its private key in the CI secret manager. The SDK supports supplied PEM
certificate/private-key bytes or the documented PFX subset; it does not search
the host certificate store. See [certificate formats and validation](client-configuration.md#application-authentication).

Applications using `NewClientFromEnv` select `MSTEAMS_AUTH_METHOD=certificate`
and supply `MSTEAMS_TENANT_ID`, `MSTEAMS_CLIENT_ID`, `MSTEAMS_CERTIFICATE_PEM`
and `MSTEAMS_PRIVATE_KEY_PEM` through the runner's secret environment. Set the
cloud explicitly when using a non-default profile. Keep shell tracing disabled
and do not print the environment or private key. Use an isolated runner and
clean any caller-created key files after the job.

For this repository, the [tenant acceptance workflow](../../.github/workflows/tenant-acceptance.yml)
already runs on Linux and loads the certificate/key only into its authentication
partition. It proves certificate and client-secret acquisition independently;
service partitions receive the client secret only. The
[acceptance setup](../../tools/acceptance/README.md) documents the exact private
lab inputs and explicit service selectors. Reuse those boundaries instead of
copying secrets into every test job.

## Workload federation

Where an approved Entra federated identity credential already exists, use
`auth.WorkloadIdentity` with exactly one assertion source: `AssertionFile` or an
`Assertion(context.Context)` callback. Each fresh token exchange reloads its
source. A valid cached access token retains its lifetime independently of source
rotation. The [compiled examples](../../msteams/auth/workload_example_test.go)
and [provider configuration](client-configuration.md#managed-identity-and-workload-federation)
show the supported inputs.

For GitHub Actions, grant `id-token: write` only to the job that needs the
assertion. Its repository/ref/environment, issuer, subject and audience must
match the existing Entra trust. Obtaining an OIDC assertion does not grant Graph
or Teams operation permissions. Do not fall back to a client secret or delegated
identity after a rejected federation exchange.

This repository's manual [workload authentication workflow](../../.github/workflows/auth-lab.yml)
runs only on `main`. It requests ephemeral assertions with
[the existing helper](../../tools/lab/github_oidc.py), tests both assertion
sources and resource audiences, and removes the assertion in an always-run
cleanup step. The same workflow includes Linux, macOS and Windows jobs. Run it
only after the documented federation prerequisites are configured; an unexecuted
or failed run is not live qualification. No new trust, role or consent is created
by the SDK or by ordinary quality CI.
