#!/usr/bin/env python3
"""Compare Gallery management API evidence with Go source; publish a report PR."""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET
import zipfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPORTS = ("scripts/powershell_module_comparison/reports/latest.json",
           "scripts/powershell_module_comparison/reports/latest.md")
GALLERY = "https://www.powershellgallery.com/api/v2/"
BRANCH_PREFIX = "automation/powershell-api-comparison-"
VERBS = {"Get": "GET", "Post": "POST", "Put": "PUT", "Patch": "PATCH", "Delete": "DELETE"}
NS = {"a": "http://www.w3.org/2005/Atom", "m": "http://schemas.microsoft.com/ado/2007/08/dataservices/metadata",
      "d": "http://schemas.microsoft.com/ado/2007/08/dataservices"}
# These are explicit scope decisions, not silently discarded extraction failures.
VOICE = re.compile(r"Telephone|PhoneNumber|PhoneAssignment|SipDomain|VoiceNormalization|TenantDialPlan|"
                   r"EffectiveTenantDialPlan|OnlineVoiceUser|Odc|Pstn|Emergency|TenantNetwork|"
                   r"Survivab|UserRouting|CallingSettings|CallingLine|SharedLine|OnlineUser|"
                   r"Users(?:SearchUsers|GetUser|SetUser)|TenantsGetUserAssignmentIn|TenantsGetLocationUsers", re.I)
FAMILIES = (
    (r"Teams.*Shifts", "shifts_connections"), (r"Configuration", "configuration_diagnostics"),
    (r"TenantsGetTenant|AadTenant|AadUser|CloudTenant|CloudUser|GroupsFind", "tenant_identity"),
    (r"MainlineAttendant", "mainline_attendants"), (r"AutoAttendant", "auto_attendants"),
    (r"CallQueue", "call_queues"), (r"CloudCallData", "cloud_call_data"),
    (r"AiAgent|AIAgent", "ai_agents"), (r"OnlineApplicationInstance|ApplicationInstance", "resource_accounts"),
    (r"AudioFile", "audio_prompts"), (r"Schedule|TimeRange|DateTimeRange|Holiday", "schedules"),
    (r"AutoRecording|ComplianceRecordingForCallQueue|SharedCallHistory|SharedVoicemail|TagsTemplate", "call_templates"),
    (r"Group.*PolicyAssignment|User.*PolicyAssignment|BatchPolicy|TenantGrantPolicy|UserGrantPolicy", "policy_assignments"),
    (r"PolicyPackage|CustomPackage|VerticalPackaging", "policy_packages"),
    (r"Sdg|SdgBulk|SdgDevice", "sip_devices_gateway"),
    (r"MeetingMigration|TenantCrossRegion|AvsTenant|TenantServiceInstance", "migration"),
    (r"CacheClear|SchemaDefault|Validations", "configuration_diagnostics"),
    (r"CustomApp|SettingsCustomApp", "custom_app_settings"),
)
ROUTE_FAMILIES = (
    (r"/Teams\.InternalSupport/CacheClear", "configuration_diagnostics"),
    (r"/Teams\.MiddletierService/tenantWideAppsSettingsGlobal", "custom_app_settings"),
    (r"/Teams\.User/RehomeUser/", "provisioning_diagnostics"),
    (r"/Teams\.HostedMigrationService/|/Teams\.Cpc/bvdDiagnosticData|/Teams\.UserSettings/", "provisioning_diagnostics"),
    (r"/Teams\.Tenant/(CustomHandler|GetMAS|GetSchema|MsodsSync|SetBackfill)", "provisioning_diagnostics"),
    (r"/Teams\.InternalSupport/(ProvisioningOperations|SetBackfill)", "provisioning_diagnostics"),
    (r"/Teams\.(Mms|AVS)/|/Teams\.Tenant/(CrossRegionMoveTask|TenantMigrationDetail)", "migration"),
    (r"/Teams\.Templates/", "team_template"), (r"/Teams\.FLWOrchestrator/", "batch_deployment"),
    (r"/Teams\.MediaStorage/", "audio_prompts"), (r"/Teams\.SipDevicesGatewayManagement/", "sip_devices_gateway"),
    (r"/Teams\.VerticalPackaging/", "policy_packages"),
    (r"/Teams\.VoiceApps/(auto-recording|compliance-recording|shared-call-history|shared-voicemail|ivr-tags)", "call_templates"),
    (r"/Teams\.VoiceApps/mainline-attendant", "mainline_attendants"),
    (r"/Teams\.VoiceApps/auto-attendants|/Teams\.VoiceApps/(supported-languages|supported-timezones|information)", "auto_attendants"),
    (r"/Teams\.VoiceApps/callqueues", "call_queues"),
    (r"/Teams\.PlatformService/.*/ApplicationInstances|/Teams\.VoiceApps/applicationinstance", "resource_accounts"),
    (r"/Teams\.PlatformService/AiAgents|/Teams\.VoiceApps/aiagents", "ai_agents"),
    (r"/Teams\.VoiceApps/schedules", "schedules"),
    (r"/Skype\.Policy/(groupPolicyAssignments|assignments/operations|users|tenants/policies)", "policy_assignments"),
    (r"/Teams\.Tenant/(AadTenant|tenants)|/Teams\.User/AadUser|/Teams\.InternalSupport/GetAAD|/Teams\.VoiceApps/groups", "tenant_identity"),
    (r"/Teams\.User/users/.*/AssignedPlans", "tenant_identity"),
)


