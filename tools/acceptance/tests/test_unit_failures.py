"""Credential-free Go quality emits only bounded, repository-bound identities."""
import importlib.util
import io
import json
import os
from pathlib import Path
import shlex
import subprocess
import sys
import unittest

spec = importlib.util.spec_from_file_location('unit_failure_diagnostics', Path(__file__).resolve().parents[1] / 'unit_failures.py')
diagnostics = importlib.util.module_from_spec(spec)
spec.loader.exec_module(diagnostics)


class UnitFailureTests(unittest.TestCase):
    def test_failure_ignores_output_and_subtest_identifiers(self):
        package = diagnostics.PREFIX + 'internal/lab'
        records = [
            {'Action': 'output', 'Package': package, 'Test': 'TestUnitFixture', 'Output': 'private-token private-path tenant-text café'},
            {'Action': 'fail', 'Package': package, 'Test': 'TestUnitFixture/private-subtest-token'},
            {'Action': 'fail', 'Package': package, 'Test': 'TestUnitFixture'},
            {'Action': 'fail', 'Package': package},
        ]
        output = io.StringIO()
        code = diagnostics.run(io.BytesIO(('\n'.join(json.dumps(record, ensure_ascii=False) for record in records)).encode('utf-8')), output)
        self.assertEqual(code, 1)
        self.assertIn('TestUnitFixture', output.getvalue())
        self.assertIn(package, output.getvalue())
        for private in ('private-token', 'private-path', 'tenant-text', 'café', 'private-subtest-token', 'Output'):
            self.assertNotIn(private, output.getvalue())

    def test_malformed_unbound_oversized_and_empty_input_fail_without_echo(self):
        for raw in [b'', b'private malformed input', b'null', b'[]',
                    json.dumps({'Action': 'fail', 'Package': diagnostics.PREFIX + '../private', 'Test': 'TestUnitPrivate'}).encode(),
                    json.dumps({'Action': 'fail', 'Package': diagnostics.PREFIX + 'nonexistent-private', 'Test': 'TestUnitPrivate'}).encode(),
                    json.dumps({'Action': 'fail', 'Package': diagnostics.PREFIX + 'internal/lab', 'Test': 'TestUnitPrivate%0Ainjected'}).encode(),
                    b' ' * (diagnostics.MAX_LINE + 1)]:
            with self.subTest(length=len(raw)):
                output = io.StringIO()
                self.assertEqual(diagnostics.run(io.BytesIO(raw), output), 1)
                self.assertEqual(output.getvalue(), diagnostics.INVALID + '\n')

    def test_pass_requires_real_terminal_test_and_package_records(self):
        package = diagnostics.PREFIX + 'internal/lab'
        records = [{'Action': 'pass', 'Package': package, 'Test': 'TestUnitFixture'}, {'Action': 'pass', 'Package': package}]
        output = io.StringIO()
        self.assertEqual(diagnostics.run(io.BytesIO(('\n'.join(json.dumps(record) for record in records)).encode()), output), 0)
        self.assertEqual(output.getvalue(), '')
        self.assertEqual(diagnostics.run(io.BytesIO(json.dumps(records[0]).encode()), io.StringIO()), 1)

    def test_cli_failure_exit_and_workflow_preserve_original_go_failure(self):
        script = Path(__file__).resolve().parents[1] / 'unit_failures.py'
        result = subprocess.run([sys.executable, str(script)], input=b'private-malformed-data', capture_output=True)
        self.assertEqual(result.returncode, 1)
        self.assertEqual(result.stdout.decode().splitlines(), [diagnostics.INVALID])
        workflow = (script.parents[2] / '.github/workflows/go-quality.yml').read_text()
        step = workflow.split('      - name: Offline unit tests\n', 1)[1].split('      - name:', 1)[0]
        self.assertIn('shell: bash', step)
        self.assertIn('set -o pipefail', step)
        self.assertIn("go test -json -count=1 -shuffle=on -run '^(TestUnit|Example)' ./msteams/... ./internal/... ./scripts/... ./tests/... 2>&1 | python3 tools/acceptance/unit_failures.py", step)
        self.assertNotIn('||', step)

    def test_pipefail_cannot_turn_original_go_failure_into_success(self):
        shell = Path(os.environ.get('ProgramFiles', 'C:/Program Files')) / 'Git/bin/bash.exe' if sys.platform == 'win32' else Path('/bin/bash')
        package = diagnostics.PREFIX + 'internal/lab'
        records = '\n'.join(json.dumps(record) for record in [
            {'Action': 'pass', 'Package': package, 'Test': 'TestUnitFixture'},
            {'Action': 'pass', 'Package': package},
        ])
        script = Path(__file__).resolve().parents[1] / 'unit_failures.py'
        parser = shlex.quote(Path(sys.executable).as_posix()) + ' ' + shlex.quote(script.as_posix())
        pipeline = "set -o pipefail; (printf '%s\\n' " + shlex.quote(records) + '; exit 7) | ' + parser
        result = subprocess.run([str(shell), '-c', pipeline], capture_output=True)
        self.assertEqual(result.returncode, 7)
        self.assertEqual(result.stdout, b'')
