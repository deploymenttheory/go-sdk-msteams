import importlib.util
import contextlib
import io
import json
import tempfile
import unittest
import zipfile
from pathlib import Path
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location("comparison", Path(__file__).with_name("compare.py"))
comparison = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(comparison)


def feed(versions, next_link=""):
    entries = "".join(f"<entry><m:properties><d:Id>MicrosoftTeams</d:Id><d:Version>{v}</d:Version></m:properties></entry>" for v in versions)
    link = f'<link rel="next" href="{next_link}"/>' if next_link else ""
    return f'<feed xmlns="{comparison.NS["a"]}" xmlns:m="{comparison.NS["m"]}" xmlns:d="{comparison.NS["d"]}">{entries}{link}</feed>'.encode()


def module_row(operation, verb, strings):
    return {"assembly": "bin/Microsoft.Teams.Test.dll", "type": f"Client+<{operation}>d__0",
            "method": "MoveNext", "strings": strings, "calls": ["FIELD:" + verb]}


class ComparisonTests(unittest.TestCase):
    def test_latest_stable_enumerates_pages_and_compares_numeric_versions(self):
        pages = iter([feed(["8.9.0", "9.0.0-preview"], "?page=2"), feed(["8.10.0", "7.0.0"])])
        self.assertEqual(comparison.latest_version(lambda _: next(pages)), "8.10.0")

    def test_gallery_does_not_follow_untrusted_next_link(self):
        with self.assertRaisesRegex(ValueError, "destination"):
            comparison.latest_version(lambda _: feed(["8.1.0"], "https://untrusted.invalid/page"))

    def test_empty_gallery_fails_instead_of_using_stale_version(self):
        with self.assertRaisesRegex(ValueError, "no stable"):
            comparison.latest_version(lambda _: feed(["9.0.0-preview"]))

    def test_gallery_loop_is_bounded(self):
        with self.assertRaisesRegex(ValueError, "loop"):
            comparison.latest_version(lambda _: feed(["8.1.0"], "https://www.powershellgallery.com/api/v2/repeat"))

    def test_package_identity_is_verified_without_extracting_code(self):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "module.nupkg"
            with zipfile.ZipFile(path, "w") as archive:
                archive.writestr("Module.nuspec", "<package><metadata><id>WrongPackage</id><version>8.1.0</version></metadata></package>")
            with self.assertRaisesRegex(ValueError, "not MicrosoftTeams"):
                comparison.package_version(path)

    def test_module_methods_remain_distinct_on_the_same_route(self):
        rows = [module_row("ConfigurationUpdateConfiguration", "Put", ["/Skype.Policy/configurations/", "/configuration/"]),
                module_row("ConfigurationUpdateConfiguration1", "Patch", ["/Skype.Policy/configurations/", "/configuration/"])]
        ops, _, _ = comparison.module_operations(rows)
        self.assertEqual({x["method"] for x in ops}, {"PUT", "PATCH"})
        self.assertEqual({x["route"] for x in ops}, {"/Skype.Policy/configurations/{id}/configuration/{id}"})

    def test_shifts_delete_is_missing_even_when_get_is_present(self):
        ops, _, _ = comparison.module_operations([module_row("TeamsDisableShiftsConnectionsErrorReport1", "Delete", ["/Teams.ShiftsConnector/api/v1/reports/errors/"])])
        sdk = {"operations": [{"service": "shifts_connections", "method": "GET", "route": "/Teams.ShiftsConnector/api/v1/reports/errors/{reportID}"}]}
        self.assertEqual(comparison.compare(ops, sdk)[0]["kind"], "missing_api_candidate")

    def test_typed_policy_patch_does_not_cover_generic_configuration_service(self):
        ops, _, _ = comparison.module_operations([module_row("ConfigurationUpdateConfiguration1", "Patch", ["/Skype.Policy/configurations/", "/configuration/"])])
        sdk = {"operations": [{"service": "teams_meeting_policy", "method": "PATCH", "route": ops[0]["route"]}]}
        self.assertEqual(comparison.compare(ops, sdk)[0]["kind"], "missing_api_candidate")

    def test_equivalent_template_parameter_names_match(self):
        ops, _, _ = comparison.module_operations([module_row("TeamsGetShiftsConnection1", "Get", ["/Teams.ShiftsConnector/api/v2/connections/"])])
        sdk = {"operations": [{"service": "shifts_connections", "method": "GET", "route": "/Teams.ShiftsConnector/api/v2/connections/{connectionID}"}]}
        self.assertEqual(comparison.compare(ops, sdk), [])

    def test_via_identity_alias_is_not_a_new_api_call(self):
        rows = [module_row("TeamsGetShiftsConnection1", "Get", ["/Teams.ShiftsConnector/api/v2/connections/"]),
                module_row("TeamsGetShiftsConnection1ViaIdentity", "Get", ["/Teams.ShiftsConnector/api/v2/connections/"])]
        self.assertEqual(len(comparison.module_operations(rows)[0]), 1)

    def test_voice_and_telemetry_are_explicit_exclusions(self):
        rows = [module_row("TeamsGetShiftsConnection1", "Get", ["/Teams.ShiftsConnector/api/v2/connections/"]),
                module_row("PhoneNumberGet", "Get", ["/Skype.TelephoneNumberMgmt/numbers"]),
                module_row("TelemetryRelayInternal", "Post", ["/Teams.InternalSupport/TelemetryRelay"])]
        ops, ignored, _ = comparison.module_operations(rows)
        self.assertEqual(len(ops), 1)
        self.assertEqual(len(ignored), 2)

    def test_no_extracted_operations_fails_closed(self):
        with self.assertRaisesRegex(ValueError, "No management"):
            comparison.module_operations([])

    def test_unmapped_operation_requires_review_not_silent_coverage(self):
        ops, _, _ = comparison.module_operations([module_row("UnknownFeature", "Get", ["/Teams.NewFeature/items"])])
        self.assertEqual(comparison.compare(ops, {"operations": []})[0]["kind"], "unmapped_module_operation")

    def test_report_fingerprint_ignores_only_non_source_commit_changes(self):
        a = {"module": {"sha256": "module"}, "sdk": {"source_sha256": "source", "revision": "one"}, "tool_sha256": "tool"}
        b = json.loads(json.dumps(a)); b["sdk"]["revision"] = "two"
        self.assertEqual(comparison.report_key(a), comparison.report_key(b))
        b["sdk"]["source_sha256"] = "new"
        self.assertNotEqual(comparison.report_key(a), comparison.report_key(b))


