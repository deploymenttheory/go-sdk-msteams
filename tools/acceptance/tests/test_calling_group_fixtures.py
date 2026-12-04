"""Owned policy group capture stay limited to the owned assignment step and labels."""
import argparse
import contextlib
import importlib.util
import io
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location('calling_fixture_ci', Path(__file__).resolve().parents[1] / 'ci.py')
ci = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ci)

FAMILIES = (('teams_calling_policy', 'group_calling_'),
            ('teams_app_setup_policy', 'group_app_setup_'),
            ('teams_call_park_policy', 'group_call_park_'),
            ('teams_meeting_policy', 'group_meeting_'),
            ('online_voicemail_policy', 'group_voicemail_'),
            ('teams_channels_policy', 'group_channels_'))


class CallingGroupFixtureTests(unittest.TestCase):
    def run_partition(self, root, service, selected=None):
        private = root / 'private'
        (private / 'journals').mkdir(parents=True)
        steps = [
            {'id': 'reads', 'tests': ['TestAccRead']},
            {'id': 'owned-crud', 'tests': ['TestAccCRUD'], 'mutation': True,
             'proof': 'owned-crud', 'journal_entries_per_test': 1},
            {'id': 'other-step', 'tests': ['TestAccOther'], 'mutation': True,
             'proof': 'owned-crud', 'journal_entries_per_test': 1},
            {'id': 'group-assignment', 'tests': ['TestAccGroup'], 'mutation': True,
             'proof': 'group-assignment', 'journal_entries_per_test': 3},
        ]
        registry = {'services': {service: {'package': './fixture', 'steps': steps}}}
        environments = []

        def process(command, **kwargs):
            if command[0] == 'git':
                return subprocess.CompletedProcess(command, 0, stdout='a' * 40)
            environment = kwargs['env']
            name = command[command.index('-run') + 1][2:-2]
            step = next(step for step in steps if name in step['tests'])
            environments.append((step['id'], environment))
            events = [{'Test': name, 'Action': 'pass'}]
            if step.get('mutation'):
                markers, oracle, count = ci.PROOFS[step['proof']]
                events += [{'Test': name, 'Action': 'output', 'Output': marker}
                           for marker in markers + [oracle] * count]
                journal = private / 'journals' / (step['id'] + '.json')
                journal.write_text(json.dumps({'entries': [{'state': 'cleaned'}] * step['journal_entries_per_test']}))
            if environment.get('MSTEAMS_UPDATE_TESTDATA') == '1':
                assignment = root / 'msteams/teams_admin_api/policy_assignments/testdata'
                assignment.mkdir(parents=True)
                (assignment / (dict(FAMILIES)[service] + 'created_get.json')).write_text('{"policyName":"fixture-policy-a","priority":1}')
                calling = root / 'msteams/teams_admin_api' / service / 'testdata'
                calling.mkdir(parents=True)
                (calling / 'assign_group_204.body').write_bytes(b'')
            for event in events:
                kwargs['stdout'].write(json.dumps(event) + '\n')
            return subprocess.CompletedProcess(command, 0)

        args = argparse.Namespace(auth=False, service=service, step=selected, report_directory=root / 'reports')
        with patch.object(ci, 'ROOT', root), patch.object(ci, 'HERE', root), patch.object(ci, 'load_registry', return_value=registry), patch.dict(os.environ, {
            'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private), 'MSTEAMS_UPDATE_TESTDATA': '1',
        }, clear=True), patch.object(ci.subprocess, 'run', side_effect=process), contextlib.redirect_stdout(io.StringIO()):
            self.assertEqual(ci.run(args), 0)
        return environments

    def test_writer_enabled_only_for_matching_group_step_and_captures_both_namespaces(self):
        for service, prefix in FAMILIES:
            with self.subTest(service=service), tempfile.TemporaryDirectory() as directory:
                root = Path(directory).resolve()
                environments = self.run_partition(root, service)
                self.assertEqual([(step, env.get('MSTEAMS_UPDATE_TESTDATA')) for step, env in environments],
                                 [('reads', None), ('owned-crud', None), ('other-step', None), ('group-assignment', '1')])
                manifest = json.loads((root / 'reports/response-fixtures.json').read_text())
                self.assertEqual({entry['source'] for entry in manifest['files']}, {
                    'msteams/teams_admin_api/policy_assignments/testdata/' + prefix + 'created_get.json',
                    'msteams/teams_admin_api/' + service + '/testdata/assign_group_204.body',
                })
                receipt = root / 'reports/response-fixtures' / service / 'assign_group_204.body'
                self.assertEqual(receipt.read_bytes(), b'')
                self.assertEqual(manifest['revision'], 'a' * 40)

    def test_other_step_selections_never_enable_capture_or_exports(self):
        for service, _ in FAMILIES:
            for selected in [['reads'], ['owned-crud'], ['other-step'], ['reads', 'owned-crud', 'other-step']]:
                with self.subTest(service=service, selected=selected), tempfile.TemporaryDirectory() as directory:
                    root = Path(directory).resolve()
                    environments = self.run_partition(root, service, selected)
                    self.assertTrue(all('MSTEAMS_UPDATE_TESTDATA' not in env for _, env in environments))
                    self.assertFalse((root / 'reports/response-fixtures.json').exists())

    def test_group_step_in_other_services_never_enables_group_capture(self):
        for service in ['teams_messaging_policy', 'teams_app_permission_policy', 'svc']:
            with self.subTest(service=service), tempfile.TemporaryDirectory() as directory:
                root = Path(directory).resolve()
                environments = self.run_partition(root, service)
                self.assertTrue(all('MSTEAMS_UPDATE_TESTDATA' not in env for _, env in environments))
                self.assertFalse((root / 'reports/response-fixtures.json').exists())

    def test_exact_family_two_namespace_allowlist_and_status_variants(self):
        self.assertEqual(set(ci.GROUP_RESPONSE_FIXTURES), {'teams_calling_policy', 'teams_app_setup_policy', 'teams_call_park_policy', 'teams_meeting_policy', 'online_voicemail_policy', 'teams_channels_policy'})
        self.assertEqual(ci.CALLING_GROUP_RESPONSE_FIXTURES, ci.GROUP_RESPONSE_FIXTURES['teams_calling_policy'])
        statuses = ('', '_201', '_202', '_204', '_400', '_401', '_403', '_404', '_409', '_500', '_502', '_503')
        expected = {'before', 'create', 'created_get', 'created_list', 'update', 'updated_get',
                    'updated_list', 'delete', 'get_deleted', 'list_deleted', 'granted_get', 'granted_list',
                    'restored_delete', 'restored_get_deleted', 'restored_list_deleted'}
        for service, prefix in FAMILIES:
            with self.subTest(service=service):
                rules = ci.GROUP_RESPONSE_FIXTURES[service]
                self.assertEqual(set(rules), {service, 'policy_assignments'})
                native_labels = {'assign_group', 'assignment_operation'} if service == 'online_voicemail_policy' else {'assign_group'}
                self.assertEqual(rules[service], {label + suffix for label in native_labels for suffix in statuses})
                self.assertEqual(rules['policy_assignments'], {
                    prefix + stage + suffix for stage in expected for suffix in statuses
                })

    def test_voicemail_requires_barrier_journal_and_six_comparisons(self):
        entry = ci.load_registry()['services']['online_voicemail_policy']
        group = next(step for step in entry['steps'] if step['id'] == 'group-assignment')
        self.assertEqual(group['tests'], ['TestAccOnlineVoicemailPolicyGroupAssignment'])
        self.assertEqual(group['journal_entries_per_test'], 4)
        self.assertEqual(group['proof'], 'group-assignment')
        self.assertEqual(ci.PROOFS[group['proof']][2], 6)

    def test_channels_requires_barrier_and_preserves_vm_registration(self):
        registry = ci.load_registry()['services']
        for family, test in [('teams_channels_policy', 'TestAccChannelsPolicyGroupAssignment'),
                             ('online_voicemail_policy', 'TestAccOnlineVoicemailPolicyGroupAssignment')]:
            group = next(step for step in registry[family]['steps'] if step['id'] == 'group-assignment')
            self.assertEqual(group['tests'], [test])
            self.assertEqual(group['journal_entries_per_test'], 4)
            self.assertEqual(ci.PROOFS[group['proof']][2], 6)
        self.assertNotIn('assignment_operation', ci.GROUP_RESPONSE_FIXTURES['teams_channels_policy']['teams_channels_policy'])

    def test_rejects_wrong_family_or_unexpected_labels_before_any_export(self):
        for service, _ in FAMILIES:
            unexpected = [(service, 'crud_id_create.json'),
                          ('policy_assignments', 'group_messaging_created_get.json'),
                          ('policy_assignments', 'group_unknown_204.body')]
            unexpected += [('policy_assignments', prefix + 'created_get.json')
                           for foreign, prefix in FAMILIES if foreign != service]
            for namespace, name in unexpected:
                with self.subTest(service=service, namespace=namespace, name=name), tempfile.TemporaryDirectory() as directory:
                    root = Path(directory).resolve()
                    folder = root / 'msteams/teams_admin_api' / namespace / 'testdata'
                    folder.mkdir(parents=True)
                    (folder / name).write_text('{}' if name.endswith('.json') else '')
                    with self.assertRaises(ci.response_fixtures.ExportError):
                        ci.response_fixtures.capture(root, root / 'reports', {}, 'a' * 40, ci.GROUP_RESPONSE_FIXTURES[service])
                    self.assertFalse((root / 'reports').exists())