def run(args, *, cwd=None):
    result = subprocess.run([str(a) for a in args], cwd=cwd, text=True, encoding="utf-8",
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False)
    if result.returncode:
        raise RuntimeError(f"Command failed ({result.returncode}): {args[0]}\n{result.stderr.strip()}")
    return result.stdout.strip()


def download(url, destination=None):
    request = urllib.request.Request(url, headers={"User-Agent": "go-sdk-msteams-api-comparison/1"})
    with urllib.request.urlopen(request, timeout=90) as response:
        if destination is None:
            return response.read(16 * 1024 * 1024)
        with Path(destination).open("wb") as target:
            total = 0
            while chunk := response.read(1024 * 1024):
                total += len(chunk)
                if total > 512 * 1024 * 1024:
                    raise ValueError("Gallery package exceeds 512 MiB")
                target.write(chunk)


def stable_versions(feed):
    root = ET.fromstring(feed)
    versions = []
    for entry in root.findall("a:entry", NS):
        properties = entry.find("m:properties", NS)
        if properties is None:
            properties = entry.find("a:content/m:properties", NS)
        if properties is None:
            continue
        name = properties.findtext("d:Id", default="", namespaces=NS)
        version = properties.findtext("d:Version", default="", namespaces=NS)
        if name.casefold() == "microsoftteams" and re.fullmatch(r"\d+(?:\.\d+){1,3}", version):
            versions.append(version)
    next_link = next((x.attrib["href"] for x in root.findall("a:link", NS) if x.get("rel") == "next"), None)
    return versions, next_link


def latest_version(fetch=download):
    # Enumerate pages: Gallery's IsLatestVersion filter has had incorrect results.
    url = GALLERY + "FindPackagesById()?id=%27MicrosoftTeams%27"
    seen, versions = set(), []
    for _ in range(100):
        if url in seen:
            raise ValueError("Gallery pagination loop")
        seen.add(url)
        page, next_link = stable_versions(fetch(url))
        versions.extend(page)
        if next_link is None:
            break
        url = urllib.parse.urljoin(url, next_link)
        parsed = urllib.parse.urlsplit(url)
        if parsed.scheme != "https" or parsed.hostname != "www.powershellgallery.com" or not parsed.path.startswith("/api/v2/"):
            raise ValueError("Unexpected Gallery pagination destination")
    else:
        raise ValueError("Gallery page limit exceeded")
    if not versions:
        raise ValueError("Gallery returned no stable MicrosoftTeams releases")
    return max(versions, key=lambda v: tuple(int(x) for x in v.split(".")) + (0,) * (4 - len(v.split("."))))