class PublicationTests(unittest.TestCase):
    def report(self):
        return {"module": {"version": "8.1.0", "sha256": "module"},
                "sdk": {"source_sha256": "source", "revision": "a" * 40, "unresolved": []},
                "tool_sha256": "tool", "module_unresolved": [], "findings": [],
                "summary": {"module_operations": 2, "sdk_operations": 1}}

    def publish(self, *, existing_report=False, branch_files=None, existing_pr=False, pr_during_audit=False):
        commands = []
        checks = 0
        report = self.report()
        with tempfile.TemporaryDirectory() as temporary:
            repository = Path(temporary) / "repository"
            repository.mkdir()
            marker = repository / "unrelated-local-edit.txt"
            marker.write_text("keep this", encoding="utf-8")

            def command(args, *, cwd=None):
                nonlocal checks
                args = [str(x) for x in args]
                commands.append((args, cwd))
                if args[:3] == ["git", "worktree", "add"]:
                    checkout = Path(args[-2]); checkout.mkdir()
                    if existing_report:
                        target = checkout / comparison.REPORTS[0]
                        target.parent.mkdir(parents=True)
                        target.write_text(json.dumps(report), encoding="utf-8")
                if args[:2] == ["git", "rev-parse"]:
                    return "a" * 40
                if args[:2] == ["git", "ls-remote"]:
                    return "b" * 40 if branch_files is not None else ""
                if args[:4] == ["git", "diff", "--name-only", "a" * 40 + "...HEAD"]:
                    return "\n".join(branch_files or [])
                if args[:3] == ["git", "diff", "--cached"]:
                    return "\n".join(comparison.REPORTS)
                if args[:3] == ["git", "remote", "get-url"]:
                    return "https://github.com/example/sdk.git"
                if args[:2] == ["gh", "api"]:
                    checks += 1
                    pr = {"number": 123, "html_url": "https://github.com/example/sdk/pull/123",
                          "head": {"ref": comparison.BRANCH_PREFIX + "older-version", "repo": {"full_name": "example/sdk"}}}
                    return json.dumps([[pr]] if existing_pr or pr_during_audit and checks > 1 else [[]])
                if args[:3] == ["gh", "pr", "create"]:
                    return "https://github.com/example/sdk/pull/123"
                return ""

            with patch.object(comparison, "run", side_effect=command), patch.object(comparison, "build_report", return_value=report) as build, contextlib.redirect_stdout(io.StringIO()):
                try:
                    comparison.publish(repository, "origin", "main", Path("module.nupkg"))
                finally:
                    self.assertEqual(marker.read_text(encoding="utf-8"), "keep this")
                    if any(a[:3] == ["git", "worktree", "add"] for a, _ in commands):
                        self.assertTrue(any(a[:3] == ["git", "worktree", "remove"] for a, _ in commands))
                    if existing_pr:
                        build.assert_not_called()
                    for args, cwd in commands:
                        if args[:2] in (["git", "add"], ["git", "commit"], ["git", "push"]):
                            self.assertNotEqual(cwd, repository)
                        self.assertNotIn("--force-with-lease", args)
                        self.assertNotEqual(args[:2], ["git", "stash"])
            return commands

    def test_publishes_only_report_files_from_isolated_checkout(self):
        commands = self.publish()
        adds = [args for args, _ in commands if args[:2] == ["git", "add"]]
        self.assertEqual(adds, [["git", "add", "--", *comparison.REPORTS]])
        creates = [args for args, _ in commands if args[:3] == ["gh", "pr", "create"]]
        self.assertEqual(len(creates), 1)
        self.assertIn("--body-file", creates[0])

    def test_same_source_package_and_tool_is_a_noop(self):
        commands = self.publish(existing_report=True)
        self.assertFalse(any(args[:2] in (["gh", "pr"], ["git", "push"]) for args, _ in commands))

    def test_existing_pr_skips_before_fetch_audit_or_branch_changes(self):
        commands = self.publish(branch_files=list(comparison.REPORTS), existing_pr=True)
        self.assertFalse(any(args[:2] in (["git", "fetch"], ["git", "worktree"], ["git", "push"], ["gh", "pr"])
                             for args, _ in commands))

    def test_pr_opened_during_audit_skips_before_writing_reports(self):
        commands = self.publish(pr_during_audit=True)
        self.assertFalse(any(args[:2] in (["git", "add"], ["git", "commit"], ["git", "push"], ["gh", "pr"])
                             for args, _ in commands))

    def test_branch_with_human_code_changes_is_never_pushed(self):
        with self.assertRaisesRegex(ValueError, "non-report"):
            self.publish(branch_files=["msteams/client/transport.go"])

    def test_pr_body_outlines_api_query_and_unmapped_deltas_inline(self):
        report = self.report()
        report["findings"] = [
            {"kind": "missing_api_candidate", "module": {
                "service": "configuration_diagnostics", "method": "PATCH",
                "route": "/Skype.Policy/configurations/{type}/configuration/{name}"},
             "sdk_evidence": [{"method": "PUT", "source": "msteams/teams_admin_api/configuration_diagnostics/service.go", "line": 149}],
             "sdk_unresolved_entry_points": ["dynamic-helper"]},
            {"kind": "missing_api_candidate", "module": {
                "service": "shifts_connections", "method": "DELETE",
                "route": "/Teams.ShiftsConnector/api/v1/reports/errors/{id}"}},
            {"kind": "query_delta_review", "module": {
                "service": "ai_agents", "method": "GET", "route": "/Teams.PlatformService/AiAgents"},
             "query_keys": ["continuationToken"], "sdk_evidence": []},
            {"kind": "unmapped_module_operation", "module": {
                "service": None, "operation": "NewFeatureGet", "method": "GET", "route": "/Teams.NewFeature/items"}},
        ]
        body = comparison.pr_body(report)
        self.assertIn("2 missing API candidates, 1 query delta, and 1 unmapped operation", body)
        for finding in report["findings"]:
            self.assertIn(f"{finding['module']['method']} {finding['module']['route']}", body)
        self.assertIn("SDK methods found on this route: `PUT`", body)
        self.assertIn("configuration_diagnostics/service.go:149", body)
        self.assertIn("1 SDK entry point remains unresolved", body)
        self.assertIn("`continuationToken`", body)
        self.assertIn("`NewFeatureGet`", body)

    def test_pr_body_with_no_findings_does_not_claim_parity(self):
        body = comparison.pr_body(self.report())
        self.assertIn("0 missing API candidates", body)
        self.assertIn("None detected by this static comparison", body)
        self.assertIn("a zero count does not establish parity", body)

    def test_large_delta_is_bounded_and_truncation_is_disclosed(self):
        report = self.report()
        report["findings"] = [{"kind": "missing_api_candidate", "module": {
            "service": "shifts_connections", "method": "DELETE", "route": "/Teams.ShiftsConnector/" + str(i) + "x" * 600}}
            for i in range(200)]
        body = comparison.pr_body(report)
        self.assertLess(len(body), 60000)
        self.assertIn("200 missing API candidates", body)
        self.assertIn("of 200 findings within the PR body size budget", body)

    def test_pr_table_escapes_module_text(self):
        report = self.report()
        report["findings"] = [{"kind": "missing_api_candidate", "module": {
            "service": "shifts_connections", "method": "DELETE", "route": "/Teams.Test/`value|\nnext"}}]
        body = comparison.pr_body(report)
        self.assertIn("/Teams.Test/'value\\| next", body)
        self.assertNotIn("\nnext", body)


