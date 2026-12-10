# PowerShell module API comparison

Run from the repository root:

```sh
python scripts/powershell_module_comparison
```

Requires Python 3.10+, PowerShell 7.4+, the Go toolchain pinned by this repo,
Git, and an authenticated GitHub CLI with repository write/PR permissions.

The default run discovers the latest **stable** MicrosoftTeams release on
PowerShell Gallery, downloads its nupkg, and audits the fresh `origin/main` SDK
source in a temporary worktree. It commits only `reports/latest.json` and
`reports/latest.md`, then creates a draft PR. If any comparison PR targeting the
configured base is already open (including a draft or an older module version),
the run skips before downloading or auditing. It does not update that PR.
Repeated identical comparisons already recorded on the base do nothing. Unrelated checkout/index edits
are preserved, and branches containing non-report changes are refused.

The [weekly workflow](../../.github/workflows/powershell-module-comparison.yml)
runs every Monday at **06:17 UTC** and can also be dispatched manually. Its
preflight skips dependency setup and comparison when a PR is open; concurrency
serializes scheduled and manual runs. The script checks again before publishing.

The workflow uses `GITHUB_TOKEN` with contents and pull-request write permissions.
The repository must [allow Actions to create pull requests](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository).
Set the repository Actions secrets `GIT_USER_NAME` and `GIT_USER_EMAIL` for report
commits. Missing values stop the run before publishing. Use an automation name
and public/noreply email: secrets keep values out of the workflow source, but
Git author metadata remains visible in public commits.

```sh
# Download latest and generate a local report, without a branch or PR.
python scripts/powershell_module_comparison --report-only --output tmp/module-comparison

# Offline/reproducible audit of a previously downloaded package.
python scripts/powershell_module_comparison --report-only --package path/to/MicrosoftTeams.nupkg --output tmp/module-comparison

# Publish against another remote/base branch.
python scripts/powershell_module_comparison --remote origin --base main
```

The module is inspected through PE/IL metadata; it is never installed, imported
or executed. Go AST analysis follows package-local request builders. Comparison
is by service, HTTP method and route template, with query evidence and SDK
payload expressions retained. Alternate identity bindings are deduplicated.
Voice administration (#19) and connection telemetry are explicit exclusions.

Findings are **static review candidates**. Unmapped module operations, dynamic
routes, cross-package SDK helpers and assemblies without literal routes remain
explicitly unresolved. The tool does not claim exhaustive Graph/PolicyRP
coverage, full query/payload equivalence, or successful tenant behavior. Never
interpret a zero candidate count as proof of API parity.

```sh
python -m unittest discover -s scripts/powershell_module_comparison -p 'test_*.py'
go test ./scripts/powershell_module_comparison
```
