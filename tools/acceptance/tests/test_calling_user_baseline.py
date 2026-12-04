"""The dedicated user baseline is a serialized read with mandatory pinned parity."""
import importlib.util
import copy
import json
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('calling_user_baseline_ci', Path(__file__).resolve().parents[1] / 'ci.py')
ci = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ci)


class CallingUserBaselineTests(unittest.TestCase):
    def test_read_baseline_requires_its_marker_and_one_independent_comparison(self):
        name = 'TestAccCallingPolicyUserAssignmentBaseline'
        marker = 'calling user assignment baseline read: passed'
        oracle = 'PowerShell 8.1.0 / Go calling user assignment baseline parity: passed'
        passed = {'Test': name, 'Action': 'pass'}
        output = lambda text: {'Test': name, 'Action': 'output', 'Output': text}
        for events in [[passed], [passed, output(marker)], [passed, output(oracle)]]:
            with self.subTest(events=len(events)):
                self.assertEqual(ci.evaluate(events, [name], 0, proof='calling-user-baseline')['outcome'], 'failed')
        shape = {'schema_version': 1, 'policy_row_count': 0, 'rows': []}
        diagnostic = output('calling user baseline shape: ' + json.dumps(shape))
        result = ci.evaluate([passed, output(marker), output(oracle), diagnostic], [name], 0, proof='calling-user-baseline')
        self.assertEqual(result['outcome'], 'passed')
        self.assertEqual(result['mutation_powershell_comparisons'], 1)
        self.assertEqual(result['calling_user_baseline_shape'], shape)

    def test_baseline_step_is_serialized_without_enabling_mutations_or_capture(self):
        registry = ci.load_registry()
        units = ci.registry_steps(registry, service='teams_calling_policy')
        unit, = [step for step in units if step['id'] == 'user-baseline']
        self.assertEqual(unit['tests'], ['TestAccCallingPolicyUserAssignmentBaseline'])
        self.assertEqual(unit['proof'], 'calling-user-baseline')
        self.assertTrue(unit.get('serial'))
        self.assertFalse(unit.get('mutation'))
        self.assertFalse(unit.get('configuration_update'))
        self.assertNotIn('journal_entries_per_test', unit)
        self.assertNotEqual(unit['id'], 'group-assignment')

    def test_shape_parser_rejects_private_fields_wrong_types_and_excessive_counts(self):
        name = 'TestAccCallingPolicyUserAssignmentBaseline'
        row = {'name_state': 'nonempty', 'source_state': 'array', 'source_count': 2,
               'direct': True, 'group': True, 'other': False}
        shape = {'schema_version': 1, 'policy_row_count': 1, 'rows': [row]}
        def event(value):
            return {'Test': name, 'Action': 'output', 'Output': 'calling user baseline shape: ' + json.dumps(value)}
        self.assertEqual(ci.calling_user_baseline_shape([event(shape)], [name]), shape)
        invalid = []
        for key, value in [('policy_name', 'private-policy'), ('name_state', 'private-policy'),
                           ('source_count', True), ('source_count', 65), ('direct', 'true'),
                           ('source_state', 'unknown'), ('source_state', 'null')]:
            current = copy.deepcopy(shape)
            current['rows'][0][key] = value
            invalid.append(current)
        invalid += [{'schema_version': 1, 'policy_row_count': True, 'rows': []},
                    {'schema_version': 1, 'policy_row_count': 9, 'rows': [row] * 9},
                    {'schema_version': 1, 'policy_row_count': 3, 'rows': [dict(row, source_count=64)] * 3},
                    dict(shape, extra='private-reference'), dict(shape, schema_version=True)]
        for value in invalid:
            with self.subTest(value=value):
                with self.assertRaises((ValueError, TypeError)):
                    ci.calling_user_baseline_shape([event(value)], [name])
        for events in [[], [event(shape), event(shape)], [dict(event(shape), Test='TestAccForeign')],
                       [event(dict(shape, extra='x' * 4097))]]:
            with self.assertRaises(ValueError):
                ci.calling_user_baseline_shape(events, [name])
        failed = ci.evaluate([{'Test': name, 'Action': 'pass'}, event(dict(shape, extra='private-policy'))], [name], 0, proof='calling-user-baseline')
        self.assertNotIn('private-policy', json.dumps(failed))
        self.assertNotIn('calling_user_baseline_shape', failed)
