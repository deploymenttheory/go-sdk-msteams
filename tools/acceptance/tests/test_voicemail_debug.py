import importlib.util
import json
from pathlib import Path
import unittest

SPEC = importlib.util.spec_from_file_location('voicemail_ci', Path(__file__).resolve().parents[1] / 'ci.py')
ci = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ci)


class VoicemailDebugTests(unittest.TestCase):
    def test_write_error_schema_is_allowlisted_and_does_not_turn_failed_proof_green(self):
        value = dict(method='client-secret', status=403, body_kind='json', category='authorization',
                     policy_rp_code=40301, aadsts_code=0, idx_code=0)
        marker = '[DEBUG-voicemail185-write] '
        self.assertEqual(ci.voicemail_write_diagnostic(marker + json.dumps(value)), value)
        name = 'TestAccVoicemailValidationUpdateRestore'
        report = ci.evaluate([{'Test': name, 'Action': 'output', 'Output': marker + json.dumps(value)},
                              {'Test': name, 'Action': 'fail'}], [name], 1, proof='configuration-update')
        self.assertEqual(report['outcome'], 'failed')
        self.assertEqual(report['voicemail_write_diagnostics'], {name: [value]})
        self.assertEqual(report['mutation_powershell_comparisons'], 0)
        for additions in ({'body': 'private'}, {'token': 'private'}, {'uri': 'private'}, {'tenant_id': 'private'},
                          {'method': 'private'}, {'category': 'private'}, {'policy_rp_code': 123456},
                          {'status': True}, {'aadsts_code': True}, {'idx_code': True},
                          {'aadsts_code': 100000000}, {'idx_code': 100000}, {'body_kind': 'oversized'}):
            self.assertIsNone(ci.voicemail_write_diagnostic(marker + json.dumps(value | additions)))
        for raw in ('null', '[]', '"private"', 'x' * 1025):
            self.assertIsNone(ci.voicemail_write_diagnostic(marker + raw))

    def test_fixed_diagnostic_schema_preserves_failure_and_excludes_private_fields(self):
        value = dict(method='certificate', get_status=200, set_get_status=403,
                     get_headers_match=True, set_headers_match=True, patch_blocked=False,
                     patch_route_match=False, patch_body_shape_match=False, patch_headers_match=False,
                     unexpected_write_blocked=False, unexpected_route_blocked=False,
                     category='authorization', policy_rp_code=40301)
        marker = '[DEBUG-voicemail185-set-read] '
        self.assertEqual(ci.voicemail_set_diagnostic(marker + json.dumps(value)), value)
        name = 'TestAccVoicemailValidationSetPreparationReadOnly'
        report = ci.evaluate([{'Test': name, 'Action': 'output', 'Output': marker + json.dumps(value)},
                              {'Test': name, 'Action': 'fail'}], [name], 1)
        self.assertEqual(report['outcome'], 'failed')
        self.assertEqual(report['voicemail_set_diagnostics'], {name: [value]})
        for additions in ({'token': 'private'}, {'body': 'private'}, {'tenant_id': 'private'},
                          {'method': 'private'}, {'get_status': True}, {'category': 'private'},
                          {'policy_rp_code': 987654}, {'patch_blocked': True},
                          {'patch_body_shape_match': True}, {'category': 'ok'}):
            self.assertIsNone(ci.voicemail_set_diagnostic(marker + json.dumps(value | additions)))
        for raw in ('null', '[]', '"private"', 'x' * 2049):
            self.assertIsNone(ci.voicemail_set_diagnostic(marker + raw))

    def test_auth_diagnostic_is_read_only_and_scoped_to_voicemail(self):
        registry = ci.load_registry()
        step = next(unit for unit in ci.registry_steps(registry, auth=True) if unit['id'] == 'voicemail-set-readonly')
        self.assertEqual(step['when_service'], 'online_voicemail_validation_configuration')
        self.assertFalse(ci.is_write(step))
        self.assertEqual(step['children']['TestAccVoicemailValidationSetPreparationReadOnly'], ['client-secret', 'certificate'])