def package_version(package):
    with zipfile.ZipFile(package) as archive:
        names = [x for x in archive.namelist() if x.endswith(".nuspec") and "/" not in x]
        if len(names) != 1:
            raise ValueError("Package must contain one root nuspec")
        root = ET.fromstring(archive.read(names[0]))
        fields = {x.tag.rsplit("}", 1)[-1]: x.text for x in root.iter() if x.tag.rsplit("}", 1)[-1] in {"id", "version"}}
        if fields.get("id", "").casefold() != "microsoftteams":
            raise ValueError("Downloaded package is not MicrosoftTeams")
        version = fields.get("version", "")
        if not re.fullmatch(r"\d+(?:\.\d+){1,3}", version):
            raise ValueError("Expected a stable module version")
        return version


def route_pattern(strings):
    fragments = [s for s in strings if s.startswith(("/Teams.", "/Skype."))]
    if not fragments:
        return None
    # Generated clients construct a path from a root literal and literal suffixes.
    # Retain unknown ID slots rather than equating a prefix with a complete route.
    first = fragments[0]
    route = first.split("?", 1)[0]
    start = strings.index(first)
    in_query = "?" in first
    for fragment in strings[start + 1:]:
        if fragment == "?" or fragment.endswith("="):
            in_query = True
        if in_query:
            continue
        if fragment.startswith("/") and not fragment.startswith(("//", "/Teams.", "/Skype.")):
            if route.endswith("/"):
                route += "{id}"
            route += fragment.split("?", 1)[0]
            in_query = "?" in fragment
    if route.endswith("/"):
        route += "{id}"
    return route


def normalize(route):
    route = route.split("?", 1)[0].rstrip("/")
    return re.sub(r"\{[^}]+\}", "{}", route).casefold()


def module_operations(records):
    found, ignored, unresolved = {}, [], []
    for row in records:
        route = route_pattern(row["strings"])
        if route is None:
            if any(x in {"FIELD:" + v for v in VERBS} for x in row["calls"]):
                unresolved.append({"assembly": row["assembly"], "type": row["type"],
                                   "reason": "HTTP method found but route construction is not supported"})
            continue
        match = re.search(r"<([^>]+)>d__", row["type"])
        operation = match.group(1) if match else row["method"]
        if "ViaIdentity" in operation:
            continue  # Same API call, alternate shell input binding.
        methods = sorted({VERBS[x[6:]] for x in row["calls"] if x.startswith("FIELD:") and x[6:] in VERBS})
        evidence = {"assembly": row["assembly"], "type": row["type"], "operation": operation,
                    "route": route, "route_fragments": [s for s in row["strings"] if s.startswith("/")],
                    "query_keys": sorted({key for s in row["strings"]
                                          for key in re.findall(r"(?:^|[?&])([\w$]+)=", s)})}
        if "TelemetryRelay" in operation:
            ignored.append({**evidence, "reason": "PowerShell connection telemetry"})
            continue
        if VOICE.search(operation) or route.startswith(("/Skype.TelephoneNumberMgmt", "/Skype.Ncs", "/Skype.VoiceGroup", "/Teams.PstnHub")):
            ignored.append({**evidence, "reason": "Deferred voice administration (#19)"})
            continue
        if len(methods) != 1:
            unresolved.append({**evidence, "reason": "HTTP method cannot be determined unambiguously"})
            continue
        service = next((service for pattern, service in FAMILIES if re.match(pattern, operation, re.I)), None)
        if service is None:
            service = next((service for pattern, service in ROUTE_FAMILIES if re.match(pattern, route, re.I)), None)
        key = (methods[0], normalize(route), service)
        evidence.update(method=methods[0], service=service)
        found.setdefault(key, evidence)
    if not found:
        raise ValueError("No management API operations extracted; refusing a zero-delta report")
    return sorted(found.values(), key=lambda x: (x["service"] or "", x["route"], x["method"])), ignored, unresolved


