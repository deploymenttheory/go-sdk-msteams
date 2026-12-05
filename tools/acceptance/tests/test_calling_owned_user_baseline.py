"""Owned nonempty baseline proof cannot pass on ordinary empty-clear evidence."""
import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('calling_owned_baseline_ci', Path(__file__).resolve().parents[1] / 'ci.py')
ci = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ci)


class CallingOwnedBaselineTests(unittest.TestCase):
    def test_requires_all_five_stages_and_independent_comparisons(self):
        name = 'TestAccCallingPolicyOwnedUserBaseline'
        markers = [
            'owned calling user baseline A/read-back: passed',
            'owned calling user replacement B/read-back: passed',
            'owned calling user nonempty baseline restoration: passed',
            'owned calling user original empty restoration: passed',
            'owned calling user cleanup: passed',
        ]
        oracle = 'PowerShell 8.1.0 / Go owned calling user baseline parity: passed'
        output = lambda text: {'Test': name, 'Action': 'output', 'Output': text}
        passed = {'Test': name, 'Action': 'pass'}
        events = [passed] + [output(text) for text in markers] + [output(oracle)] * 5
        for missing in range(1, len(events)):
            with self.subTest(missing=missing):
                self.assertEqual(ci.evaluate(events[:missing] + events[missing + 1:], [name], 0, proof='calling-owned-user-baseline')['outcome'], 'failed')
        result = ci.evaluate(events, [name], 0, proof='calling-owned-user-baseline')
        self.assertEqual(result['outcome'], 'passed')
        self.assertEqual(result['mutation_powershell_comparisons'], 5)

    def test_registry_requires_three_cleanup_entries_without_response_capture(self):
        units = ci.registry_steps(ci.load_registry(), service='teams_calling_policy')
        unit, = [step for step in units if step['id'] == 'owned-user-baseline']
        self.assertEqual(unit['tests'], ['TestAccCallingPolicyOwnedUserBaseline'])
        self.assertEqual(unit['proof'], 'calling-owned-user-baseline')
        self.assertTrue(unit['mutation'])
        self.assertEqual(unit['journal_entries_per_test'], 3)
        self.assertNotIn('configuration_update', unit)
        self.assertNotEqual(unit['id'], 'group-assignment')