class ExistingPullRequestTests(unittest.TestCase):
    def existing(self, repo="example/sdk"):
        return {"number": 123, "html_url": "https://github.com/example/sdk/pull/123", "draft": True,
                "head": {"ref": comparison.BRANCH_PREFIX + "8.0.0-old-fingerprint", "repo": {"full_name": repo}}}

    def test_all_pages_are_checked_and_previous_version_drafts_block_new_prs(self):
        existing = self.existing()
        with patch.object(comparison, "run", return_value=json.dumps([[{"head": {"ref": "unrelated"}}], [existing]])) as command:
            self.assertEqual(comparison.open_comparison_pr("example/sdk", "release/next"), existing)
        args = command.call_args.args[0]
        self.assertIn("--paginate", args)
        self.assertIn("--slurp", args)
        self.assertIn("base=release%2Fnext", args[-1])
        self.assertIn("state=open", args[-1])

    def test_fork_with_matching_branch_name_does_not_block_comparison(self):
        with patch.object(comparison, "run", return_value=json.dumps([[self.existing("someone/fork")]])):
            self.assertIsNone(comparison.open_comparison_pr("example/sdk", "main"))

    def test_malformed_listing_fails_instead_of_assuming_no_pr(self):
        with patch.object(comparison, "run", return_value="{}"):
            with self.assertRaisesRegex(ValueError, "duplicate check"):
                comparison.open_comparison_pr("example/sdk", "main")

    def test_main_skips_gallery_download_when_comparison_pr_is_open(self):
        with patch.object(comparison, "github_repository", return_value="example/sdk"), \
                patch.object(comparison, "open_comparison_pr", return_value=self.existing()), \
                patch.object(comparison, "latest_version") as latest, \
                patch.object(comparison, "download") as download, \
                patch.object(comparison, "publish") as publish, contextlib.redirect_stdout(io.StringIO()):
            comparison.main([])
        latest.assert_not_called()
        download.assert_not_called()
        publish.assert_not_called()

    def test_workflow_preflight_emits_skip_output_without_audit(self):
        for existing, expected in [(self.existing(), "true"), (None, "false")]:
            with self.subTest(skip=expected), tempfile.TemporaryDirectory() as temporary:
                output = Path(temporary) / "outputs"
                with patch.object(comparison, "github_repository", return_value="example/sdk"), \
                        patch.object(comparison, "open_comparison_pr", return_value=existing), \
                        patch.dict(comparison.os.environ, {"GITHUB_OUTPUT": str(output)}), \
                        patch.object(comparison, "latest_version") as latest, contextlib.redirect_stdout(io.StringIO()):
                    comparison.main(["--check-open-pr"])
                self.assertEqual(output.read_text(encoding="utf-8"), f"skip={expected}\n")
                latest.assert_not_called()


if __name__ == "__main__":
    unittest.main()