def compare(module, sdk):
    findings = []
    for operation in module:
        service = operation["service"]
        if service is None:
            findings.append({"kind": "unmapped_module_operation", "module": operation,
                             "reason": "No reviewed service association; manual mapping required"})
            continue
        candidates = [x for x in sdk["operations"] if x["service"] == service and normalize(x["route"]) == normalize(operation["route"])]
        matching = [x for x in candidates if x["method"] == operation["method"]]
        if not matching:
            unresolved = [entry for entry in sdk.get("unresolved", []) if f"/{service}/" in entry]
            findings.append({"kind": "missing_api_candidate", "module": operation, "sdk_evidence": candidates,
                             "sdk_unresolved_entry_points": unresolved,
                             "reason": "No matching method/route extracted in this service; review unresolved SDK methods before implementation"})
        else:
            module_keys = set(operation["query_keys"])
            sdk_keys = {key for x in matching for key in x.get("query_keys", [])}
            missing = sorted(module_keys - sdk_keys)
            if missing:
                findings.append({"kind": "query_delta_review", "module": operation, "sdk_evidence": matching,
                                 "query_keys": missing, "reason": "Query keys not resolved in SDK evidence; dynamic builders may supply them"})
    return findings


def markdown(report):
    lines = ["# PowerShell management API comparison", "", f"MicrosoftTeams **{report['module']['version']}**, SDK `{report['sdk']['revision']}`.", "",
             "Static comparison of HTTP methods, route templates and query evidence. These are review candidates, not tenant-validation results or a parity percentage.", "",
             f"Module operations: {report['summary']['module_operations']}; SDK operations resolved: {report['summary']['sdk_operations']}; findings: {len(report['findings'])}.", "",
             "| Classification | SDK service | Method | PowerShell route |", "| --- | --- | --- | --- |"]
    for finding in report["findings"]:
        op = finding["module"]
        route = op["route"].replace("|", "\\|").replace("`", "'")
        lines.append(f"| {finding['kind']} | {op['service'] or 'Unmapped'} | {op['method']} | `{route}` |")
    lines.extend(["", "## Extraction limits", "", "- JSON retains the assembly/method and Go file/line evidence for each candidate.",
                  f"- SDK working tree modified: {str(report['sdk'].get('worktree_dirty', False)).lower()}; the source SHA-256 identifies the actual audited files.",
                  "- Shared helpers and dynamic routes can remain unresolved. An unmatched operation is a candidate, not proof that no equivalent exists.",
                  "- Payload expressions and statically resolved query keys are retained in the SDK inventory. This tool does not prove omitted/null/false semantics or full payload equivalence.",
                  "- Module IL paths using other request-building patterns and delegated/sovereign branches require manual review. There is no full-coverage claim.",
                  "- Voice administration and PowerShell connection telemetry are listed separately in JSON.",
                  "- Downloaded module code is inspected as metadata and never imported or executed.", "",
                  f"Unresolved SDK entry points: {len(report['sdk']['unresolved'])}. Unresolved module methods: {len(report['module_unresolved'])}.", ""])
    return "\n".join(lines)


def build_report(package, sdk_root):
    version = package_version(package)
    inspection = json.loads(run(["pwsh", "-NoProfile", "-File", HERE / "read_module.ps1", "-PackagePath", package]))
    records = inspection["records"]
    sdk = json.loads(run(["go", "run", HERE / "sdk_inventory.go", "-root", sdk_root]))
    if not sdk["operations"]:
        raise ValueError("SDK extraction returned no API evidence")
    operations, ignored, unresolved = module_operations(records)
    revision = run(["git", "-C", sdk_root, "rev-parse", "HEAD"])
    dirty = bool(run(["git", "-C", sdk_root, "status", "--porcelain", "--", "msteams"]))
    tool_hash = hashlib.sha256()
    for path in sorted(HERE.glob("*")):
        if path.suffix in {".py", ".ps1", ".cs", ".go"} and not path.name.startswith("test_"):
            tool_hash.update(path.name.encode())
            tool_hash.update(path.read_bytes().replace(b"\r\n", b"\n"))
    report = {"schema_version": 1, "module": {"version": version, "sha256": hashlib.sha256(Path(package).read_bytes()).hexdigest(),
              "source": GALLERY + "package/MicrosoftTeams/" + version},
              "sdk": {**sdk, "revision": revision, "worktree_dirty": dirty}, "tool_sha256": tool_hash.hexdigest(),
              "module_operations": operations, "module_unresolved": unresolved,
              "module_assembly_coverage": inspection["assemblies"], "excluded_operations": ignored,
              "findings": compare(operations, sdk),
              "summary": {"module_operations": len(operations), "sdk_operations": len(sdk["operations"])}}
    return report


