import argparse
import contextlib
import importlib.util
import io
import json
import os
import re
from pathlib import Path
import subprocess
import tarfile
import tempfile
import unittest
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location('acceptance_ci', Path(__file__).resolve().parents[1] / 'ci.py')
ci = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ci)


def registry(*steps, service='svc', package='./fixture'):
    """A registry with one auth step and one service partition."""
    return {'auth': {'package': './auth', 'steps': [{'id': 'authentication', 'tests': ['TestAccAuth']}]},
            'services': {service: {'package': package, 'steps': list(steps)}}}


def service_run(root, **kwargs):
    return argparse.Namespace(auth=False, service='svc', step=None, report_directory=root / 'reports', **kwargs)


class AcceptanceGuardTests(unittest.TestCase):
    def test_audience_probe_strict_and_failure_preserved(self):
        marker = '[DEBUG-migration366-audience] '
        value = dict(method='certificate', variant='skype-admin', acquired=True, status=401,
                     category='token', aadsts_code=0, idx_code=0)
        self.assertEqual(ci.migration_audience_probe(marker + json.dumps(value)), value)
        name = 'TestAccPrivateChannelMigrationReadOnly'
        report = ci.evaluate([{'Test': name, 'Action': 'output', 'Output': marker + json.dumps(value)},
                              {'Test': name, 'Action': 'fail'}], [name], 1)
        self.assertEqual(report['outcome'], 'failed')
        self.assertEqual(report['audience_probes'], {name: [value]})
        for addition in ({'token': 'private-token'}, {'body': 'private-body'}, {'variant': 'private-resource'},
                         {'status': True}, {'acquired': 'yes'}, {'acquired': False}, {'category': 'private-error'},
                         {'method': 'private-identity'}, {'idx_code': True}):
            self.assertIsNone(ci.migration_audience_probe(marker + json.dumps(value | addition)))
        unavailable = value | dict(acquired=False, status=0, category='not-read')
        self.assertEqual(ci.migration_audience_probe(marker + json.dumps(unavailable)), unavailable)
        for raw in ('null', '[]', '"private"', 'x' * 1025):
            self.assertIsNone(ci.migration_audience_probe(marker + raw))

    def test_identity_inventory_is_strict_and_does_not_hide_failure(self):
        value = dict.fromkeys(('metadata_available', 'account_enabled', 'directory_roles_available',
                               'teams_administrator_present', 'teams_administrator_tenant_wide',
                               'app_roles_available', 'skype_resource_available', 'skype_assignment_known',
                               'skype_app_role_present', 'delegated_grants_available',
                               'skype_delegated_grant_known', 'skype_delegated_grant_present',
                               'graph_resource_available', 'organization_read_all_known', 'organization_read_all_present',
                               'application_manifest_available', 'configured_skype_resource_present'), False)
        value.update(method='certificate', metadata_status=403, directory_roles_status=0,
                     app_roles_status=0, skype_resource_status=0, delegated_grants_status=0, graph_resource_status=0,
                     application_manifest_status=0)
        marker = '[DEBUG-migration366-inventory] '
        self.assertEqual(ci.migration_identity_inventory(marker + json.dumps(value)), value)
        name = 'TestAccPrivateChannelMigrationReadOnly'
        report = ci.evaluate([{'Test': name, 'Action': 'output', 'Output': marker + json.dumps(value)},
                              {'Test': name, 'Action': 'fail'}], [name], 1)
        self.assertEqual(report['outcome'], 'failed')
        self.assertEqual(report['identity_inventories'], {name: [value]})
        for addition in ({'principal_id': 'private-id'}, {'error': 'private-error'}, {'metadata_status': True},
                         {'method': 'private-app'}, {'account_enabled': True},
                         {'teams_administrator_present': True}, {'skype_assignment_known': True},
                         {'skype_app_role_present': True}, {'metadata_available': True},
                         {'metadata_status': 600}, {'app_roles_available': 'false'},
                         {'skype_delegated_grant_known': True}, {'skype_delegated_grant_present': True},
                         {'organization_read_all_known': True}, {'organization_read_all_present': True},
                         {'configured_skype_resource_present': True}):
            self.assertIsNone(ci.migration_identity_inventory(marker + json.dumps(value | addition)))
        complete = value | dict(metadata_status=200, metadata_available=True, account_enabled=True,
                                directory_roles_status=200, directory_roles_available=True,
                                app_roles_status=200, app_roles_available=True,
                                skype_resource_status=200, skype_resource_available=True,
                                skype_assignment_known=True)
        self.assertEqual(ci.migration_identity_inventory(marker + json.dumps(complete)), complete)
        for raw in ('[]', 'null', '"private"', 'bad-json', 'x' * 4097):
            self.assertIsNone(ci.migration_identity_inventory(marker + raw))
    def setUp(self):
        # These tests load synthetic registries unrelated to a surrounding
        # workflow dispatch. Manual selection has dedicated isolated tests.
        selection = patch.dict(os.environ, {'MSTEAMS_ACC_CONFIGURATION_UPDATES': '', 'MSTEAMS_ACC_VOICEMAIL_CERT_DEBUG': '', 'GITHUB_JOB': ''})
        selection.start()
        self.addCleanup(selection.stop)

    def test_ext_compositions_require_each_phase_and_pinned_comparison(self):
        for proof, test in [('ext-integration', 'TestAccGenericTypedConfigurationComposition'),
                            ('ext-agent-template', 'TestAccAgentTargetTemplateComposition')]:
            markers, oracle, count = ci.PROOFS[proof]
            events = [{'Test': test, 'Action': 'output', 'Output': marker}
                      for marker in markers + [oracle] * count]
            events.append({'Test': test, 'Action': 'pass'})
            self.assertEqual(ci.evaluate(events, [test], 0, proof=proof)['outcome'], 'passed')
            for omitted in markers + [oracle]:
                incomplete = events.copy()
                incomplete.remove(next(event for event in incomplete if event.get('Output') == omitted))
                with self.subTest(proof=proof, omitted=omitted):
                    self.assertEqual(ci.evaluate(incomplete, [test], 0, proof=proof)['outcome'], 'failed')

    def test_private_migration_diagnostics_allow_only_enums_and_flags(self):
        name = 'TestAccPrivateChannelMigrationReadOnly'
        value = dict.fromkeys(('route_match', 'authorization_present', 'jwt_parsed', 'audience_match',
                               'tenant_match', 'client_match', 'issuer_match', 'time_valid', 'app_claim',
                               'roles_present', 'directory_roles_present', 'scopes_present'), True)
        value.update(method='certificate', status=401, body_kind='json', challenge='invalid_token', token_format='signed')
        events = [{'Test': name, 'Action': 'output', 'Output': '[DEBUG-migration366] ' + json.dumps(value)},
                  {'Test': name, 'Action': 'fail'}]
        report = ci.evaluate(events, [name], 1, proof='private-migration-read')
        self.assertEqual(report['outcome'], 'failed')
        self.assertEqual(report['auth_diagnostics'], {name: [value]})
        for addition in ({'token': 'private-token'}, {'method': 'private-identity'},
                         {'audience_match': 'private-audience'}, {'status': True}):
            unsafe = value | addition
            self.assertIsNone(ci.migration_diagnostic('[DEBUG-migration366] ' + json.dumps(unsafe)))
        self.assertIsNone(ci.migration_diagnostic('[DEBUG-migration366] not-json private-token'))
        backend = {'method': 'certificate', 'category': 'authorization', 'aadsts_code': 501051, 'idx_code': 0}
        self.assertEqual(ci.migration_backend_diagnostic('[DEBUG-migration366-response] ' + json.dumps(backend)), backend)
        self.assertIsNone(ci.migration_backend_diagnostic('[DEBUG-migration366-response] ' + json.dumps(backend | {'body': 'private-response'})))

    def test_ext_composition_tracks_both_configuration_adapters(self):
        fixture = registry({'id': 'reads', 'tests': ['TestAccRead']},
                           service='ext_integration', package='./tests/integration/lab/ext_integration')
        for path in ['msteams/teams_admin_api/configuration_diagnostics/service.go',
                     'msteams/teams_admin_api/teams_feedback_policy/models.go',
                     'tests/integration/lab/configuration_diagnostics/recovery.go',
                     'msteams/teams_admin_api/ai_agents/models.go',
                     'msteams/teams_admin_api/call_templates/service.go']:
            with self.subTest(path=path):
                self.assertEqual(ci.changed_services(fixture, [path], fixture), ['ext_integration'])
        self.assertEqual(ci.changed_services(fixture, ['README.md'], fixture), [])

    def test_call_integration_requires_every_phase_and_two_oracle_comparisons(self):
        test = 'TestAccScheduleAutoAttendantComposition'
        markers, oracle, count = ci.PROOFS['call-integration']
        events = [{'Test': test, 'Action': 'output', 'Output': marker}
                  for marker in markers + [oracle] * count]
        events.append({'Test': test, 'Action': 'pass'})
        self.assertEqual(ci.evaluate(events, [test], 0, proof='call-integration')['outcome'], 'passed')
        for omitted in markers + [oracle]:
            incomplete = events.copy()
            incomplete.remove(next(event for event in incomplete if event.get('Output') == omitted))
            with self.subTest(omitted=omitted):
                self.assertEqual(ci.evaluate(incomplete, [test], 0, proof='call-integration')['outcome'], 'failed')

    def test_call_integration_tracks_both_composed_services(self):
        fixture = registry({'id': 'reads', 'tests': ['TestAccRead']},
                           service='call_integration', package='./tests/integration/lab/call_integration')
        for path in ['msteams/teams_admin_api/auto_attendants/models.go',
                     'msteams/teams_admin_api/schedules/service.go',
                     'tests/integration/lab/auto_attendants/recovery.go',
                     'tests/integration/lab/schedules/schedules_test.go']:
            with self.subTest(path=path):
                self.assertEqual(ci.changed_services(fixture, [path], fixture), ['call_integration'])
        self.assertEqual(ci.changed_services(fixture, ['README.md'], fixture), [])

    def test_skip_selection_requires_exact_registered_names_and_public_reasons(self):
        suites = registry({'id': 'crud', 'tests': ['TestAccRead', 'TestAccPhone']})
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'skips.json').write_text(json.dumps({'TestAccPhone': 'No lab phone inventory.'}))
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {}, clear=True):
                self.assertEqual(ci.selected_skips(suites), {'TestAccPhone': 'No lab phone inventory.'})
                self.assertEqual(ci.selected_skips(suites, argparse.Namespace(include_test=['TestAccPhone'])), {})
                self.assertEqual(ci.selected_skips(suites, argparse.Namespace(skip_test=['TestAccRead'], skip_reason='Maintenance.')),
                                 {'TestAccPhone': 'No lab phone inventory.', 'TestAccRead': 'Maintenance.'})
                for args in [
                    argparse.Namespace(skip_test=['TestAccRead']),
                    argparse.Namespace(skip_test=['TestAccUnknown'], skip_reason='Maintenance.'),
                    argparse.Namespace(skip_test=['TestAcc.*'], skip_reason='Maintenance.'),
                    argparse.Namespace(include_test=['TestAccRead']),
                    argparse.Namespace(include_test=['TestAccPhone'], skip_test=['TestAccPhone'], skip_reason='Maintenance.'),
                    argparse.Namespace(skip_test=['TestAccRead'], skip_reason='reason\n::error::injection'),
                ]:
                    with self.subTest(args=args), self.assertRaises(ci.AcceptanceFailure):
                        ci.selected_skips(suites, args)
                with patch.dict(os.environ, {'MSTEAMS_ACC_SKIP_TESTS': 'TestAccRead', 'MSTEAMS_ACC_SKIP_REASON': 'Maintenance.', 'MSTEAMS_ACC_INCLUDE_TESTS': 'TestAccPhone'}):
                    self.assertEqual(ci.selected_skips(suites), {'TestAccRead': 'Maintenance.'})
                (root / 'skips.json').write_text(json.dumps({'TestAccUnknown': 'Stale selection.'}))
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.selected_skips(suites)

    def test_selective_crud_skip_runs_other_tests_and_counts_only_their_journals(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'private'
            journals = private / 'journals'
            journals.mkdir(parents=True)
            active, skipped = 'TestAccRead', 'TestAccPhone'
            (root / 'suites.json').write_text(json.dumps(registry({'id': 'crud', 'tests': [active, skipped], 'mutation': True, 'proof': 'owned-crud', 'journal_entries_per_test': 1})))
            (root / 'skips.json').write_text(json.dumps({skipped: 'No lab phone inventory.'}))
            invoked = []

            def process(command, **kwargs):
                if command[0] == 'git':
                    return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                invoked.append(command)
                for marker in ci.PROOF_MARKERS + [ci.ORACLE_MARKER] * 2:
                    kwargs['stdout'].write(json.dumps({'Test': active, 'Action': 'output', 'Output': marker}) + '\n')
                kwargs['stdout'].write(json.dumps({'Test': active, 'Action': 'pass'}) + '\n')
                (journals / 'owned.json').write_text(json.dumps({'entries': [{'state': 'cleaned'}]}))
                return subprocess.CompletedProcess(command, 0)

            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private)}, clear=True), patch.object(ci.subprocess, 'run', side_effect=process), contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(ci.run(service_run(root)), 0)
            self.assertEqual(len(invoked), 1)
            pattern = invoked[0][invoked[0].index('-run') + 1]
            self.assertEqual(pattern, '^(TestAccRead)$')
            report = json.loads((root / 'reports/svc--crud.json').read_text())
            self.assertEqual(report['expected_cleanup_journal_entries'], 1)
            self.assertEqual((report['suite'], report['service'], report['step'], report['phase']), ('svc/crud', 'svc', 'crud', 'writes'))
            self.assertEqual(report['cleanup_journal_entries_cleaned'], 1)
            self.assertEqual(report['tests'][1], {'name': skipped, 'outcome': 'skip', 'skip_reason': 'No lab phone inventory.'})
            self.assertTrue(ci.report_matches_selection(report, {'tests': [active, skipped]}, {skipped: 'No lab phone inventory.'}))

    def test_entire_skipped_suite_never_starts_go_or_counts_as_passed(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'private'
            private.mkdir()
            (root / 'suites.json').write_text(json.dumps(registry({'id': 'phone', 'tests': ['TestAccPhone'], 'mutation': True, 'proof': 'owned-crud', 'journal_entries_per_test': 1})))
            (root / 'skips.json').write_text(json.dumps({'TestAccPhone': 'No lab phone inventory.'}))
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private)}, clear=True), patch.object(ci.subprocess, 'run', return_value=subprocess.CompletedProcess([], 0, stdout='a' * 40 + '\n')) as process, contextlib.redirect_stdout(io.StringIO()) as output:
                self.assertEqual(ci.run(service_run(root)), 0)
            self.assertEqual(process.call_count, 1)
            self.assertEqual(process.call_args.args[0][0], 'git')
            report = json.loads((root / 'reports/svc--phone.json').read_text())
            self.assertEqual(report['outcome'], 'skipped')
            self.assertEqual(report['expected_cleanup_journal_entries'], 0)
            self.assertIn('SKIP TestAccPhone: No lab phone inventory.', output.getvalue())
            self.assertNotIn('FAIL', output.getvalue())
            self.assertFalse(list(private.glob('*.jsonl')))

    def test_aggregate_accepts_only_the_requested_skips_and_displays_reasons(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            reports = root / 'reports'
            reports.mkdir()
            (root / 'suites.json').write_text(json.dumps(registry({'id': 'crud', 'tests': ['TestAccRead', 'TestAccPhone']})))
            (root / 'skips.json').write_text(json.dumps({'TestAccPhone': 'No lab phone inventory.'}))
            (reports / 'auth.json').write_text(json.dumps({'suite': 'auth/authentication', 'auth_method': 'all', 'outcome': 'passed',
                                                           'tests': [{'name': 'TestAccAuth', 'outcome': 'pass'}]}))
            (reports / 'svc.json').write_text(json.dumps({'suite': 'svc/crud', 'auth_method': 'client-secret', 'outcome': 'passed', 'tests': [
                {'name': 'TestAccRead', 'outcome': 'pass'},
                {'name': 'TestAccPhone', 'outcome': 'skip', 'skip_reason': 'No lab phone inventory.'}]}))
            summary = root / 'summary.md'
            args = argparse.Namespace(report_directory=reports)
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'GITHUB_STEP_SUMMARY': str(summary)}, clear=True), contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(ci.summarize(args), 0)
                rendered = summary.read_text()
                self.assertIn('### Configured skips', rendered)
                self.assertIn('No lab phone inventory.', rendered)
                self.assertIn('provide no acceptance evidence', rendered)
                self.assertNotIn('Failed test', rendered)
                # A test's own t.Skip is still a failure, even if the parent report says passed.
                path = reports / 'svc.json'
                original = json.loads(path.read_text())
                for change in ['runtime-skip', 'wrong-reason', 'missing', 'duplicate', 'include-configured']:
                    report = json.loads(json.dumps(original))
                    overrides = args
                    if change == 'runtime-skip':
                        report['tests'][0]['outcome'] = 'skip'
                    elif change == 'wrong-reason':
                        report['tests'][1]['skip_reason'] = 'Different reason.'
                    elif change == 'missing':
                        report['tests'].pop()
                    elif change == 'duplicate':
                        report['tests'].append(report['tests'][1])
                    else:
                        overrides = argparse.Namespace(report_directory=reports, include_test=['TestAccPhone'])
                    path.write_text(json.dumps(report))
                    with self.subTest(change=change):
                        self.assertEqual(ci.summarize(overrides), 1)

    def test_populated_shared_calling_requires_list_edits_and_four_comparisons(self):
        test = 'TestAccSharedCallingRoutingPolicyPopulatedCRUD'
        proof = 'owned-shared-calling-populated-crud'
        markers, oracle, count = ci.PROOFS[proof]
        events = [{'Test': test, 'Action': 'output', 'Output': marker} for marker in markers + [oracle] * count]
        events.append({'Test': test, 'Action': 'pass'})
        self.assertEqual(ci.evaluate(events, [test], 0, proof=proof)['outcome'], 'passed')
        for absent in ['shared calling populated list edit/clear: passed', oracle]:
            missing = events.copy()
            missing.remove(next(event for event in missing if event.get('Output') == absent))
            with self.subTest(absent=absent):
                self.assertEqual(ci.evaluate(missing, [test], 0, proof=proof)['outcome'], 'failed')

    def test_media_logging_group_grant_requires_each_phase_and_three_comparisons(self):
        test = 'TestAccMediaLoggingPolicyGroupGrant'
        proof = 'media-logging-group-grant'
        markers, oracle, count = ci.PROOFS[proof]
        events = [{'Test': test, 'Action': 'output', 'Output': marker} for marker in markers + [oracle] * count]
        events.append({'Test': test, 'Action': 'pass'})
        self.assertEqual(ci.evaluate(events, [test], 0, proof=proof)['outcome'], 'passed')
        for absent in markers + [oracle]:
            missing = events.copy()
            missing.remove(next(event for event in missing if event.get('Output') == absent))
            with self.subTest(absent=absent):
                self.assertEqual(ci.evaluate(missing, [test], 0, proof=proof)['outcome'], 'failed')

    def test_optional_phone_fixture_rejects_foreign_tenants_and_dial_codes(self):
        tenant = '11111111-1111-1111-1111-111111111111'
        fixture = {'tenant_id': tenant, 'resource_account_id': '22222222-2222-2222-2222-222222222222',
                   'emergency_numbers': ['+12025550101', '+12025550102']}
        # Parser vectors only; these reserved numbers are never submitted to a tenant.
        self.assertEqual(ci.shared_calling_fixture(tenant, json.dumps(fixture)), fixture)
        for update in [
            {'tenant_id': '33333333-3333-3333-3333-333333333333'},
            {'resource_account_id': 'not-an-account-id'},
            {'emergency_numbers': ['112', '999']},
            {'emergency_numbers': ['+12025550101']},
            {'emergency_numbers': ['+12025550101', '+12025550101']},
            {'emergency_numbers': ['+12025550101', None]},
            {'unexpected': 'private-value'},
        ]:
            with self.subTest(update=update), self.assertRaises(ci.AcceptanceFailure) as failure:
                ci.shared_calling_fixture(tenant, json.dumps(fixture | update))
            self.assertNotIn('private-value', str(failure.exception))

    def test_read_mismatch_diagnostics_publish_only_fixed_reasons(self):
        test = 'TestAccNotificationAndFeedsPolicyReadOnly'
        events = [
            {'Test': test, 'Action': 'output', 'Output': 'read/list comparison: metadata values differ private-tenant-value'},
            {'Test': test, 'Action': 'fail'},
        ]
        report = ci.evaluate(events, [test], 1)
        self.assertEqual(report['failure_reasons'][test], ['read/list comparison: metadata values differ'])
        self.assertNotIn('private-tenant-value', json.dumps(report))

    def test_metadata_paths_publish_fixed_schema_names_without_values(self):
        test = 'TestAccRoomVideoTeleConferencingPolicyReadOnly'
        paths = ['Key.ScopeClass', 'Key.SchemaId', 'Key.AuthorityId',
                 'Key.DefaultXml.SchemaId', 'Key.DefaultXml.Data', 'Key.DefaultXml.ConfigObject',
                 'Key.DefaultXml.Signature', 'Key.DefaultXml.IsModified', 'Key.XmlRoot',
                 'ConfigMetadata', 'ConfigId']
        for path in paths:
            reason = 'read/list metadata: ' + path + ' differs'
            report = ci.evaluate([
                {'Test': test, 'Action': 'output', 'Output': reason + ' private-value'},
                {'Test': test, 'Action': 'output', 'Output': 'read/list metadata: private-property differs'},
                {'Test': test, 'Action': 'fail'},
            ], [test], 1)
            self.assertEqual(report['failure_reasons'][test], [reason])
            self.assertNotIn('private-', json.dumps(report))

    def test_populated_team_templates_require_edit_clear_and_four_comparisons(self):
        test = 'TestAccTemplatePermissionPopulatedCRUD'
        proof = 'owned-template-permission-populated-crud'
        markers, oracle, count = ci.PROOFS[proof]
        events = [{'Test': test, 'Action': 'output', 'Output': marker} for marker in markers + [oracle] * count]
        events.append({'Test': test, 'Action': 'pass'})
        self.assertEqual(ci.evaluate(events, [test], 0, proof=proof)['outcome'], 'passed')
        for absent in ['policy hidden-list edit/read-back: passed', 'policy hidden-list clear/read-back: passed', oracle]:
            missing = events.copy()
            missing.remove(next(event for event in missing if event.get('Output') == absent))
            with self.subTest(absent=absent):
                self.assertEqual(ci.evaluate(missing, [test], 0, proof=proof)['outcome'], 'failed')

    def test_update_management_requires_datetime_list_phases_and_five_comparisons(self):
        test = 'TestAccUpdateManagementPolicyCRUD'
        proof = 'owned-update-management-crud'
        markers, oracle, count = ci.PROOFS[proof]
        events = [{'Test': test, 'Action': 'output', 'Output': marker} for marker in markers + [oracle] * count]
        events.append({'Test': test, 'Action': 'pass'})
        self.assertEqual(ci.evaluate(events, [test], 0, proof=proof)['outcome'], 'passed')
        for absent in ['update-management DateTime update/read-back: passed', 'update-management list edit/read-back: passed', 'update-management list clear/read-back: passed', oracle]:
            missing = events.copy()
            missing.remove(next(event for event in missing if event.get('Output') == absent))
            with self.subTest(absent=absent):
                self.assertEqual(ci.evaluate(missing, [test], 0, proof=proof)['outcome'], 'failed')

    def test_skip_missing_empty_and_failed_process_cannot_pass(self):
        for events, expected, code in [
            ([{'Test': 'TestAccRead', 'Action': 'skip'}], ['TestAccRead'], 0),
            ([], ['TestAccRead'], 0),
            ([], [], 0),
            ([{'Test': 'TestAccRead', 'Action': 'pass'}], ['TestAccRead'], 1),
            ([{'Test': 'TestAccRead', 'Action': 'pass'}, {'Test': 'TestAccRead/fixture', 'Action': 'skip'}], ['TestAccRead'], 0),
        ]:
            with self.subTest(events=events, expected=expected, code=code):
                self.assertEqual(ci.evaluate(events, expected, code)['outcome'], 'failed')

    def test_failed_test_summary_names_the_test_and_http_status(self):
        events = [
            {'Test': 'TestAccPrivacyRead', 'Action': 'output', 'Output': 'Global read failed (HTTP 403); private-response'},
            {'Test': 'TestAccPrivacyRead', 'Action': 'fail'},
        ]
        report = ci.evaluate(events, ['TestAccPrivacyRead'], 1)
        report.update(suite='svc/reads', auth_method='client-secret')
        with tempfile.TemporaryDirectory() as directory:
            summary = Path(directory) / 'summary.md'
            output = io.StringIO()
            with patch.dict(os.environ, {'GITHUB_STEP_SUMMARY': str(summary), 'GITHUB_ACTIONS': 'true'}), contextlib.redirect_stdout(output):
                ci.print_report(report)
                ci.write_summary([report])
            self.assertIn('TestAccPrivacyRead: HTTP 403', output.getvalue())
            self.assertIn('::error title=TestAccPrivacyRead::HTTP 403', output.getvalue())
            self.assertIn('`TestAccPrivacyRead` | HTTP 403', summary.read_text())
            self.assertNotIn('private-response', output.getvalue() + summary.read_text())

    def test_prepare_names_missing_secrets_without_exposing_present_values(self):
        with patch.dict(os.environ, {'MSTEAMS_LAB_TENANT_ID': 'private-tenant-value'}, clear=True):
            with self.assertRaises(ci.AcceptanceFailure) as failure:
                ci.prepare(argparse.Namespace(metadata=None, archive=None))
        self.assertIn('MSTEAMS_LAB_CLIENT_ID', str(failure.exception))
        self.assertIn('MSTEAMS_LAB_RECOVERY_CERTIFICATE_PEM', str(failure.exception))
        self.assertIn('MSTEAMS_LAB_CALL_HOLD_AUDIO_FILE_ID', str(failure.exception))
        self.assertIn('MSTEAMS_LAB_USER_FIXTURE_JSON', str(failure.exception))
        self.assertIn('MSTEAMS_LAB_GROUP_FIXTURE_JSON', str(failure.exception))
        self.assertNotIn('MSTEAMS_LAB_TENANT_ID', str(failure.exception))
        self.assertNotIn('private-tenant-value', str(failure.exception))

    def test_fixed_assertions_keep_the_reason_without_raw_output(self):
        for name, reason in [
            ('TestAccOnlineVoicemailReadOnly', 'pinned voicemail projection unavailable'),
            ('TestAccMobilityPolicyReadOnly', 'Go and PowerShell compiled scalar getters differ'),
            ('TestAccMultiTenantOrganizationConfigurationUpdateRestore', 'multi-tenant original state not independently restored'),
            ('TestAccRecordingRollOutPolicyCRUD', 'recording rollout sparse update included an unbound field'),
        ]:
            with self.subTest(name=name):
                report = ci.evaluate([
                    {'Test': name, 'Action': 'output', 'Output': reason + ': private-response'},
                    {'Test': name, 'Action': 'fail'},
                ], [name], 1)
                report.update(suite='svc/reads', auth_method='client-secret')
                output = io.StringIO()
                with contextlib.redirect_stdout(output):
                    ci.print_report(report)
                self.assertIn(name + ': ' + reason, output.getvalue())
                self.assertNotIn('private-response', output.getvalue() + json.dumps(report))

    def test_call_create_diagnostics_keep_bounded_category_only(self):
        name = 'TestAccScheduleAutoAttendantComposition'
        reason = 'integrated attendant validation category: association-priority'
        report = ci.evaluate([
            {'Test': name, 'Action': 'output', 'Output': reason + ' private-response'},
            {'Test': name, 'Action': 'fail'},
        ], [name], 1)
        self.assertEqual(report['failure_reasons'][name], [reason])
        self.assertNotIn('private-response', json.dumps(report))

    def test_failure_reason_keeps_fixed_assertion_only(self):
        name = 'TestAccACSFederationConfigurationReadOnly'
        reason = 'pinned federation read oracle failed; no output retained'
        events = [
            {'Test': name, 'Action': 'output', 'Output': reason + ': private-response'},
            {'Test': name + '/private-user', 'Action': 'output', 'Output': 'Global federation read/list observations differ private-token'},
            {'Test': name, 'Action': 'fail'},
        ]
        report = ci.evaluate(events, [name], 1)
        report.update(suite='svc/reads', auth_method='client-secret')
        output = io.StringIO()
        with tempfile.TemporaryDirectory() as directory:
            summary = Path(directory) / 'summary.md'
            with patch.dict(os.environ, {'GITHUB_STEP_SUMMARY': str(summary)}), contextlib.redirect_stdout(output):
                ci.print_report(report)
                ci.write_summary([report])
            published = json.dumps(report) + output.getvalue() + summary.read_text()
        self.assertIn(reason, report['failure_reasons'][name])
        self.assertIn(name + ': Global federation read/list observations differ; ' + reason, published)
        self.assertIn('Global federation read/list observations differ', published)
        self.assertNotIn('private-', published)

    def test_passing_parent_does_not_hide_skipped_child_in_output(self):
        report = ci.evaluate([
            {'Test': 'TestAccRead', 'Action': 'pass'},
            {'Test': 'TestAccRead/private-identifier', 'Action': 'skip'},
        ], ['TestAccRead'], 0)
        report.update(suite='svc/reads', auth_method='client-secret')
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            ci.print_report(report)
        self.assertEqual(report['outcome'], 'failed')
        self.assertIn('1 child tests skip', output.getvalue())
        self.assertNotIn('private-identifier', output.getvalue())

    def test_denial_suite_reports_the_verified_access_outcome(self):
        report = ci.evaluate([
            {'Test': 'TestAccPromptsCapabilityUnavailable', 'Action': 'output', 'Output': 'confirmed capability denial: HTTP 400, PolicyRP 40003; private-response'},
            {'Test': 'TestAccPromptsCapabilityUnavailable', 'Action': 'pass'},
        ], ['TestAccPromptsCapabilityUnavailable'], 0)
        report.update(suite='assignment_migration/tenant-access-outcomes', step='tenant-access-outcomes', auth_method='client-secret')
        with tempfile.TemporaryDirectory() as directory:
            summary = Path(directory) / 'summary.md'
            output = io.StringIO()
            with patch.dict(os.environ, {'GITHUB_STEP_SUMMARY': str(summary)}), contextlib.redirect_stdout(output):
                ci.print_report(report)
                ci.write_summary([report])
            self.assertIn('verified HTTP 400; PolicyRP 40003', output.getvalue())
            self.assertIn('Denial check', summary.read_text())
            self.assertIn('| pass | 400 | 40003 |', summary.read_text())
            self.assertNotIn('private-response', output.getvalue() + summary.read_text())

    def test_crud_pass_requires_both_oracle_comparisons(self):
        test = 'TestAccApplicationAccessPolicyCRUD'
        events = [{'Test': test, 'Action': 'pass'}]
        events.extend({'Test': test, 'Action': 'output', 'Output': marker} for marker in ci.PROOF_MARKERS)
        self.assertEqual(ci.evaluate(events, [test], 0, True)['outcome'], 'failed')
        events.extend({'Test': test, 'Action': 'output', 'Output': ci.ORACLE_MARKER} for _ in range(2))
        self.assertEqual(ci.evaluate(events, [test], 0, True)['outcome'], 'passed')

    def test_each_mutation_requires_its_own_checks_and_oracle_comparisons(self):
        names = ['TestAccPolicyOneCRUD', 'TestAccPolicyTwoCRUD']
        events = []
        for name in names:
            events.append({'Test': name, 'Action': 'pass'})
            events.extend({'Test': name, 'Action': 'output', 'Output': marker} for marker in ci.PROOF_MARKERS)
        events.extend({'Test': names[0], 'Action': 'output', 'Output': ci.ORACLE_MARKER} for _ in range(2))
        self.assertEqual(ci.evaluate(events, names, 0, True)['outcome'], 'failed')
        events.extend({'Test': names[1], 'Action': 'output', 'Output': ci.ORACLE_MARKER} for _ in range(2))
        self.assertEqual(ci.evaluate(events, names, 0, True)['outcome'], 'passed')
        events = [event for event in events if not (event['Test'] == names[1] and event.get('Output') == ci.PROOF_MARKERS[0])]
        self.assertEqual(ci.evaluate(events, names, 0, True)['outcome'], 'failed')

    def test_raw_test_output_and_dynamic_child_names_are_not_published(self):
        events = [
            {'Test': 'TestAccRead', 'Action': 'output', 'Output': 'private-token-and-tenant-data'},
            {'Test': 'TestAccRead/private-fixture-name', 'Action': 'pass'},
            {'Test': 'TestAccRead', 'Action': 'pass'},
        ]
        report = json.dumps(ci.evaluate(events, ['TestAccRead'], 0))
        self.assertNotIn('private-', report)
        self.assertIn('passed', report)

    def test_files_oracle_failure_retains_fixed_reason_and_stage(self):
        name = 'TestAccFilesPolicyCRUD'
        reason = 'pinned files policy projection unavailable'
        events = [
            {'Test': name, 'Action': 'output', 'Output': 'oracle failure stage: read private-response'},
            {'Test': name, 'Action': 'output', 'Output': reason + ' private-token'},
            {'Test': name, 'Action': 'fail'},
        ]
        report = ci.evaluate(events, [name], 1)
        self.assertEqual(report['failure_reasons'][name], ['oracle failure stage: read', reason])
        self.assertNotIn('private-', json.dumps(report))

    def test_assertion_catalog_excludes_format_arguments_and_dynamic_output(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'resource_test.go').write_text('''package resource
func TestAccRead(t *testing.T) {
 t.Fatalf("policy parity differs for %s: %v", privateID, privateResponse)
 t.Fatal("policy parity differs")
 t.Log("private-log-message")
}
''')
            reasons = ci.assertion_reasons(root)
            self.assertIn('policy parity differs for', reasons)
            self.assertNotIn('private-log-message', reasons)
            with patch.object(ci, 'assertion_reasons', return_value=reasons):
                report = ci.evaluate([
                    {'Test': 'TestAccRead', 'Action': 'output', 'Output': 'resource_test.go:3: policy parity differs for private-id: private-response'},
                    {'Test': 'TestAccRead', 'Action': 'fail'},
                ], ['TestAccRead'], 1)
            self.assertEqual(report['failure_reasons']['TestAccRead'], ['policy parity differs for'])
            self.assertNotIn('private-', json.dumps(report))

    def test_mutation_cannot_pass_without_a_new_cleaned_journal(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'msteams-acceptance-fixture'
            private.mkdir()
            test = 'TestAccApplicationAccessPolicyCRUD'
            (root / 'suites.json').write_text(json.dumps(registry({'id': 'crud', 'tests': [test], 'mutation': True, 'proof': 'owned-crud', 'journal_entries_per_test': 1})))

            def process(command, **kwargs):
                if command[0] == 'git':
                    return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                events = [{'Test': test, 'Action': 'pass'}]
                events.extend({'Test': test, 'Action': 'output', 'Output': marker} for marker in ci.PROOF_MARKERS + [ci.ORACLE_MARKER] * 2)
                for event in events:
                    kwargs['stdout'].write(json.dumps(event) + '\n')
                return subprocess.CompletedProcess(command, 0)

            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private)}), patch.object(ci.subprocess, 'run', side_effect=process):
                with contextlib.redirect_stdout(io.StringIO()):
                    outcome = ci.run(service_run(root))
            self.assertEqual(outcome, 1)
            self.assertEqual(json.loads((root / 'reports/svc--crud.json').read_text())['cleanup_journal_entries'], 0)

    def test_user_assignment_requires_clear_cleanup_and_three_comparisons(self):
        name = 'TestAccApplicationAccessPolicyUserAssignment'
        events = [{'Test': name, 'Action': 'pass'}]
        events += [{'Test': name, 'Action': 'output', 'Output': marker} for marker in ci.USER_ASSIGNMENT_MARKERS]
        events += [{'Test': name, 'Action': 'output', 'Output': ci.USER_ASSIGNMENT_ORACLE} for _ in range(2)]
        self.assertEqual(ci.evaluate(events, [name], 0, proof='user-assignment')['outcome'], 'failed')
        events.append({'Test': name, 'Action': 'output', 'Output': ci.USER_ASSIGNMENT_ORACLE})
        self.assertEqual(ci.evaluate(events, [name], 0, proof='user-assignment')['outcome'], 'passed')
        events = [event for event in events if event.get('Output') != ci.USER_ASSIGNMENT_MARKERS[1]]
        self.assertEqual(ci.evaluate(events, [name], 0, proof='user-assignment')['outcome'], 'failed')

    def test_user_fixture_secret_cannot_select_a_foreign_tenant_or_label(self):
        tenant = '00000000-0000-4000-8000-000000000001'
        fixture = {'tenant_id': tenant, 'user_id': '00000000-0000-4000-8000-000000000010',
                   'user_principal_name': 'go-sdk-msteams-acceptance@fixture.example',
                   'display_name': 'go-sdk-msteams acceptance user'}
        values = {'TENANT_ID': tenant, 'USER_FIXTURE_JSON': json.dumps(fixture)}
        self.assertEqual(ci.user_fixture(values), fixture)
        for change in [{'tenant_id': '00000000-0000-4000-8000-000000000002'},
                       {'user_id': 'private-user-id'}, {'user_principal_name': 'private-user@fixture.example'},
                       {'display_name': 'private-user'}, {'password': 'private-password'}]:
            with self.subTest(field=next(iter(change))):
                with self.assertRaises(ci.AcceptanceFailure) as failure:
                    ci.user_fixture(dict(values, USER_FIXTURE_JSON=json.dumps(dict(fixture, **change))))
                self.assertEqual(str(failure.exception), 'Invalid repository Actions secret: MSTEAMS_LAB_USER_FIXTURE_JSON')
                self.assertNotIn('private-', str(failure.exception))

    def test_cleaned_policy_without_assignment_restore_entry_cannot_pass(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'msteams-acceptance-fixture'
            (private / 'journals').mkdir(parents=True)
            name = 'TestAccApplicationAccessPolicyUserAssignment'
            (root / 'suites.json').write_text(json.dumps(registry({'id': 'assign', 'tests': [name],
                'mutation': True, 'proof': 'user-assignment', 'journal_entries_per_test': 2})))

            def process(command, **kwargs):
                if command[0] == 'git':
                    return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                events = [{'Test': name, 'Action': 'pass'}]
                events += [{'Test': name, 'Action': 'output', 'Output': marker}
                           for marker in ci.USER_ASSIGNMENT_MARKERS + [ci.USER_ASSIGNMENT_ORACLE] * 3]
                for event in events:
                    kwargs['stdout'].write(json.dumps(event) + '\n')
                (private / 'journals/only-policy.json').write_text(json.dumps({'entries': [{'state': 'cleaned'}]}))
                return subprocess.CompletedProcess(command, 0)

            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private)}), patch.object(ci.subprocess, 'run', side_effect=process):
                with contextlib.redirect_stdout(io.StringIO()):
                    result = ci.run(service_run(root))
            report = json.loads((root / 'reports/svc--assign.json').read_text())
            self.assertEqual(result, 1)
            self.assertEqual(report['cleanup_journal_entries_cleaned'], 1)
            self.assertEqual(report['expected_cleanup_journal_entries'], 2)

    def test_group_assignment_requires_every_phase_and_six_comparisons(self):
        name = 'TestAccApplicationAccessPolicyGroupAssignment'
        events = [{'Test': name, 'Action': 'pass'}]
        events += [{'Test': name, 'Action': 'output', 'Output': marker} for marker in ci.GROUP_ASSIGNMENT_MARKERS]
        events += [{'Test': name, 'Action': 'output', 'Output': ci.GROUP_ASSIGNMENT_ORACLE} for _ in range(5)]
        self.assertEqual(ci.evaluate(events, [name], 0, proof='group-assignment')['outcome'], 'failed')
        events.append({'Test': name, 'Action': 'output', 'Output': ci.GROUP_ASSIGNMENT_ORACLE})
        self.assertEqual(ci.evaluate(events, [name], 0, proof='group-assignment')['outcome'], 'passed')
        for marker in ci.GROUP_ASSIGNMENT_MARKERS:
            with self.subTest(marker=marker):
                incomplete = [event for event in events if event.get('Output') != marker]
                self.assertEqual(ci.evaluate(incomplete, [name], 0, proof='group-assignment')['outcome'], 'failed')

    def test_template_variants_each_require_crud_settings_and_five_comparisons(self):
        name = 'TestAccTeamTemplateCRUD'
        children = {name: ['expanded', 'json-body']}
        events = [{'Test': name, 'Action': 'pass'}]
        for child in children[name]:
            events.append({'Test': name + '/' + child, 'Action': 'pass'})
            events += [{'Test': name + '/' + child, 'Action': 'output', 'Output': marker}
                       for marker in ci.TEMPLATE_MARKERS + [ci.TEMPLATE_ORACLE] * 5]
        self.assertEqual(ci.evaluate(events, [name], 0, proof='template-crud', expected_children=children)['outcome'], 'passed')
        for removed in [
            lambda event: event['Test'].endswith('/json-body') and event['Action'] == 'pass',
            lambda event: event['Test'].endswith('/json-body') and event.get('Output') == ci.TEMPLATE_MARKERS[2],
            lambda event: event['Test'].endswith('/expanded') and event.get('Output') == 'template non-default boolean settings/read-back: passed',
            lambda event: event['Test'].endswith('/json-body') and event.get('Output') == 'template explicit false settings/read-back: passed',
            lambda event: event['Test'].endswith('/json-body') and event.get('Output') == ci.TEMPLATE_ORACLE,
        ]:
            incomplete = [event for event in events if not removed(event)]
            self.assertEqual(ci.evaluate(incomplete, [name], 0, proof='template-crud', expected_children=children)['outcome'], 'failed')
        skipped = [dict(event, Action='skip') if event['Test'].endswith('/json-body') and event['Action'] == 'pass' else event for event in events]
        self.assertEqual(ci.evaluate(skipped, [name], 0, proof='template-crud', expected_children=children)['outcome'], 'failed')

    def test_template_legacy_two_comparisons_cannot_qualify_empty_description(self):
        name = 'TestAccTeamTemplateCRUD'
        children = {name: ['expanded', 'json-body']}
        events = [{'Test': name, 'Action': 'pass'}]
        for child in children[name]:
            events.append({'Test': name + '/' + child, 'Action': 'pass'})
            events += [{'Test': name + '/' + child, 'Action': 'output', 'Output': marker}
                       for marker in ci.TEMPLATE_MARKERS + [ci.TEMPLATE_ORACLE] * 2]
        self.assertEqual(ci.evaluate(events, [name], 0, proof='template-crud', expected_children=children)['outcome'], 'failed')

    def test_template_previous_three_comparisons_cannot_qualify_boolean_settings(self):
        name = 'TestAccTeamTemplateCRUD'
        children = {name: ['expanded', 'json-body']}
        events = [{'Test': name, 'Action': 'pass'}]
        for child in children[name]:
            events.append({'Test': name + '/' + child, 'Action': 'pass'})
            events += [{'Test': name + '/' + child, 'Action': 'output', 'Output': marker}
                       for marker in ci.TEMPLATE_MARKERS + [ci.TEMPLATE_ORACLE] * 3]
        self.assertEqual(ci.evaluate(events, [name], 0, proof='template-crud', expected_children=children)['outcome'], 'failed')

    def test_targeting_read_requires_nonempty_global_and_pinned_comparison(self):
        name = 'TestAccTargetingPolicyReadOnly'
        markers, oracle, _ = ci.PROOFS['targeting-policy-read']
        events = [{'Test': name, 'Action': 'pass'}]
        self.assertEqual(ci.evaluate(events, [name], 0, proof='targeting-policy-read')['outcome'], 'failed')
        events += [{'Test': name, 'Action': 'output', 'Output': marker} for marker in markers]
        self.assertEqual(ci.evaluate(events, [name], 0, proof='targeting-policy-read')['outcome'], 'failed')
        events.append({'Test': name, 'Action': 'output', 'Output': oracle})
        self.assertEqual(ci.evaluate(events, [name], 0, proof='targeting-policy-read')['outcome'], 'passed')

    def test_private_migration_requires_native_read_and_both_auth_parity_checks(self):
        name = 'TestAccPrivateChannelMigrationReadOnly'
        events = [{'Test': name, 'Action': 'pass'}]
        self.assertEqual(ci.evaluate(events, [name], 0, proof='private-migration-read')['outcome'], 'failed')
        events.append({'Test': name, 'Action': 'output', 'Output': 'private migration bound-tenant status read: passed'})
        self.assertEqual(ci.evaluate(events, [name], 0, proof='private-migration-read')['outcome'], 'passed')
        name = 'TestAccPrivateChannelMigrationAuthentication'
        markers, oracle, _ = ci.PROOFS['private-migration-auth']
        events = [{'Test': name, 'Action': 'pass'}] + [
            {'Test': name, 'Action': 'output', 'Output': marker} for marker in markers]
        for count in range(3):
            report = ci.evaluate(events, [name], 0, proof='private-migration-auth')
            self.assertEqual(report['outcome'], 'passed' if count == 2 else 'failed')
            events.append({'Test': name, 'Action': 'output', 'Output': oracle})

    def test_auth_step_package_override_stays_inside_integration_scope(self):
        value = ci.load_registry()
        units = ci.registry_steps(value, auth=True)
        migration = next(unit for unit in units if unit['id'] == 'private-migration-backend')
        self.assertEqual(migration['package'], './tests/integration/lab/private_channel_migration')
        self.assertFalse(ci.is_write(migration))
        self.assertEqual(migration['partition'], 'auth')
        ci.validate_registry(value)
        for package in ['/tmp', '../tests/integration/auth', './msteams/auth', './tests/integration/missing']:
            migration_step = value['auth']['steps'][-1]
            migration_step['package'] = package
            with self.subTest(package=package), self.assertRaises(ci.AcceptanceFailure):
                ci.validate_registry(value)

    def test_group_fixture_secret_is_bound_to_the_dedicated_empty_security_group(self):
        tenant = '00000000-0000-4000-8000-000000000001'
        fixture = {'tenant_id': tenant, 'group_id': '00000000-0000-4000-8000-000000000020',
                   'display_name': 'go-sdk-msteams acceptance policy group',
                   'mail_nickname': 'go-sdk-msteams-acceptance-policy', 'security_enabled': True,
                   'mail_enabled': False, 'role_assignable': False, 'empty_membership_verified': True}
        values = {'TENANT_ID': tenant, 'GROUP_FIXTURE_JSON': json.dumps(fixture)}
        self.assertEqual(ci.group_fixture(values), fixture)
        for change in [{'tenant_id': '00000000-0000-4000-8000-000000000002'},
                       {'group_id': 'private-group'}, {'display_name': 'private-group'},
                       {'mail_nickname': 'private-group'}, {'security_enabled': False},
                       {'mail_enabled': True}, {'role_assignable': True},
                       {'empty_membership_verified': False}, {'role_assignable': 0},
                       {'password': 'private-password'}]:
            with self.subTest(field=next(iter(change))):
                with self.assertRaises(ci.AcceptanceFailure) as failure:
                    ci.group_fixture(dict(values, GROUP_FIXTURE_JSON=json.dumps(dict(fixture, **change))))
                self.assertEqual(str(failure.exception), 'Invalid repository Actions secret: MSTEAMS_LAB_GROUP_FIXTURE_JSON')

    def test_aggregate_requires_one_auth_report_and_client_secret_service_reports(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'suites.json').write_text(json.dumps(registry({'id': 'reads', 'tests': ['TestAccFixture']},
                                                                  {'id': 'crud', 'tests': ['TestAccWrite'], 'mutation': True,
                                                                   'proof': 'owned-crud', 'journal_entries_per_test': 1})))
            reports = root / 'reports'
            reports.mkdir()

            def write(name, suite, mode, test):
                (reports / (name + '.json')).write_text(json.dumps({
                    'suite': suite, 'auth_method': mode, 'outcome': 'passed', 'tests': [{'name': test, 'outcome': 'pass'}]}))

            write('auth--authentication', 'auth/authentication', 'all', 'TestAccAuth')
            write('svc--reads', 'svc/reads', 'client-secret', 'TestAccFixture')
            write('svc--crud', 'svc/crud', 'client-secret', 'TestAccWrite')
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {}, clear=True), contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(ci.summarize(argparse.Namespace(report_directory=reports)), 0)
                # A service report from certificate auth is unexpected, not extra evidence.
                write('svc--reads-certificate', 'svc/reads', 'certificate', 'TestAccFixture')
                self.assertEqual(ci.summarize(argparse.Namespace(report_directory=reports)), 1)
                (reports / 'svc--reads-certificate.json').unlink()
                (reports / 'auth--authentication.json').unlink()
                self.assertEqual(ci.summarize(argparse.Namespace(report_directory=reports)), 1)
                write('auth--authentication', 'auth/authentication', 'all', 'TestAccAuth')
                (reports / 'svc--crud.json').unlink()
                self.assertEqual(ci.summarize(argparse.Namespace(report_directory=reports)), 1)
                # A dispatch that reruns selected services expects only their reports.
                with patch.dict(os.environ, {'MSTEAMS_ACC_SERVICES': 'svc'}):
                    self.assertEqual(ci.summarize(argparse.Namespace(report_directory=reports)), 1)
                write('svc--crud', 'svc/crud', 'client-secret', 'TestAccWrite')
                (reports / 'duplicate.json').write_text((reports / 'svc--reads.json').read_text())
                self.assertEqual(ci.summarize(argparse.Namespace(report_directory=reports)), 1)

    def test_summary_requires_backend_auth_only_for_its_selected_resource(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = registry({'id': 'reads', 'tests': ['TestAccRead']})
            value['auth']['steps'].append({'id': 'backend', 'when_service': 'svc', 'tests': ['TestAccBackend']})
            (root / 'suites.json').write_text(json.dumps(value))
            reports = root / 'reports'
            reports.mkdir()
            def write(file, suite, mode, name):
                (reports / file).write_text(json.dumps({'suite': suite, 'auth_method': mode,
                    'outcome': 'passed', 'tests': [{'name': name, 'outcome': 'pass'}]}))
            write('auth.json', 'auth/authentication', 'all', 'TestAccAuth')
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'MSTEAMS_ACC_PLANNED_SERVICES': '[]'}, clear=True), contextlib.redirect_stdout(io.StringIO()):
                args = argparse.Namespace(report_directory=reports)
                self.assertEqual(ci.summarize(args), 0)
                write('backend.json', 'auth/backend', 'all', 'TestAccBackend')
                self.assertEqual(ci.summarize(args), 1)
                os.environ['MSTEAMS_ACC_PLANNED_SERVICES'] = '["svc"]'
                write('service.json', 'svc/reads', 'client-secret', 'TestAccRead')
                self.assertEqual(ci.summarize(args), 0)
                (reports / 'backend.json').unlink()
                self.assertEqual(ci.summarize(args), 1)

    def test_service_steps_run_in_order_and_only_mutating_steps_enable_mutations(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'msteams-acceptance-fixture'
            (private / 'journals').mkdir(parents=True)
            (root / 'suites.json').write_text(json.dumps(registry(
                {'id': 'reads', 'tests': ['TestAccRead']},
                {'id': 'crud', 'tests': ['TestAccWrite'], 'mutation': True, 'proof': 'owned-crud', 'journal_entries_per_test': 1})))
            invoked = []

            def process(command, **kwargs):
                if command[0] == 'git':
                    return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                name = command[command.index('-run') + 1][2:-2]
                invoked.append((name, kwargs['env']['MSTEAMS_LAB_MUTATIONS'], kwargs['env']['MSTEAMS_LAB_AUTH_METHOD']))
                kwargs['stdout'].write(json.dumps({'Test': name, 'Action': 'pass'}) + '\n')
                return subprocess.CompletedProcess(command, 0)

            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private)}, clear=True), patch.object(ci.subprocess, 'run', side_effect=process):
                with contextlib.redirect_stdout(io.StringIO()):
                    ci.run(service_run(root))
                    self.assertEqual(invoked, [('TestAccRead', '0', 'client-secret'), ('TestAccWrite', '1', 'client-secret')])
                    invoked.clear()
                    self.assertEqual(ci.run(argparse.Namespace(auth=False, service='svc', step=['reads'], report_directory=root / 'only-reads')), 0)
            self.assertEqual(invoked, [('TestAccRead', '0', 'client-secret')])
            self.assertFalse((root / 'only-reads/svc--crud.json').exists())

    def test_failed_step_blocks_later_mutations_of_the_service(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'msteams-acceptance-fixture'
            (private / 'journals').mkdir(parents=True)
            (root / 'suites.json').write_text(json.dumps(registry(
                {'id': 'reads', 'tests': ['TestAccRead']},
                {'id': 'crud', 'tests': ['TestAccWrite'], 'mutation': True, 'proof': 'owned-crud', 'journal_entries_per_test': 1})))
            invoked = []

            def process(command, **kwargs):
                if command[0] == 'git':
                    return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                invoked.append(command)
                kwargs['stdout'].write(json.dumps({'Test': 'TestAccRead', 'Action': 'fail'}) + '\n')
                return subprocess.CompletedProcess(command, 1)

            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private)}, clear=True), patch.object(ci.subprocess, 'run', side_effect=process):
                with contextlib.redirect_stdout(io.StringIO()):
                    self.assertEqual(ci.run(service_run(root)), 1)
            self.assertEqual(len(invoked), 1)
            report = json.loads((root / 'reports/svc--crud.json').read_text())
            self.assertEqual(report['outcome'], 'failed')
            self.assertTrue(report['blocked_by_earlier_step'])
            self.assertEqual(report['tests'], [{'name': 'TestAccWrite', 'outcome': 'not-run'}])

    def test_service_partitions_refuse_certificate_authentication(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'suites.json').write_text(json.dumps(registry({'id': 'reads', 'tests': ['TestAccRead']})))
            environment = {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(root), 'MSTEAMS_LAB_AUTH_METHOD': 'certificate'}
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, environment, clear=True), patch.object(ci.subprocess, 'run', return_value=subprocess.CompletedProcess([], 0, stdout='a' * 40 + '\n')) as process:
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.run(service_run(root))
            self.assertEqual([call.args[0][0] for call in process.call_args_list], ['git'])

    def test_backend_workflow_is_conditional_and_does_not_gate_service_jobs(self):
        workflow = (ci.ROOT / '.github/workflows/tenant-acceptance.yml').read_text()
        jobs = dict(re.findall(r'^  ([a-z-]+):\n(.*?)(?=^  [a-z-]+:|\Z)', workflow, re.M | re.S))
        registry = ci.load_registry()
        backend = next(step for step in registry['auth']['steps'] if step.get('when_service'))
        self.assertIn('ACCEPTANCE_TARGET: --auth --step authentication', jobs['auth'])
        self.assertIn('ACCEPTANCE_TARGET: --auth --step ' + backend['id'], jobs['auth-backends'])
        self.assertIn("if: contains(fromJSON(needs.plan.outputs.services), '" + backend['when_service'] + "')", jobs['auth-backends'])
        self.assertIn('MSTEAMS_LAB_AUTH_METHOD: all', jobs['auth-backends'])
        self.assertIn('steps: *partition-steps', jobs['auth-backends'])
        for service in ['services', 'services-locked']:
            dependencies = re.search(r'^    needs: \[(.*?)\]$', jobs[service], re.M).group(1).split(', ')
            self.assertIn('auth', dependencies)
            self.assertNotIn('auth-backends', dependencies)
            self.assertIn('MSTEAMS_LAB_AUTH_METHOD: client-secret', jobs[service])
        self.assertIn('needs: [plan, auth, auth-backends, auth-voicemail, voicemail-certificate-write, services, services-locked]', jobs['result'])
        self.assertIn('${{ needs.auth-backends.result }}', jobs['result'])
        self.assertIn('ACCEPTANCE_TARGET: --auth --step voicemail-set-readonly', jobs['auth-voicemail'])
        self.assertIn("if: contains(fromJSON(needs.plan.outputs.services), 'online_voicemail_validation_configuration')", jobs['auth-voicemail'])
        self.assertIn('MSTEAMS_LAB_AUTH_METHOD: all', jobs['auth-voicemail'])
        self.assertIn('${{ needs.auth-voicemail.result }}', jobs['result'])

    def test_auth_backend_selection_preserves_base_auth_and_exact_explicit_steps(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = registry({'id': 'reads', 'tests': ['TestAccRead']})
            value['auth']['steps'].append({'id': 'backend', 'package': './tests/integration/lab/backend',
                'when_service': 'svc', 'tests': ['TestAccBackend']})
            (root / 'suites.json').write_text(json.dumps(value))
            invoked = []

            def process(command, **kwargs):
                if command[0] == 'git':
                    return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                name = command[command.index('-run') + 1][2:-2]
                invoked.append((name, command[-1], kwargs['env']['MSTEAMS_LAB_MUTATIONS']))
                kwargs['stdout'].write(json.dumps({'Test': name, 'Action': 'pass'}) + '\n')
                return subprocess.CompletedProcess(command, 0)

            environment = {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(root), 'MSTEAMS_LAB_AUTH_METHOD': 'all'}
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, environment, clear=True), patch.object(ci.subprocess, 'run', side_effect=process), contextlib.redirect_stdout(io.StringIO()):
                for planned, expected in [('[]', ['TestAccAuth']), ('["svc"]', ['TestAccAuth', 'TestAccBackend'])]:
                    os.environ['MSTEAMS_ACC_PLANNED_SERVICES'] = planned
                    invoked.clear()
                    args = argparse.Namespace(auth=True, service=None, step=None, report_directory=root / 'reports')
                    self.assertEqual(ci.run(args), 0)
                    self.assertEqual([name for name, _, _ in invoked], expected)
                    self.assertTrue(all(mutation == '0' for _, _, mutation in invoked))
                os.environ['MSTEAMS_ACC_PLANNED_SERVICES'] = '[]'
                args.step = ['backend']
                invoked.clear()
                self.assertEqual(ci.run(args), 0)
                self.assertEqual(invoked, [('TestAccBackend', './tests/integration/lab/backend', '0')])
                args.step = ['backend --unsafe']
                with self.assertRaises(ValueError):
                    ci.run(args)
                os.environ['MSTEAMS_ACC_PLANNED_SERVICES'] = '["unknown"]'
                args.step = None
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.run(args)

    def test_auth_partition_loads_every_credential_kind(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'suites.json').write_text(json.dumps(registry({'id': 'reads', 'tests': ['TestAccRead']})))
            invoked = []

            def process(command, **kwargs):
                if command[0] == 'git':
                    return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                invoked.append((command[-1], kwargs['env']['MSTEAMS_LAB_AUTH_METHOD']))
                kwargs['stdout'].write(json.dumps({'Test': 'TestAccAuth', 'Action': 'pass'}) + '\n')
                return subprocess.CompletedProcess(command, 0)

            for mode in ['certificate', 'client-secret']:
                environment = {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(root), 'MSTEAMS_LAB_AUTH_METHOD': mode}
                with self.subTest(mode=mode), patch.object(ci, 'HERE', root), patch.dict(os.environ, environment, clear=True), patch.object(ci.subprocess, 'run', side_effect=process):
                    with self.assertRaises(ci.AcceptanceFailure):
                        ci.run(argparse.Namespace(auth=True, service=None, step=None, report_directory=root / 'reports'))
            environment = {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(root), 'MSTEAMS_LAB_AUTH_METHOD': 'all'}
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, environment, clear=True), patch.object(ci.subprocess, 'run', side_effect=process):
                with contextlib.redirect_stdout(io.StringIO()):
                    self.assertEqual(ci.run(argparse.Namespace(auth=True, service=None, step=None, report_directory=root / 'reports')), 0)
            self.assertEqual(invoked, [('./auth', 'all')])
            report = json.loads((root / 'reports/auth--authentication.json').read_text())
            self.assertEqual((report['suite'], report['partition'], report['auth_method']), ('auth/authentication', 'auth', 'all'))

    def test_naming_guard_distinguishes_test_account_from_test_acc(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            source = root / 'example_test.go'
            source.write_text('package example\nfunc TestUnitRead() {}\nfunc TestAccRead() {}\nfunc TestMain() {}\n')
            self.assertEqual(ci.check_names(root), {'unit': 1, 'acceptance': 1})
            source.write_text('package example\nfunc TestAccountRead() {}\n')
            with self.assertRaises(ValueError):
                ci.check_names(root)

    def test_plan_locks_services_with_serialized_reads_or_mutations(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            output = root / 'github-output'
            fixture = {'auth': registry()['auth'], 'services': {
                'platform': {'package': './tests/integration/lab/platform', 'steps': [{'id': 'reads', 'tests': ['TestAccOrdinaryRead']}]},
                'teams_messaging_configuration': {'package': './tests/integration/lab/teams_messaging_configuration',
                                                  'steps': [{'id': 'global-reads', 'serial': True, 'tests': ['TestAccSingletonRead']}]},
                'teams_call_hold_policy': {'package': './tests/integration/lab/teams_call_hold_policy', 'steps': [
                    {'id': 'reads', 'tests': ['TestAccCallHoldRead']},
                    {'id': 'crud', 'mutation': True, 'proof': 'owned-crud', 'journal_entries_per_test': 1, 'tests': ['TestAccCallHoldWrite']}]}}}
            (root / 'suites.json').write_text(json.dumps(fixture))
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'GITHUB_OUTPUT': str(output)}, clear=True), contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(ci.plan(argparse.Namespace()), 0)
                lines = dict(line.split('=', 1) for line in output.read_text().splitlines())
                self.assertNotIn('auth', lines)
                self.assertEqual(json.loads(lines['services_unlocked']), ['platform'])
                self.assertEqual(json.loads(lines['services_locked']), ['teams_messaging_configuration', 'teams_call_hold_policy'])
                output.write_text('')
                with patch.dict(os.environ, {'MSTEAMS_ACC_SERVICES': 'teams_call_hold_policy'}):
                    ci.plan(argparse.Namespace())
                lines = dict(line.split('=', 1) for line in output.read_text().splitlines())
                self.assertEqual((json.loads(lines['services_unlocked']), json.loads(lines['services_locked'])), ([], ['teams_call_hold_policy']))
                with patch.dict(os.environ, {'MSTEAMS_ACC_SERVICES': 'teams_unknown'}), self.assertRaises(ci.AcceptanceFailure):
                    ci.plan(argparse.Namespace())

    def test_pull_requests_plan_only_the_services_they_touch(self):
        lab = './tests/integration/lab/'
        fixture = {'auth': registry()['auth'], 'services': {
            'platform': {'package': lab + 'platform', 'steps': [{'id': 'reads', 'tests': ['TestAccRead']}]},
            'schedules': {'package': lab + 'schedules', 'steps': [{'id': 'reads', 'tests': ['TestAccSchedule']}]},
            'region': {'package': lab + 'region', 'steps': [{'id': 'reads', 'tests': ['TestAccRegion']}]}}}
        base = json.loads(json.dumps(fixture))
        changed = lambda *files, base=base, references=None: ci.changed_services(fixture, list(files), base, references)
        self.assertEqual(changed('docs/x.md', 'tools/acceptance/ci.py', 'docs/guides/testing.md',
                                 'msteams/teams_admin_api/services.go', 'tests/integration/lab/recovery/recovery_test.go',
                                 'msteams/auth/scoped_test.go', '.github/workflows/tenant-acceptance.yml'), [])
        self.assertEqual(changed('tests/integration/lab/schedules/schedules_test.go'), ['schedules'])
        self.assertEqual(changed('msteams/teams_admin_api/region/service.go'), ['region'])
        self.assertEqual(changed('msteams/teams_admin_api/region_extra/service.go'), [])
        self.assertEqual(changed('tests/integration/lab/oracle/read-schedule.ps1', references={'schedules': ['read-schedule.ps1']}), ['schedules'])
        edited = json.loads(json.dumps(fixture))
        edited['services']['platform']['steps'][0]['tests'].append('TestAccOther')
        self.assertEqual(ci.changed_services(fixture, ['tools/acceptance/suites.json'], edited), ['platform'])
        self.assertEqual(ci.changed_services(fixture, ['tools/acceptance/suites.json'], {}), ['platform', 'schedules', 'region'])
        for shared in ['go.mod', 'internal/policyrp/resource.go', 'tests/integration/lab/internal/labkit/fixtures.go',
                       'msteams/client.go', 'msteams/client/request.go', 'msteams/teams_admin_api/batch.go',
                       'msteams/teams_admin_api/internal/configapi/client.go', 'msteams/teams_admin_api/policy/service.go',
                       'tests/integration/auth/helpers.go']:
            self.assertEqual(changed(shared), ['platform', 'schedules', 'region'], shared)
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            output = root / 'github-output'
            (root / 'suites.json').write_text(json.dumps(fixture))
            env = {'GITHUB_OUTPUT': str(output), 'MSTEAMS_ACC_DIFF_BASE': 'HEAD^1'}
            with patch.object(ci, 'HERE', root), patch.object(ci, 'pull_request_services', return_value=['region']) as diff, \
                    patch.dict(os.environ, env, clear=True), contextlib.redirect_stdout(io.StringIO()):
                ci.plan(argparse.Namespace())
                lines = dict(line.split('=', 1) for line in output.read_text().splitlines())
                self.assertEqual((json.loads(lines['services']), json.loads(lines['services_unlocked'])), (['region'], ['region']))
                diff.assert_called_once_with(fixture, 'HEAD^1')
                output.write_text('')
                # A dispatch selection overrides the changed-file plan.
                with patch.dict(os.environ, {'MSTEAMS_ACC_SERVICES': 'platform'}):
                    ci.plan(argparse.Namespace())
                self.assertEqual(json.loads(dict(line.split('=', 1) for line in output.read_text().splitlines())['services']), ['platform'])
                # The result job summarizes exactly the planned services, even none.
                with patch.dict(os.environ, {'MSTEAMS_ACC_PLANNED_SERVICES': '[]'}):
                    self.assertEqual(ci.selected_services(fixture), [])
                with patch.dict(os.environ, {'MSTEAMS_ACC_PLANNED_SERVICES': '["schedules"]'}):
                    self.assertEqual(ci.selected_services(fixture), ['schedules'])
                with patch.dict(os.environ, {'MSTEAMS_ACC_PLANNED_SERVICES': '["nope"]'}), self.assertRaises(ci.AcceptanceFailure):
                    ci.selected_services(fixture)

    def test_registry_rejects_unordered_unknown_or_unchecked_partitions(self):
        base = registry({'id': 'reads', 'tests': ['TestAccRead']}, service='platform', package='./tests/integration/lab/platform')
        ci.validate_registry(base)
        crud = {'id': 'crud', 'tests': ['TestAccWrite'], 'mutation': True, 'proof': 'owned-crud', 'journal_entries_per_test': 1}
        for change in [
            lambda r: r['services'].update(teams_unknown_service=r['services'].pop('platform')),
            lambda r: r['services']['platform'].update(package='./tests/integration/lab'),
            lambda r: r['services']['platform'].update(package='./tests/integration/lab/graph'),
            lambda r: r['services']['platform']['steps'].insert(0, crud),
            lambda r: r['services']['platform']['steps'].append(dict(crud, proof='unknown')),
            lambda r: r['services']['platform']['steps'].append(dict(crud, id='reads')),
            lambda r: r['auth'].update(steps=[]),
            lambda r: r['auth']['steps'][0].update(mutation=True),
        ]:
            broken = json.loads(json.dumps(base))
            change(broken)
            with self.subTest(registry=broken), self.assertRaises(ci.AcceptanceFailure):
                ci.validate_registry(broken)

    def test_serialized_reads_never_enable_mutations(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'msteams-acceptance-fixture'
            (private / 'journals').mkdir(parents=True)
            (root / 'suites.json').write_text(json.dumps(registry({'id': 'global-reads', 'serial': True, 'tests': ['TestAccSingletonRead']})))
            invoked = []

            def process(command, **kwargs):
                if command[0] == 'git':
                    return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                invoked.append(kwargs['env']['MSTEAMS_LAB_MUTATIONS'])
                kwargs['stdout'].write(json.dumps({'Test': 'TestAccSingletonRead', 'Action': 'pass'}) + '\n')
                return subprocess.CompletedProcess(command, 0)

            with patch.object(ci, 'HERE', root), patch.dict(os.environ, {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private)}, clear=True), patch.object(ci.subprocess, 'run', side_effect=process):
                with contextlib.redirect_stdout(io.StringIO()):
                    self.assertEqual(ci.run(service_run(root)), 0)
            self.assertEqual(invoked, ['0'])
            self.assertEqual(json.loads((root / 'reports/svc--global-reads.json').read_text())['phase'], 'writes')

    def test_prepare_requires_certificate_material_only_for_certificate_auth(self):
        for mode, required in [('all', True), ('certificate', True), ('client-secret', False)]:
            with self.subTest(mode=mode), patch.dict(os.environ, {'MSTEAMS_LAB_AUTH_METHOD': mode}, clear=True):
                with self.assertRaises(ci.AcceptanceFailure) as failure:
                    ci.prepare(argparse.Namespace(metadata=None, archive=None))
                self.assertEqual('MSTEAMS_LAB_CERTIFICATE_PEM' in str(failure.exception), required)
                self.assertEqual('MSTEAMS_LAB_PRIVATE_KEY_PEM' in str(failure.exception), required)

    def test_configuration_update_requires_restoration_and_three_comparisons(self):
        name = 'TestAccMessagingConfigurationUpdateRestore'
        markers, oracle, count = ci.PROOFS['configuration-update']
        events = [{'Test': name, 'Action': 'output', 'Output': marker} for marker in markers + [oracle] * count]
        events.append({'Test': name, 'Action': 'pass'})
        self.assertEqual(ci.evaluate(events, [name], 0, proof='configuration-update')['outcome'], 'passed')
        for omitted in markers:
            incomplete = [event for event in events if event.get('Output') != omitted]
            self.assertEqual(ci.evaluate(incomplete, [name], 0, proof='configuration-update')['outcome'], 'failed')
        events.remove(next(event for event in events if event.get('Output') == oracle))
        self.assertEqual(ci.evaluate(events, [name], 0, proof='configuration-update')['outcome'], 'failed')

    def test_finalization_encrypts_only_journals_before_removing_private_data(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'msteams-acceptance-fixture'
            (private / 'journals').mkdir(parents=True)
            (private / 'identity.json').write_text('private-credential')
            (private / 'run.jsonl').write_text('private-test-output')
            (private / 'journals/fixture.json').write_text(json.dumps({'entries': [{'state': 'applied', 'fixture': 'owned-fixture'}]}))
            archived = []

            def encrypt(command, **kwargs):
                with tarfile.open(fileobj=io.BytesIO(kwargs['input'])) as archive:
                    archived.extend(archive.getnames())
                    self.assertNotIn(b'private-credential', kwargs['input'])
                    self.assertNotIn(b'private-test-output', kwargs['input'])
                Path(command[command.index('-out') + 1]).write_bytes(b'encrypted-recovery')
                return subprocess.CompletedProcess(command, 0)

            with patch.dict(os.environ, {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private), 'RUNNER_TEMP': str(root)}), patch.object(ci.subprocess, 'run', side_effect=encrypt):
                with contextlib.redirect_stdout(io.StringIO()):
                    outcome = ci.finalize(argparse.Namespace(report_directory=root / 'reports'))
            self.assertEqual(outcome, 1)
            self.assertFalse(private.exists())
            self.assertEqual(archived, ['fixture.json'])
            self.assertEqual(json.loads((root / 'reports/cleanup.json').read_text())['unresolved_entries'], 1)

    def test_failed_encryption_retains_private_recovery_files(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'msteams-acceptance-fixture'
            private.mkdir()
            with patch.dict(os.environ, {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private), 'RUNNER_TEMP': str(root)}), patch.object(ci.subprocess, 'run', return_value=subprocess.CompletedProcess([], 1)):
                with self.assertRaises(ValueError):
                    ci.finalize(argparse.Namespace(report_directory=root / 'reports'))
            self.assertTrue(private.exists())


    def test_populated_template_denial_needs_parity_and_cleanup(self):
        name = 'TestAccMeetingTemplatePermissionPopulatedAccess'
        markers, oracle, count = ci.PROOFS['populated-template-access']
        events = [{'Test': name, 'Action': 'output', 'Output': marker} for marker in markers + [oracle]]
        events.append({'Test': name, 'Action': 'pass'})
        self.assertEqual(ci.evaluate(events, [name], 0, proof='populated-template-access')['outcome'], 'passed')
        self.assertEqual(count, 1)
        for omitted in markers + [oracle]:
            incomplete = [event for event in events if event.get('Output') != omitted]
            self.assertEqual(ci.evaluate(incomplete, [name], 0, proof='populated-template-access')['outcome'], 'failed')

    def test_notification_crud_requires_the_null_read_and_three_comparisons(self):
        name = 'TestAccNotificationAndFeedsPolicyCRUD'
        markers, oracle, count = ci.PROOFS['owned-notification-crud']
        events = [{'Test': name, 'Action': 'output', 'Output': marker} for marker in markers + [oracle] * count]
        events.append({'Test': name, 'Action': 'pass'})
        self.assertEqual(ci.evaluate(events, [name], 0, proof='owned-notification-crud')['outcome'], 'passed')
        self.assertEqual(count, 3)
        incomplete = [event for event in events if event.get('Output') != 'notification explicit-null update/read-back: passed']
        self.assertEqual(ci.evaluate(incomplete, [name], 0, proof='owned-notification-crud')['outcome'], 'failed')
        events.remove(next(event for event in events if event.get('Output') == oracle))
        self.assertEqual(ci.evaluate(events, [name], 0, proof='owned-notification-crud')['outcome'], 'failed')



