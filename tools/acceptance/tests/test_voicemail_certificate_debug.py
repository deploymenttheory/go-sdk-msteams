import argparse
import contextlib
import copy
import importlib.util
import io
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import unittest
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location('certificate_debug_ci', Path(__file__).resolve().parents[1] / 'ci.py')
ci = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ci)


def selection():
    return {'GITHUB_EVENT_NAME': 'workflow_dispatch', 'GITHUB_JOB': ci.VOICEMAIL_CERT_JOB,
            'MSTEAMS_ACC_VOICEMAIL_CERT_DEBUG': '1', 'MSTEAMS_ACC_CONFIGURATION_UPDATES': ci.VOICEMAIL_UPDATE}


class CertificateVoicemailDebugTests(unittest.TestCase):
    def test_invalid_combinations_fail_before_credentials(self):
        registry = ci.load_registry()
        for changes in ({'GITHUB_EVENT_NAME': 'push'}, {'GITHUB_EVENT_NAME': 'pull_request'},
                        {'MSTEAMS_ACC_VOICEMAIL_CERT_DEBUG': ''}, {'MSTEAMS_ACC_VOICEMAIL_CERT_DEBUG': 'true'},
                        {'MSTEAMS_ACC_CONFIGURATION_UPDATES': ''},
                        {'MSTEAMS_ACC_CONFIGURATION_UPDATES': 'TestAccClientConfigurationUpdateRestore'},
                        {'MSTEAMS_ACC_CONFIGURATION_UPDATES': ci.VOICEMAIL_UPDATE + ',' + ci.VOICEMAIL_UPDATE},
                        {'MSTEAMS_ACC_CONFIGURATION_UPDATES': ci.VOICEMAIL_UPDATE + ',TestAccClientConfigurationUpdateRestore'},
                        {'MSTEAMS_ACC_SERVICES': 'teams_client_configuration'},
                        {'GITHUB_JOB': 'services-locked'}, {'GITHUB_JOB': 'services'}, {'GITHUB_JOB': 'unrelated'},
                        {'MSTEAMS_LAB_AUTH_METHOD': 'certificate'}, {'MSTEAMS_LAB_AUTH_METHOD': 'client-secret'}):
            env = selection() | {'MSTEAMS_LAB_AUTH_METHOD': 'all'} | changes
            with self.subTest(changes=changes), patch.dict(os.environ, env, clear=True), patch.object(ci.tempfile, 'mkdtemp') as make_directory, patch.object(ci, 'write_private') as write_private:
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.prepare(argparse.Namespace())
                make_directory.assert_not_called()
                write_private.assert_not_called()
        with patch.dict(os.environ, selection(), clear=True):
            for key, value in (('proof', 'owned-crud'), ('journal_entries_per_test', 0), ('journal_entries_per_test', True), ('mutation', False), ('configuration_update', False)):
                invalid = copy.deepcopy(registry)
                step = next(step for step in invalid['services'][ci.VOICEMAIL_SERVICE]['steps'] if ci.VOICEMAIL_UPDATE in step['tests'])
                step[key] = value
                with self.subTest(key=key), self.assertRaises(ci.AcceptanceFailure):
                    ci.configuration_updates(invalid)

    def test_planner_has_exactly_one_writer_and_preserves_normal_secret_job(self):
        for debug in (False, True):
            env = selection() if debug else {'GITHUB_EVENT_NAME': 'workflow_dispatch', 'MSTEAMS_ACC_CONFIGURATION_UPDATES': ci.VOICEMAIL_UPDATE}
            with self.subTest(debug=debug), patch.dict(os.environ, env, clear=True), contextlib.redirect_stdout(io.StringIO()) as output:
                ci.plan(argparse.Namespace())
            values = dict(line.split('=', 1) for line in output.getvalue().splitlines())
            self.assertEqual(json.loads(values['services']), [ci.VOICEMAIL_SERVICE])
            self.assertEqual(json.loads(values['services_unlocked']), [])
            self.assertEqual(json.loads(values['services_locked']), [] if debug else [ci.VOICEMAIL_SERVICE])

    def test_wrong_service_writer_job_cannot_use_certificate_exception(self):
        registry = ci.load_registry()
        for job, service, auth in (('services-locked', ci.VOICEMAIL_SERVICE, False),
                                   (ci.VOICEMAIL_CERT_JOB, 'teams_client_configuration', False),
                                   (ci.VOICEMAIL_CERT_JOB, None, True)):
            env = selection() | {'GITHUB_JOB': job, 'MSTEAMS_LAB_AUTH_METHOD': 'certificate', 'MSTEAMS_LAB_PRIVATE_DIRECTORY': '/synthetic-private'}
            with self.subTest(job=job, service=service), patch.dict(os.environ, env, clear=True), patch.object(ci.subprocess, 'run') as run_process:
                with self.assertRaises(ci.AcceptanceFailure):
                    ci.run(argparse.Namespace(auth=auth, service=service, step=None))
                run_process.assert_not_called()

    def test_certificate_run_keeps_proof_journal_and_summary_method_binding(self):
        registry = ci.load_registry()
        registry['auth']['steps'] = [registry['auth']['steps'][0]]
        registry['services'] = {ci.VOICEMAIL_SERVICE: registry['services'][ci.VOICEMAIL_SERVICE]}
        read = registry['services'][ci.VOICEMAIL_SERVICE]['steps'][0]['tests'][0]
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            private = root / 'private'
            journals = private / 'journals'
            journals.mkdir(parents=True)
            (root / 'suites.json').write_text(json.dumps(registry))
            (root / 'skips.json').write_text(json.dumps({ci.VOICEMAIL_UPDATE: 'Exact manual selection only.'}))
            invoked = []

            def process(command, **kwargs):
                if command[0] == 'git':
                    return subprocess.CompletedProcess(command, 0, stdout='a' * 40 + '\n')
                pattern = command[command.index('-run') + 1]
                name = next(name for name in ('TestAccApplicationAccess', ci.VOICEMAIL_UPDATE, read) if name in pattern)
                env = kwargs['env']
                mutation = name == ci.VOICEMAIL_UPDATE
                self.assertEqual(env['MSTEAMS_LAB_MUTATIONS'], '1' if mutation else '0')
                self.assertEqual(env['MSTEAMS_LAB_CONSEQUENTIAL'], '1' if mutation else '0')
                self.assertEqual(env['MSTEAMS_LAB_AUTH_METHOD'], 'all' if name == 'TestAccApplicationAccess' else 'certificate')
                invoked.append(name)
                if mutation:
                    markers, oracle, count = ci.PROOFS['configuration-update']
                    for marker in markers + [oracle] * count:
                        kwargs['stdout'].write(json.dumps({'Test': name, 'Action': 'output', 'Output': marker}) + '\n')
                    (journals / 'restore.json').write_text(json.dumps({'entries': [{'state': 'cleaned'}]}))
                kwargs['stdout'].write(json.dumps({'Test': name, 'Action': 'pass'}) + '\n')
                return subprocess.CompletedProcess(command, 0)

            env = selection() | {'MSTEAMS_LAB_AUTH_METHOD': 'certificate', 'MSTEAMS_LAB_PRIVATE_DIRECTORY': str(private)}
            args = argparse.Namespace(auth=False, service=ci.VOICEMAIL_SERVICE, step=None, report_directory=root / 'reports')
            with patch.object(ci, 'HERE', root), patch.dict(os.environ, env, clear=True), patch.object(ci.subprocess, 'run', side_effect=process), contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(ci.run(args), 0)
                with patch.dict(os.environ, {'GITHUB_JOB': 'auth', 'MSTEAMS_LAB_AUTH_METHOD': 'all'}):
                    self.assertEqual(ci.run(argparse.Namespace(auth=True, service=None, step=['authentication'], report_directory=args.report_directory)), 0)
                with patch.dict(os.environ, {'GITHUB_JOB': 'result'}):
                    self.assertEqual(ci.summarize(args), 0)
                report_path = args.report_directory / (ci.VOICEMAIL_SERVICE + '--update-restore.json')
                report = json.loads(report_path.read_text())
                self.assertEqual(report['auth_method'], 'certificate')
                self.assertTrue(report['certificate_write_debug'])
                self.assertEqual(report['mutation_powershell_comparisons'], 3)
                self.assertEqual(report['cleanup_journal_entries_cleaned'], 1)
                report.pop('certificate_write_debug')
                report_path.write_text(json.dumps(report))
                with patch.dict(os.environ, {'GITHUB_JOB': 'result'}):
                    self.assertEqual(ci.summarize(args), 1)
                report['certificate_write_debug'] = True
                report['auth_method'] = 'client-secret'
                report_path.write_text(json.dumps(report))
                with patch.dict(os.environ, {'GITHUB_JOB': 'result'}):
                    self.assertEqual(ci.summarize(args), 1)
                report['auth_method'] = 'certificate'
                report_path.write_text(json.dumps(report))
                with patch.dict(os.environ, {'GITHUB_JOB': 'result', 'MSTEAMS_ACC_VOICEMAIL_CERT_DEBUG': ''}):
                    self.assertEqual(ci.summarize(args), 1)
            self.assertEqual(invoked, [read, ci.VOICEMAIL_UPDATE, 'TestAccApplicationAccess'])

    def test_workflow_keeps_secret_material_gates_and_serializes_certificate_job(self):
        source = (ci.ROOT / '.github/workflows/tenant-acceptance.yml').read_text()
        jobs = {match.group(1): match.group(2) for match in re.finditer(r'^  ([a-z][a-z0-9-]*):\n(.*?)(?=^  [a-z][a-z0-9-]*:|\Z)', source, re.M | re.S)}
        special = jobs[ci.VOICEMAIL_CERT_JOB]
        self.assertIn('if: github.event_name == \'workflow_dispatch\' && inputs.voicemail_certificate_write_debug', special)
        self.assertIn('group: msteams-lab-tenant-acceptance', special)
        self.assertIn('cancel-in-progress: false', special)
        self.assertIn('MSTEAMS_LAB_AUTH_METHOD: all', special)
        self.assertIn('ACCEPTANCE_TARGET: --service ' + ci.VOICEMAIL_SERVICE, special)
        self.assertIn("github.job == 'voicemail-certificate-write' && env.MSTEAMS_ACC_VOICEMAIL_CERT_DEBUG == '1' && 'certificate'", source)
        for key in ('CERTIFICATE_PEM', 'PRIVATE_KEY_PEM'):
            self.assertIn("MSTEAMS_LAB_" + key + ": ${{ env.MSTEAMS_LAB_AUTH_METHOD == 'all' && secrets.MSTEAMS_LAB_" + key + " || '' }}", source)
        for name in ('services', 'services-locked'):
            self.assertIn('MSTEAMS_LAB_AUTH_METHOD: client-secret', jobs[name])
