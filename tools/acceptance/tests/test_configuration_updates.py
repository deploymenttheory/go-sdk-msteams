"""Keep manual consequential enablement bound to reversible configuration tests."""
import argparse
import contextlib
import copy
import importlib.util
import io
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location('configuration_acceptance_ci', Path(__file__).resolve().parents[1] / 'ci.py')
ci = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ci)


class ConfigurationUpdateTests(unittest.TestCase):
    def test_only_exact_manual_tests_with_proof_and_journal_can_enable(self):
        registry = ci.load_registry()
        for test, service in ci.CONFIGURATION_UPDATES.items():
            env = {'GITHUB_EVENT_NAME': 'workflow_dispatch', 'MSTEAMS_ACC_CONFIGURATION_UPDATES': test}
            with self.subTest(test=test), patch.dict(os.environ, env, clear=True):
                self.assertEqual(ci.configuration_updates(registry), {test})
                self.assertEqual(ci.selected_services(registry), [service])
                self.assertNotIn(test, ci.selected_skips(registry))
                units = ci.configuration_units(ci.registry_steps(registry, service=service), {test})
                self.assertEqual([unit['tests'] for unit in units if unit.get('mutation')], [[test]])
                self.assertTrue(ci.service_locked(registry['services'][service], {test}))
                self.assertFalse(any(unit.get('configuration_update') for unit in ci.configuration_units(units, set())))
                for key, value in [('proof', 'owned-crud'), ('journal_entries_per_test', 0), ('configuration_update', False), ('mutation', False)]:
                    invalid = copy.deepcopy(registry)
                    unit = next(step for step in invalid['services'][service]['steps'] if test in step['tests'])
                    unit[key] = value
                    with self.subTest(key=key), self.assertRaises(ci.AcceptanceFailure):
                        ci.configuration_updates(invalid)

    def test_unknown_duplicate_wrong_event_and_service_selections_refused(self):
        registry = ci.load_registry()
        test = 'TestAccClientConfigurationUpdateRestore'
        base = {'GITHUB_EVENT_NAME': 'workflow_dispatch', 'MSTEAMS_ACC_CONFIGURATION_UPDATES': test}
        for changes in [
            {'GITHUB_EVENT_NAME': 'push'}, {'GITHUB_EVENT_NAME': 'pull_request'},
            {'MSTEAMS_ACC_CONFIGURATION_UPDATES': test + ',' + test},
            {'MSTEAMS_ACC_CONFIGURATION_UPDATES': 'TestAccTeamLifecycle'},
            {'MSTEAMS_ACC_SERVICES': 'graph'},
            {'MSTEAMS_ACC_SERVICES': 'teams_client_configuration,teams_client_configuration'},
            {'MSTEAMS_ACC_PLANNED_SERVICES': '["graph"]'},
            {'MSTEAMS_ACC_PLANNED_SERVICES': '["teams_client_configuration","teams_client_configuration"]'},
        ]:
            with self.subTest(changes=changes), patch.dict(os.environ, base | changes, clear=True), self.assertRaises(ci.AcceptanceFailure):
                ci.selected_services(registry)
        with patch.dict(os.environ, base | {'MSTEAMS_ACC_SKIP_TESTS': test, 'MSTEAMS_ACC_SKIP_REASON': 'Maintenance.'}, clear=True), self.assertRaises(ci.AcceptanceFailure):
            ci.selected_skips(registry)
        with patch.dict(os.environ, {'MSTEAMS_ACC_INCLUDE_TESTS': test}, clear=True), self.assertRaises(ci.AcceptanceFailure):
            ci.selected_skips(registry)

    def test_routine_ci_does_not_plan_configuration_mutations(self):
        registry = ci.load_registry()
        with patch.dict(os.environ, {}, clear=True):
            self.assertFalse(ci.configuration_updates(registry))
            units = ci.configuration_units(ci.registry_steps(registry), set())
            self.assertFalse(any(unit.get('configuration_update') for unit in units))
            for service in ci.CONFIGURATION_UPDATES.values():
                self.assertTrue(ci.service_locked(registry['services'][service]))
                self.assertFalse(any(step.get('mutation') for step in ci.configuration_units(registry['services'][service]['steps'], set())))

    def test_runner_enables_only_selected_mutation_and_requires_real_proofs(self):
        test = 'TestAccClientConfigurationUpdateRestore'
        service = 'teams_client_configuration'
        read = 'TestAccClientConfigurationReadOnly'
        for manual in [False, True]:
            with self.subTest(manual=manual), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                private = root / 'private'
                journals = private / 'journals'
                journals.mkdir(parents=True)
                registry = ci.load_registry()
                registry['services'] = {service: registry['services'][service]}
                (root / 'suites.json').write_text(json.dumps(registry))
                (root / 'skips.json').write_text(json.dumps({test: 'Manual configuration update only.'}))
                invoked = []

                def process(command, **kwargs):
                    if command[0] == 'git':
                        return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                    pattern = command[command.index('-run') + 1]
                    name = test if test in pattern else read
                    env = kwargs['env']
                    invoked.append((name, env['MSTEAMS_LAB_CONSEQUENTIAL']))
                    if name == test:
                        markers, oracle, count = ci.PROOFS['configuration-update']
                        for marker in markers + [oracle] * count:
                            kwargs['stdout'].write(json.dumps({'Test': name, 'Action': 'output', 'Output': marker}) + '\n')
                        (journals / 'restore.json').write_text(json.dumps({'entries': [{'state': 'cleaned'}]}))
                    kwargs['stdout'].write(json.dumps({'Test': name, 'Action': 'pass'}) + '\n')
                    return subprocess.CompletedProcess(command, 0)

                env = {'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private), 'MSTEAMS_LAB_CONSEQUENTIAL': '1'}
                if manual:
                    env |= {'GITHUB_EVENT_NAME': 'workflow_dispatch', 'MSTEAMS_ACC_CONFIGURATION_UPDATES': test}
                args = argparse.Namespace(auth=False, service=service, step=None, report_directory=root / 'reports')
                with patch.object(ci, 'HERE', root), patch.dict(os.environ, env, clear=True), patch.object(ci.subprocess, 'run', side_effect=process), contextlib.redirect_stdout(io.StringIO()):
                    self.assertEqual(ci.run(args), 0)
                self.assertEqual(invoked, [(read, '0'), (test, '1')] if manual else [(read, '0')])
                if manual:
                    report = json.loads((root / 'reports' / (service + '--update-restore.json')).read_text())
                    self.assertTrue(report['manual_configuration_update'])
                    self.assertEqual(report['cleanup_journal_entries_cleaned'], 1)
                    self.assertEqual(report['mutation_powershell_comparisons'], 3)
                else:
                    self.assertFalse((root / 'reports' / (service + '--update-restore.json')).exists())


if __name__ == '__main__':
    unittest.main()