class ExtFixtureExportGuardTests(unittest.TestCase):
    def fixture(self, root, name='integration_generic_get.json'):
        path = root / 'msteams/teams_admin_api/configuration_diagnostics/testdata' / name
        path.parent.mkdir(parents=True, exist_ok=True)
        return path

    def test_exports_only_changed_allowlisted_sanitized_files(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory).resolve()
            existing = self.fixture(root, 'existing.json')
            existing.write_text('{}')
            before = ci.ext_fixture_state(root)
            current = self.fixture(root)
            current.write_text('{"Identity":"Tag:fixture-policy","Enabled":false,"Items":[],"Future":null}')
            receipt = self.fixture(root, 'integration_create_201.body')
            receipt.write_bytes(b'')
            private = root / 'private/journals'
            private.mkdir(parents=True)
            (private / 'owned.json').write_text('{"secret":"private-journal"}')
            reports = root / 'reports'
            ci.capture_ext_fixtures(root, reports, before, 'a' * 40)
            manifest = json.loads((reports / 'response-fixtures.json').read_text())
            self.assertEqual(manifest['revision'], 'a' * 40)
            self.assertEqual(len(manifest['files']), 2)
            for entry in manifest['files']:
                payload = (reports / entry['artifact']).read_bytes()
                self.assertEqual(entry['sha256'], ci.hashlib.sha256(payload).hexdigest())
            self.assertEqual(len(list((reports / 'response-fixtures').rglob('*.*'))), 2)
            self.assertNotIn('private-journal', ''.join(p.read_text() for p in reports.rglob('*') if p.is_file()))

    def test_rejects_unexpected_outputs_and_nonempty_raw_receipts(self):
        for name, body in [('recovery.json', b'{}'), ('integration_create_201.body', b'private-body'), ('integration_generic_get.txt', b'{}')]:
            with self.subTest(name=name), tempfile.TemporaryDirectory() as directory:
                root = Path(directory).resolve()
                self.fixture(root, name).write_bytes(body)
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.capture_ext_fixtures(root, root / 'reports', {}, 'a' * 40)
                self.assertFalse((root / 'reports').exists())

    def test_rejects_unsanitized_or_malformed_json_before_export(self):
        bodies = ['not-json', '"scalar"', '{"id":"11111111-1111-4111-8111-111111111111"}',
                  '{"contact":"private-user@private.example"}', '{"value":"eyJprivate.payload.signature"}',
                  '{"client_secret":"private-value"}']
        for body in bodies:
            with self.subTest(body=body), tempfile.TemporaryDirectory() as directory:
                root = Path(directory).resolve()
                self.fixture(root).write_text(body)
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.capture_ext_fixtures(root, root / 'reports', {}, 'a' * 40)
                self.assertFalse((root / 'reports').exists())

    def test_rejects_file_bound_and_symlink_or_escape_paths(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory).resolve()
            path = self.fixture(root)
            path.write_bytes(b' ' * (ci.EXT_FIXTURE_LIMIT + 1))
            with self.assertRaises(ci.AcceptanceFailure):
                ci.ext_fixture_state(root)
            path.write_text('{}')
            # Exercise the same filesystem observations on platforms that do
            # not permit an unprivileged test process to create real symlinks.
            original = Path.is_symlink
            with patch.object(Path, 'is_symlink', lambda value: value == path or original(value)):
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.ext_fixture_state(root)
            reports = root / 'reports'
            with patch.object(Path, 'is_symlink', lambda value: value == reports or original(value)):
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.capture_ext_fixtures(root, reports, {}, 'a' * 40)
            source_directory = path.parent
            original_resolve = Path.resolve
            def resolve(value, *args, **kwargs):
                return root / 'outside' if value == source_directory else original_resolve(value, *args, **kwargs)
            with patch.object(Path, 'resolve', resolve):
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.ext_fixture_state(root)

    def test_writer_opt_in_is_scoped_to_ext_integration(self):
        for service in ['svc', 'ext_integration']:
            with self.subTest(service=service), tempfile.TemporaryDirectory() as directory:
                root = Path(directory).resolve()
                private = root / 'private'
                private.mkdir()
                (root / 'suites.json').write_text(json.dumps(registry({'id':'reads','tests':['TestAccRead']}, service=service)))
                environments = []
                def process(command, **kwargs):
                    if command[0] == 'git':
                        return subprocess.CompletedProcess(command, 0, stdout='a' * 40)
                    environments.append(kwargs['env'])
                    kwargs['stdout'].write(json.dumps({'Test':'TestAccRead','Action':'pass'}) + '\n')
                    return subprocess.CompletedProcess(command, 0)
                args = argparse.Namespace(auth=False,service=service,step=None,report_directory=root/'reports')
                with patch.object(ci,'ROOT',root), patch.object(ci,'HERE',root), patch.dict(os.environ,{'MSTEAMS_LAB_PRIVATE_DIRECTORY':str(private),'MSTEAMS_UPDATE_TESTDATA':'1'},clear=True), patch.object(ci.subprocess,'run',side_effect=process), contextlib.redirect_stdout(io.StringIO()):
                    self.assertEqual(ci.run(args), 0)
                self.assertEqual(environments[0].get('MSTEAMS_UPDATE_TESTDATA'), '1' if service=='ext_integration' else None)

if __name__ == '__main__':
    unittest.main()