def write_report(report, output):
    output.mkdir(parents=True, exist_ok=True)
    (output / "latest.json").write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    (output / "latest.md").write_text(markdown(report), encoding="utf-8")


def report_key(report):
    return (report["module"]["sha256"], report["sdk"]["source_sha256"], report["tool_sha256"])


def pr_delta(report):
    """Render actionable findings inline, within GitHub's PR body size limit."""
    def code(value):
        text = str(value).replace("\r", " ").replace("\n", " ").replace("|", "\\|").replace("`", "'")
        return f"`{text}`"

    def api(finding):
        op = finding["module"]
        return code(f"{op['method']} {op['route']}")

    def evidence(finding):
        references = sorted({f"{item['source']}:{item['line']}" for item in finding.get("sdk_evidence", [])
                             if item.get("source") and item.get("line")})
        return ", ".join(code(reference) for reference in references[:3])

    def missing(finding):
        methods = sorted({item["method"] for item in finding.get("sdk_evidence", [])})
        detail = "No matching method/route extracted."
        if methods:
            detail += " SDK methods found on this route: " + ", ".join(code(method) for method in methods) + "."
        unresolved = len(finding.get("sdk_unresolved_entry_points", []))
        if unresolved:
            detail += (f" {unresolved} SDK entry point remains unresolved." if unresolved == 1
                       else f" {unresolved} SDK entry points remain unresolved.")
        reference = evidence(finding)
        if reference:
            detail += " " + reference
        return f"| {code(finding['module']['service'])} | {api(finding)} | {detail} |"

    def query(finding):
        keys = ", ".join(code(key) for key in finding.get("query_keys", []))
        return f"| {code(finding['module']['service'])} | {api(finding)} | {keys} | {evidence(finding)} |"

    def unmapped(finding):
        return f"| {code(finding['module'].get('operation', 'Unknown'))} | {api(finding)} | Service association requires review. |"

    groups = [
        ("missing_api_candidate", "Missing API candidates", "SDK service | PowerShell API | SDK delta", missing),
        ("query_delta_review", "Query deltas requiring review", "SDK service | API | Query keys not resolved in SDK | SDK evidence", query),
        ("unmapped_module_operation", "Unmapped module operations", "PowerShell module operation | API | Delta", unmapped),
    ]
    findings = report["findings"]
    counts = {kind: sum(item["kind"] == kind for item in findings) for kind, *_ in groups}
    services = {item["module"]["service"] for item in findings if item["module"].get("service")}
    def counted(number, label):
        return f"{number} {label}" + ("" if number == 1 else "s")

    lines = [f"{counted(counts['missing_api_candidate'], 'missing API candidate')}, "
             f"{counted(counts['query_delta_review'], 'query delta')}, and "
             f"{counted(counts['unmapped_module_operation'], 'unmapped operation')} across "
             f"{counted(len(services), 'mapped service')}.", ""]
    # Leave room for the summary/evidence sections and never silently truncate.
    budget = 48000
    for kind, title, columns, render in groups:
        selected = sorted((item for item in findings if item["kind"] == kind),
                          key=lambda item: (item["module"].get("service") or "", item["module"]["route"], item["module"]["method"]))
        lines.extend([f"### {title} ({len(selected)})", ""])
        if not selected:
            lines.extend(["None detected by this static comparison.", ""])
            continue
        lines.extend([f"| {columns} |", "| " + " | ".join("---" for _ in columns.split(" | ")) + " |"])
        shown = 0
        for finding in selected:
            row = render(finding)
            if len(row) > budget:
                continue
            lines.append(row)
            budget -= len(row) + 1
            shown += 1
        if shown < len(selected):
            lines.extend(["", f"Showing {shown} of {len(selected)} findings within the PR body size budget; "
                          "the complete delta is retained in `reports/latest.json` and `reports/latest.md`."])
        lines.append("")
    lines.append("These are static review candidates. Unresolved builders can supply an equivalent API; "
                 "a zero count does not establish parity. Voice remains deferred under #19.")
    return "\n".join(lines)


