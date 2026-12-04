"""Calling group capture stays limited to the owned assignment step and labels."""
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


class CallingGroupFixtureTests(unittest.TestCase):
    def run_partition(self, root, service, selected=None):
        private = root / 'private'
        (private / 'journals').mkdir(parents=True)
        steps = [
            {'id': 'reads', 'tests': ['TestAccRead']},
            {'id': 'owned-crud', 'tests': ['TestAccCRUD'], 'mutation': True,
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
                (assignment / 'group_calling_created_get.json').write_text('{"policyName":"fixture-policy-a","priority":1}')
                calling = root / 'msteams/teams_admin_api/teams_calling_policy/testdata'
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

    def test_writer_enabled_only_for_calling_group_step_and_captures_both_namespaces(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory).resolve()
            environments = self.run_partition(root, 'teams_calling_policy')
            self.assertEqual([(step, env.get('MSTEAMS_UPDATE_TESTDATA')) for step, env in environments],
                             [('reads', None), ('owned-crud', None), ('group-assignment', '1')])
            manifest = json.loads((root / 'reports/response-fixtures.json').read_text())
            self.assertEqual({entry['source'] for entry in manifest['files']}, {
                'msteams/teams_admin_api/policy_assignments/testdata/group_calling_created_get.json',
                'msteams/teams_admin_api/teams_calling_policy/testdata/assign_group_204.body',
            })
            receipt = root / 'reports/response-fixtures/teams_calling_policy/assign_group_204.body'
            self.assertEqual(receipt.read_bytes(), b'')
            self.assertEqual(manifest['revision'], 'a' * 40)

    def test_read_crud_only_selection_never_enables_capture_or_exports(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory).resolve()
            environments = self.run_partition(root, 'teams_calling_policy', ['reads', 'owned-crud'])
            self.assertTrue(all('MSTEAMS_UPDATE_TESTDATA' not in env for _, env in environments))
            self.assertFalse((root / 'reports/response-fixtures.json').exists())

    def test_group_step_in_another_service_never_enables_calling_capture(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory).resolve()
            environments = self.run_partition(root, 'teams_messaging_policy')
            self.assertTrue(all('MSTEAMS_UPDATE_TESTDATA' not in env for _, env in environments))
            self.assertFalse((root / 'reports/response-fixtures.json').exists())

    def test_exact_two_namespace_allowlist_and_status_variants(self):
        self.assertEqual(set(ci.CALLING_GROUP_RESPONSE_FIXTURES), {'teams_calling_policy', 'policy_assignments'})
        self.assertEqual(ci.CALLING_GROUP_RESPONSE_FIXTURES['teams_calling_policy'], {
            'assign_group' + suffix for suffix in ('', '_201', '_202', '_204', '_400', '_401', '_403', '_404', '_409', '_500', '_502', '_503')
        })
        expected = {'group_calling_before', 'group_calling_create', 'group_calling_created_get',
                    'group_calling_created_list', 'group_calling_update', 'group_calling_updated_get',
                    'group_calling_updated_list', 'group_calling_delete', 'group_calling_get_deleted',
                    'group_calling_list_deleted', 'group_calling_granted_get', 'group_calling_granted_list',
                    'group_calling_restored_delete', 'group_calling_restored_get_deleted',
                    'group_calling_restored_list_deleted'}
        self.assertEqual(ci.CALLING_GROUP_RESPONSE_FIXTURES['policy_assignments'], {
            name + suffix for name in expected
            for suffix in ('', '_201', '_202', '_204', '_400', '_401', '_403', '_404', '_409', '_500', '_502', '_503')
        })

    def test_rejects_unexpected_labels_in_either_namespace_before_any_export(self):
        for service, name in [('teams_calling_policy', 'crud_id_create.json'),
                              ('policy_assignments', 'group_messaging_created_get.json'),
                              ('policy_assignments', 'group_calling_unknown_204.body')]:
            with self.subTest(service=service, name=name), tempfile.TemporaryDirectory() as directory:
                root = Path(directory).resolve()
                folder = root / 'msteams/teams_admin_api' / service / 'testdata'
                folder.mkdir(parents=True)
                (folder / name).write_text('{}' if name.endswith('.json') else '')
                with self.assertRaises(ci.response_fixtures.ExportError):
                    ci.response_fixtures.capture(root, root / 'reports', {}, 'a' * 40, ci.CALLING_GROUP_RESPONSE_FIXTURES)
                self.assertFalse((root / 'reports').exists())