def pr_body(report):
    return f"""## Summary

```text
MicrosoftTeams {report['module']['version']} -> static API inventory -> Go SDK comparison -> delta record
```

Compared MicrosoftTeams **{report['module']['version']}** with SDK `{report['sdk']['revision']}`.

{pr_delta(report)}

## Evidence

- **Before:** no report for this module/package and SDK source fingerprint.
  **After:** JSON and Markdown record the package SHA-256, SDK revision, methods/routes, query evidence, candidates and extraction limits.
- This is static evidence; no tenant calls or module execution occurred.

## Merge Danger

**Door:** two-way

**Blast Radius:** documentation

Only the generated comparison reports change. Findings require review before SDK implementation.
"""


def github_repository(repository, remote, base):
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_.-]*", remote):
        raise ValueError("Invalid Git remote")
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._/-]*", base):
        raise ValueError("Invalid base branch")
    run(["git", "check-ref-format", "--branch", base], cwd=repository)
    url = run(["git", "remote", "get-url", remote], cwd=repository)
    match = re.search(r"github\.com[:/]([^/]+/[^/]+?)(?:\.git)?$", url)
    if not match:
        raise ValueError("PR publishing requires a GitHub remote")
    return match.group(1)


def open_comparison_pr(repo, base):
    """Find any open comparison PR for this base, including prior versions/drafts."""
    query = urllib.parse.urlencode({"state": "open", "base": base, "per_page": 100})
    pages = json.loads(run(["gh", "api", "--paginate", "--slurp", f"repos/{repo}/pulls?{query}"]))
    if not isinstance(pages, list) or any(not isinstance(page, list) for page in pages):
        raise ValueError("Unexpected pull request listing; refusing to publish without a duplicate check")
    for page in pages:
        for pr in page:
            head = pr.get("head") or {}
            head_repo = head.get("repo") or {}
            if (head.get("ref", "").startswith(BRANCH_PREFIX)
                    and head_repo.get("full_name", "").casefold() == repo.casefold()):
                return pr
    return None


def skip_open_pr(pr):
    print(f"Skipping comparison: open PR #{pr['number']} already exists: {pr['html_url']}")


def publish(repository, remote, base, package):
    # Check again here for direct callers and for a PR opened during download.
    repo = github_repository(repository, remote, base)
    existing = open_comparison_pr(repo, base)
    if existing:
        skip_open_pr(existing)
        return
    # Build from a fresh remote base, never commit the caller's index or worktree.
    run(["git", "fetch", remote, base], cwd=repository)
    base_revision = run(["git", "rev-parse", f"refs/remotes/{remote}/{base}"], cwd=repository)
    with tempfile.TemporaryDirectory(prefix="msteams-comparison-") as temporary:
        worktree = Path(temporary) / "checkout"
        run(["git", "worktree", "add", "--detach", worktree, base_revision], cwd=repository)
        try:
            report = build_report(package, worktree)
            existing_path = worktree / REPORTS[0]
            if existing_path.exists() and report_key(json.loads(existing_path.read_text(encoding="utf-8"))) == report_key(report):
                print("Comparison already recorded on the base branch; no PR needed.")
                return
            digest = hashlib.sha256("|".join(report_key(report)).encode()).hexdigest()[:12]
            # A scheduled/manual peer may have finished while this audit ran.
            existing = open_comparison_pr(repo, base)
            if existing:
                skip_open_pr(existing)
                return
            branch = f"{BRANCH_PREFIX}{report['module']['version']}-{digest}"
            remote_head = run(["git", "ls-remote", "--heads", remote, f"refs/heads/{branch}"], cwd=repository)
            if remote_head:
                run(["git", "fetch", remote, branch], cwd=repository)
                run(["git", "checkout", "--detach", "FETCH_HEAD"], cwd=worktree)
                changed = run(["git", "diff", "--name-only", f"{base_revision}...HEAD"], cwd=worktree).splitlines()
                if any(path not in REPORTS for path in changed):
                    raise ValueError("Existing automation branch contains non-report changes; refusing to overwrite it")
            write_report(report, worktree / Path(REPORTS[0]).parent)
            run(["git", "add", "--", *REPORTS], cwd=worktree)
            if run(["git", "diff", "--cached", "--name-only"], cwd=worktree):
                existing = open_comparison_pr(repo, base)
                if existing:
                    skip_open_pr(existing)
                    return
                run(["git", "commit", "-m", f"docs: compare MicrosoftTeams {report['module']['version']} management APIs"], cwd=worktree)
                run(["git", "push", remote, f"HEAD:refs/heads/{branch}"], cwd=worktree)
            existing = open_comparison_pr(repo, base)
            if existing:
                skip_open_pr(existing)
                return
            body = Path(temporary) / "pr-body.md"
            body.write_text(pr_body(report), encoding="utf-8")
            title = f"docs: compare MicrosoftTeams {report['module']['version']} API coverage"
            print(run(["gh", "pr", "create", "--repo", repo, "--base", base, "--head", branch, "--title", title, "--body-file", body, "--draft"]))
        finally:
            if worktree.resolve().parent != Path(temporary).resolve():
                raise ValueError("Refusing cleanup outside the temporary worktree directory")
            run(["git", "worktree", "remove", "--force", worktree], cwd=repository)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--report-only", action="store_true", help="Write local reports without git writes or a PR")
    parser.add_argument("--check-open-pr", action="store_true", help="Only check for an open comparison PR; set the Actions skip output")
    parser.add_argument("--package", type=Path, help="Audit this local nupkg instead of downloading latest stable")
    parser.add_argument("--repository", type=Path, default=HERE.parents[1])
    parser.add_argument("--output", type=Path, help="Local report directory; requires --report-only")
    parser.add_argument("--remote", default="origin")
    parser.add_argument("--base", default="main")
    args = parser.parse_args(argv)
    if args.output and not args.report_only:
        parser.error("--output requires --report-only")
    if args.check_open_pr and (args.report_only or args.package or args.output):
        parser.error("--check-open-pr cannot be combined with report/package options")
    repository = args.repository.resolve()
    if not args.report_only:
        repo = github_repository(repository, args.remote, args.base)
        existing = open_comparison_pr(repo, args.base)
        if args.check_open_pr:
            if output := os.environ.get("GITHUB_OUTPUT"):
                with Path(output).open("a", encoding="utf-8") as target:
                    target.write(f"skip={'true' if existing else 'false'}\n")
            if existing:
                skip_open_pr(existing)
            else:
                print("No open comparison PR; ready to audit.")
            return
        if existing:
            skip_open_pr(existing)
            return
    with tempfile.TemporaryDirectory(prefix="msteams-gallery-") as temporary:
        package = args.package.resolve() if args.package else Path(temporary) / "MicrosoftTeams.nupkg"
        if args.package is None:
            version = latest_version()
            print(f"Downloading MicrosoftTeams {version} from PowerShell Gallery", file=sys.stderr)
            download(GALLERY + "package/MicrosoftTeams/" + version, package)
            if package_version(package) != version:
                raise ValueError("Gallery package version does not match selected release")
        if args.report_only:
            report = build_report(package, repository)
            output = (args.output or repository / Path(REPORTS[0]).parent).resolve()
            write_report(report, output)
            print(f"{len(report['findings'])} findings; reports: {output}")
        else:
            publish(repository, args.remote, args.base, package)


if __name__ == "__main__":
    try:
        main()
    except (RuntimeError, ValueError, OSError, ET.ParseError, zipfile.BadZipFile) as error:
        print(f"Comparison failed: {error}", file=sys.stderr)
        sys.exit(1)
