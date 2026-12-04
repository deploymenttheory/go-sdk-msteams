"""Run TestAcc tests and print their results."""
import argparse
import functools
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[2]
HERE = Path(__file__).resolve().parent
FIXTURE_SPEC = importlib.util.spec_from_file_location('acceptance_response_fixtures', HERE / 'response_fixtures.py')
response_fixtures = importlib.util.module_from_spec(FIXTURE_SPEC)
FIXTURE_SPEC.loader.exec_module(response_fixtures)
CALL_RESPONSE_FIXTURES = {'schedules': {'integration_holidays'}}
# Only the two owned-record lifecycle partitions can refresh these fixtures.
POL_RESPONSE_FIXTURES = {
    service: {
        name + suffix
        for name in {'list', 'get_by_id'} | {
            'crud_' + selector + '_' + stage
            for selector in ('id', 'identity')
            for stage in ('create', 'create_readback', 'update_readback', 'list', 'delete', 'get_deleted')
        }
        for suffix in ('', '_201', '_202', '_204', '_400', '_401', '_403', '_404', '_409', '_500', '_502', '_503')
    }
    for service in ('recording_messages', 'teams_custom_banner_text')
}
PROOF_MARKERS = [
    'policy create/read-back: passed',
    'policy update/read-back and omission: passed',
    'policy list: passed',
    'policy delete/absence: passed',
]
ORACLE_MARKER = 'PowerShell 8.1.0 / Go policy read parity: passed'
USER_ASSIGNMENT_MARKERS = [
    'user policy assignment/read-back: passed',
    'user policy clear/restoration: passed',
    'user assignment cleanup: passed',
]
USER_ASSIGNMENT_ORACLE = 'PowerShell 8.1.0 / Go user assignment parity: passed'
GROUP_ASSIGNMENT_MARKERS = [
    'group policy create/read-back: passed',
    'group policy update/read-back: passed',
    'group policy delete/absence: passed',
    'group policy grant/read-back: passed',
    'group assignment cleanup: passed',
]
GROUP_ASSIGNMENT_ORACLE = 'PowerShell 8.1.0 / Go group assignment parity: passed'
TEMPLATE_MARKERS = [
    'template create/read-back and General channel: passed',
    'template update/read-back: passed',
    'template empty description/read-back: passed',
    'template non-default boolean settings/read-back: passed',
    'template explicit false settings/read-back: passed',
    'template list: passed',
    'template delete/absence: passed',
]
TEMPLATE_ORACLE = 'PowerShell 8.1.0 / Go template read parity: passed'
AUDIO_FILE_MARKERS = [
    'audio import: passed',
    'audio get: passed',
    'audio list: passed',
    'audio export round trip: passed',
    'audio delete/soft-delete observation: passed',
]
AUDIO_FILE_ORACLE = 'PowerShell 8.1.0 / Go audio file parity: passed'
SCHEDULE_MARKERS = [
    'schedule range drafts: passed',
    'schedule create: passed',
    'schedule get/list: passed',
    'schedule update/read-back: passed',
    'holiday routes: passed',
    'schedule delete: passed',
]
SCHEDULE_ORACLE = 'PowerShell 8.1.0 / Go schedule parity: passed'
CALL_QUEUE_MARKERS = [
    'call queue missing get: passed',
    'call queue create: passed',
    'call queue get: passed',
    'call queue list: passed',
    'call queue update/read-back: passed',
    'call queue delete: passed',
]
CALL_QUEUE_ORACLE = 'PowerShell 8.1.0 / Go call queue parity: passed'
CALL_TEMPLATE_MARKERS = [
    'call template create/read-back: passed',
    'call template update/read-back: passed',
    'call template list: passed',
    'call template delete/absence: passed',
]
CALL_TEMPLATE_ORACLE = 'PowerShell 8.1.0 / Go call template parity: passed'
MAINLINE_ATTENDANT_MARKERS = [
    'spam detection template create/update/read-back: passed',
    'appointment booking flow create/update/read-back: passed',
    'question answer flow create/indexing/update/read-back: passed',
    'mainline attendant flow list/filter: passed',
    'spam detection template delete/absence: passed',
    'appointment booking flow delete/absence: passed',
    'question answer flow delete/absence: passed',
]
MAINLINE_ATTENDANT_ORACLE = 'PowerShell 8.1.0 / Go mainline attendant parity: passed'
AI_AGENT_MARKERS = [
    'AI agent create: passed',
    'AI agent get/list: passed',
    'AI agent update/read-back: passed',
    'AI agent delete/absence: passed',
]
AI_AGENT_ORACLE = 'PowerShell 8.1.0 / Go AI agent parity: passed'
AUTO_ATTENDANT_MARKERS = [
    'auto attendant create: passed',
    'auto attendant get/status: passed',
    'auto attendant list: passed',
    'auto attendant update/read-back: passed',
    'auto attendant refresh: passed',
    'auto attendant delete: passed',
]
AUTO_ATTENDANT_ORACLE = 'PowerShell 8.1.0 / Go auto attendant parity: passed'
PROOFS = {
    'private-migration-read': (['private migration bound-tenant status read: passed'], None, 0),
    'private-migration-auth': (['private migration client-secret backend read: passed', 'private migration certificate backend read: passed'], 'PowerShell 8.1.0 / Go private migration read parity: passed', 2),
    'targeting-policy-read': (['targeting Global read/list: passed'], 'PowerShell 8.1.0 / Go targeting policy read parity: passed', 1),
    'ext-agent-template': (['EXT agent-template create/read-back: passed', 'EXT agent-template update/read-back: passed',
                            'EXT referenced template update/read-back: passed', 'EXT agent-template independent cleanup: passed'],
                           'PowerShell 8.1.0 / Go EXT agent-template parity: passed', 3),
    'ext-integration': (['integrated EXT generic-to-typed read: passed', 'integrated EXT typed-to-generic update: passed',
                         'integrated EXT generic replacement/read-back: passed', 'integrated EXT independent cleanup: passed'],
                        'PowerShell 8.1.0 / Go integrated EXT parity: passed', 3),
    'call-integration': (['integrated CALL create: passed', 'integrated CALL identity read-back: passed',
                          'integrated CALL update/read-back: passed', 'integrated CALL populated holiday read and nonempty export receipt: passed', 'integrated CALL cleanup: passed'],
                         'PowerShell 8.1.0 / Go integrated CALL parity: passed', 2),
    'owned-crud': (PROOF_MARKERS, ORACLE_MARKER, 2),
    'owned-update-management-crud': (PROOF_MARKERS + ['update-management DateTime update/read-back: passed','update-management list edit/read-back: passed','update-management list clear/read-back: passed'], ORACLE_MARKER, 5),
    'owned-template-permission-populated-crud': (PROOF_MARKERS + ['policy hidden-list edit/read-back: passed','policy hidden-list clear/read-back: passed'], ORACLE_MARKER, 4),
    'owned-notification-crud': (PROOF_MARKERS + ['notification explicit-null update/read-back: passed'], ORACLE_MARKER, 3),
    'owned-shared-calling-populated-crud': (PROOF_MARKERS + ['shared calling populated list edit/clear: passed'], ORACLE_MARKER, 4),
    'owned-compliance-recording-crud': (PROOF_MARKERS + ['application rejection and absence: passed'], ORACLE_MARKER, 2),
    'user-assignment': (USER_ASSIGNMENT_MARKERS, USER_ASSIGNMENT_ORACLE, 3),
    'group-assignment': (GROUP_ASSIGNMENT_MARKERS, GROUP_ASSIGNMENT_ORACLE, 6),
    # Grant of a service built-in instance (no public New/Remove): no owned policy.
    'media-logging-group-grant': (['group policy grant/read-back: passed', 'group policy delete/absence: passed', 'group assignment cleanup: passed'],
                                  'PowerShell 8.1.0 / Go media logging group grant parity: passed', 3),
    'template-crud': (TEMPLATE_MARKERS, TEMPLATE_ORACLE, 10),
    'audio-file-lifecycle': (AUDIO_FILE_MARKERS, AUDIO_FILE_ORACLE, 1),
    'schedule-lifecycle': (SCHEDULE_MARKERS, SCHEDULE_ORACLE, 3),
    'call-queue-lifecycle': (CALL_QUEUE_MARKERS, CALL_QUEUE_ORACLE, 1),
    'call-template-lifecycle': (CALL_TEMPLATE_MARKERS, CALL_TEMPLATE_ORACLE, 1),
    'auto-recording-denial': (['auto recording create denial: verified', 'auto recording missing-template writes: passed'], None, 0),
    'mainline-attendant-lifecycle': (MAINLINE_ATTENDANT_MARKERS, MAINLINE_ATTENDANT_ORACLE, 1),
    'ai-agent-lifecycle': (AI_AGENT_MARKERS, AI_AGENT_ORACLE, 1),
    'auto-attendant-lifecycle': (AUTO_ATTENDANT_MARKERS, AUTO_ATTENDANT_ORACLE, 1),
    'populated-template-access': (['native populated-list create denial: verified', 'populated-list comparison cleanup: passed'], 'PowerShell 8.1.0 / Go populated-list authorization parity: passed', 1),
    'configuration-update': (['configuration update/read-back and omission: passed', 'configuration restoration/read-back: passed'], 'PowerShell 8.1.0 / Go configuration read parity: passed', 3),
    'voicemail-ps-control': (['PowerShell voicemail original-pair no-op/read-back: passed', 'PowerShell voicemail Boolean update/read-back: passed', 'PowerShell voicemail original-pair restoration/read-back: passed'], 'PowerShell control / SDK read comparison: passed', 4),
    'generic-configuration-lifecycle': (['configuration create/read-back: passed', 'configuration set/read-back: passed', 'configuration remove/absence: passed'], 'PowerShell 8.1.0 / Go generic configuration parity: passed', 1),
}
# Publish fixed assertion text only. HTTP payloads and dynamic fixture names
# remain private even when a test fails.
FAILURE_REASONS = (
    'configuration AllowOrganizationTab original must be true; update refused',
    'configuration EduGenerativeAIEnhancements original must be Enabled; update refused',
    'readable original application meeting setting required; update refused',
    'application meeting scenario requires an explicitly empty original allow-list',
    'application meeting update failed; recovery intent retained',
    'teams client configuration update failed; restoration intent retained',
    'teams education configuration update failed; restoration intent retained',
    'integrated holiday visualization category: response-error',
    'integrated holiday visualization category: zero-records',
    'integrated holiday visualization category: multiple-records',
    'integrated holiday visualization category: missing-record',
    'integrated holiday visualization category: zero-ranges',
    'integrated holiday visualization category: multiple-ranges',
    'integrated holiday visualization category: empty-date-values',
    'integrated holiday visualization category: equivalent-iso-format',
    'integrated holiday visualization category: different-iso-boundary',
    'integrated holiday visualization category: offset-date-format',
    'integrated holiday visualization category: day-first-date-format',
    'integrated holiday visualization category: date-only-format',
    'integrated holiday visualization category: unrecognized-date-format',
    'integrated attendant validation category: duplicate-reference',
    'integrated attendant validation category: duplicate-association',
    'integrated attendant validation category: duplicate-flow',
    'integrated attendant validation category: duplicate-schedule',
    'integrated attendant validation category: schedule-type',
    'integrated attendant validation category: association-priority',
    'integrated attendant validation category: missing-flow',
    'integrated attendant validation category: missing-schedule',
    'integrated attendant validation category: other',
    'integrated attendant validation category: unavailable',
    'read/list comparison: response fields missing',
    'read/list comparison: property sets differ',
    'read/list comparison: identity values differ',
    'read/list comparison: setting or extension values differ',
    'read/list comparison: metadata values differ',
    'read/list metadata: Key.ScopeClass differs',
    'read/list metadata: Key.SchemaId differs',
    'read/list metadata: Key.AuthorityId differs',
    'read/list metadata: Key.DefaultXml.SchemaId differs',
    'read/list metadata: Key.DefaultXml.Data differs',
    'read/list metadata: Key.DefaultXml.ConfigObject differs',
    'read/list metadata: Key.DefaultXml.Signature differs',
    'read/list metadata: Key.DefaultXml.IsModified differs',
    'read/list metadata: Key.XmlRoot differs',
    'read/list metadata: ConfigMetadata differs',
    'read/list metadata: ConfigId differs',

    'pinned federation read oracle failed; no output retained',
    'pinned federation read could not be verified',
    'pinned federation identity differs',
    'PowerShell and Go selected federation settings differ',
    'selected federation read failed',
    'Global federation read/list observations differ',
    'canonical tenant binding required',
    'pinned voicemail read failed; no output retained',
    'pinned voicemail projection unavailable',
    'voicemail Global read/list observations differ',
    'Go and pinned voicemail scalar projections differ',
    'pinned files policy read failed; no output retained',
    'pinned files policy projection unavailable',
    'SDK and PowerShell files policy projections differ',
    'oracle failure stage: module',
    'oracle failure stage: authentication',
    'oracle failure stage: read',
    'oracle failure stage: projection',
    'oracle failure stage: unknown',
    'compiled scalar Global read failed',
    'compiled scalar Global identity differs',
    'compiled scalar Global read/list differ',
    'Go and PowerShell compiled scalar getters differ',
    'Go and PowerShell configuration update getters differ',
    'configuration original Boolean is unavailable; update refused',
    'configuration update or omitted-field preservation did not converge',
    'configuration original Boolean restoration failed',
    'configuration original getter state was not independently restored',
    'pinned mobility policy projection unavailable',
    'SDK and PowerShell mobility policy projections differ',
    'mobility non-default create read-back did not converge',
    'mobility update or omitted-field preservation did not converge',
    'mobility deletion and independent absence were not verified',
    'supported original multi-tenant setting unavailable; update refused',
    'Go and PowerShell multi-tenant configuration getters differ',
    'multi-tenant configuration update failed',
    'multi-tenant configuration update did not persist',
    'multi-tenant original setting restoration failed',
    'multi-tenant original state not independently restored',
    'pinned roaming policy projection unavailable',
    'pinned notification policy projection unavailable',
    'SDK and PowerShell NetworkRoaming policy projections differ',
    'SDK and PowerShell notification policy projections differ',
    'NetworkRoaming non-default create read-back did not converge',
    'NetworkRoaming update or omitted-field preservation did not converge',
    'notification non-default create read-back did not converge',
    'notification update or omitted-field preservation did not converge',
    'notification explicit-null description update failed',
    'notification explicit-null read-back did not converge',
    'pinned personal attendant policy projection unavailable',
    'pinned recording rollout policy projection unavailable',
    'SDK and PowerShell personal attendant policy projections differ',
    'SDK and PowerShell recording rollout policy projections differ',
    'personal attendant non-default create read-back did not converge',
    'personal attendant update or omitted-field preservation did not converge',
    'recording rollout non-default create read-back did not converge',
    'recording rollout update or omitted-field preservation did not converge',
    'recording rollout sparse update included an unbound field',
)


class AcceptanceFailure(ValueError):
    """A diagnostic containing public test/configuration names only."""


def write_json(path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(fd, 'w') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')


def write_private(path, value):
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(fd, 'w') as stream:
        stream.write(value)


SERVICE_ROOT = 'msteams/teams_admin_api'
# Partitions that are not teams_admin_api services: tenant/platform checks and
# Microsoft Graph team resources.
EXTRA_SERVICES = {'platform', 'graph', 'ext_integration', 'call_integration'}
SERVICE_AUTH_METHOD = 'client-secret'
# Each service partition's tests live in their own Go package here.
LAB_ROOT = Path('tests/integration/lab')
# The auth partition loads every credential kind; its tests prove each one.
AUTH_PARTITION_METHOD = 'all'

# Only these reversible configuration scenarios can request consequential
# enablement through a manual dispatch. This is not a generic mutation override.
CONFIGURATION_UPDATES = {
    'TestAccApplicationMeetingConfigurationUpdateRestore': 'application_meeting_configuration',
    'TestAccClientConfigurationUpdateRestore': 'teams_client_configuration',
    'TestAccEducationConfigurationUpdateRestore': 'teams_education_configuration',
    'TestAccVoicemailValidationUpdateRestore': 'online_voicemail_validation_configuration',
}

VOICEMAIL_CERT_JOB = 'voicemail-certificate-write'
VOICEMAIL_SERVICE = 'online_voicemail_validation_configuration'
VOICEMAIL_UPDATE = 'TestAccVoicemailValidationUpdateRestore'
VOICEMAIL_PS_CONTROL = 'TestAccVoicemailValidationPowerShellSetControl'


def manual_configuration_service(test):
    return VOICEMAIL_SERVICE if test == VOICEMAIL_PS_CONTROL else CONFIGURATION_UPDATES.get(test)


def manual_configuration_proof(test):
    return 'voicemail-ps-control' if test == VOICEMAIL_PS_CONTROL else 'configuration-update'


def voicemail_certificate_debug():
    flag = os.environ.get('MSTEAMS_ACC_VOICEMAIL_CERT_DEBUG', '')
    selected = [name for name in re.split(r'[\s,]+', os.environ.get('MSTEAMS_ACC_CONFIGURATION_UPDATES', '').strip()) if name]
    if not flag:
        if os.environ.get('GITHUB_JOB') == VOICEMAIL_CERT_JOB or VOICEMAIL_PS_CONTROL in selected:
            raise AcceptanceFailure('The certificate diagnostic job requires its exact manual selection.')
        return False
    if flag != '1' or os.environ.get('GITHUB_EVENT_NAME') != 'workflow_dispatch' or selected not in ([VOICEMAIL_UPDATE], [VOICEMAIL_PS_CONTROL]):
        raise AcceptanceFailure('Certificate voicemail diagnostics require workflow_dispatch and only the exact voicemail update.')
    return True


def service_auth_method(service):
    return 'certificate' if voicemail_certificate_debug() and service == VOICEMAIL_SERVICE else SERVICE_AUTH_METHOD


def load_registry(here=None):
    return json.loads(((here or HERE) / 'suites.json').read_text())


def is_write(step):
    """Mutating and serialized steps hold the tenant-wide write lock."""
    return bool(step.get('mutation') or step.get('serial'))


def registry_steps(registry, service=None, auth=False):
    """Flatten the registry into ordered steps; each becomes one report."""
    units = []
    if not service:
        section = registry.get('auth', {})
        for step in section.get('steps', []):
            units.append(dict(step, partition='auth', package=step.get('package', section['package']), suite='auth/' + step['id']))
    if not auth:
        for name, entry in registry.get('services', {}).items():
            if service and name != service:
                continue
            for step in entry['steps']:
                units.append(dict(step, partition=name, service=name, package=entry['package'], suite=name + '/' + step['id']))
    return units


def registered_tests(registry):
    return [test for unit in registry_steps(registry) for test in unit['tests']]


def configuration_updates(registry):
    """Validate a manual exact-test selection before credentials or operations."""
    voicemail_certificate_debug()
    values = [name for name in re.split(r'[\s,]+', os.environ.get('MSTEAMS_ACC_CONFIGURATION_UPDATES', '').strip()) if name]
    selected = set(values)
    if not selected:
        return set()
    if len(values) != len(selected) or os.environ.get('GITHUB_EVENT_NAME') != 'workflow_dispatch' or selected - (set(CONFIGURATION_UPDATES) | {VOICEMAIL_PS_CONTROL}):
        raise AcceptanceFailure('Configuration updates require workflow_dispatch and exact allowlisted test names.')
    units = registry_steps(registry)
    for test in selected:
        matches = [unit for unit in units if test in unit['tests']]
        if len(matches) != 1 or matches[0].get('service') != manual_configuration_service(test) or matches[0]['tests'] != [test] or not matches[0].get('configuration_update') or not matches[0].get('mutation') or matches[0].get('proof') != manual_configuration_proof(test) or matches[0].get('journal_entries_per_test') != 1:
            raise AcceptanceFailure('Selected configuration update must retain its exact service, proof and journal binding.')
        if type(matches[0]['journal_entries_per_test']) is not int:
            raise AcceptanceFailure('Selected configuration update journal count must be the exact integer binding.')
    return selected


def configuration_units(units, selected):
    # Manual configuration runs retain read prerequisites and selected mutations
    # only, even if another mutation is later added to the same service partition.
    return [unit for unit in units
            if (not unit.get('configuration_update') or bool(selected) and set(unit['tests']) <= selected)
            and (not selected or not unit.get('mutation') or set(unit['tests']) <= selected)]


def configuration_prerequisites(registry, selected):
    services = {manual_configuration_service(test) for test in selected}
    return {test for unit in registry_steps(registry)
            if not unit.get('mutation') and (unit.get('service') in services
                or unit['partition'] == 'auth' and (not unit.get('when_service') or unit['when_service'] in services))
            for test in unit['tests']}


def service_locked(entry, updates=None):
    return any(is_write(step) for step in configuration_units(entry['steps'], updates or set()))


def validate_registry(registry, root=ROOT):
    """Reject registries that would run steps out of order or unlabelled."""
    auth = registry.get('auth') or {}
    if not auth.get('package') or not auth.get('steps') or any(not step.get('tests') for step in auth['steps']):
        raise AcceptanceFailure('the auth partition needs a package and steps with tests')
    if any(is_write(step) for step in auth['steps']):
        raise AcceptanceFailure('the auth partition must not mutate the tenant')
    for step in auth['steps']:
        package = step.get('package', auth['package'])
        path = Path(package)
        if 'package' in step and (path.is_absolute() or '..' in path.parts or not path.is_relative_to('tests/integration') or not (root / path).is_dir() or not (root / path).resolve().is_relative_to((root / 'tests/integration').resolve())):
            raise AcceptanceFailure('auth step package must remain under tests/integration')
    services = registry.get('services') or {}
    for step in auth['steps']:
        if step.get('when_service') and step['when_service'] not in services:
            raise AcceptanceFailure('auth backend step must name a registered service')
    if not services:
        raise AcceptanceFailure('no acceptance service partitions are registered')
    for name, entry in services.items():
        if name not in EXTRA_SERVICES and not (root / SERVICE_ROOT / name).is_dir():
            raise AcceptanceFailure('acceptance partition is not a teams_admin_api service: ' + name)
        if entry.get('package') != './' + (LAB_ROOT / name).as_posix():
            raise AcceptanceFailure('service partition package must be ./' + (LAB_ROOT / name).as_posix() + ': ' + name)
        ids = [step.get('id') for step in entry.get('steps', [])]
        if not ids or len(ids) != len(set(ids)) or not all(isinstance(i, str) and re.fullmatch(r'[a-z][a-z0-9-]*', i) for i in ids):
            raise AcceptanceFailure('service steps need unique lowercase ids: ' + name)
        writes = [is_write(step) for step in entry['steps']]
        if writes != sorted(writes):
            raise AcceptanceFailure('read-only steps must run before mutating or serialized steps: ' + name)
        for step in entry['steps']:
            if not step.get('tests'):
                raise AcceptanceFailure('service step has no tests: ' + name + '/' + step['id'])
            if step.get('mutation') and (step.get('proof') not in PROOFS or type(step.get('journal_entries_per_test')) is not int
                                         or step['journal_entries_per_test'] < 1):
                raise AcceptanceFailure('mutation step requires explicit checks and journal entry count: ' + name + '/' + step['id'])
            if step.get('configuration_update') and (len(step['tests']) != 1 or manual_configuration_service(step['tests'][0]) != name or not step.get('mutation') or step.get('proof') != manual_configuration_proof(step['tests'][0]) or step.get('journal_entries_per_test') != 1):
                raise AcceptanceFailure('Manual configuration steps must retain an allowlisted test, proof and journal: ' + name)


def check_names(root=ROOT):
    errors = []
    counts = {'unit': 0, 'acceptance': 0}
    acceptance = {}
    for path in root.rglob('*_test.go'):
        if '.git' in path.parts:
            continue
        for name in re.findall(r'^func (Test\w+)\(', path.read_text(), re.M):
            if name == 'TestMain':
                continue
            if not re.fullmatch(r'Test(?:Unit|Acc)(?:[A-Z0-9_]\w*)?', name):
                errors.append(str(path.relative_to(root)))
            else:
                counts['acceptance' if name.startswith('TestAcc') else 'unit'] += 1
                if name.startswith('TestAcc'):
                    acceptance[name] = path.parent.relative_to(root)
    if errors:
        raise AcceptanceFailure('test names must start TestUnit or TestAcc: ' + ', '.join(sorted(set(errors))))
    if root == ROOT:
        registry = load_registry()
        validate_registry(registry, root)
        selected = registered_tests(registry)
        pending = json.loads((HERE / 'pending.json').read_text())
        if len(selected) != len(set(selected)) or set(selected) & set(pending) or set(selected) | set(pending) != set(acceptance):
            raise AcceptanceFailure('every TestAcc must have one CI step or an explicit pending disposition')
        if any(not entry.get('reason') or not (ROOT / entry['file']).is_file() for entry in pending.values()):
            raise AcceptanceFailure('pending acceptance requires an existing test file and a concrete reason')
        moved = sorted(test for test, entry in pending.items() if Path(entry['file']).parent != acceptance[test])
        if moved:
            raise AcceptanceFailure('pending acceptance file must define the test: ' + ', '.join(moved))
        stray = sorted(path.name for path in (root / LAB_ROOT).glob('*.go'))
        if stray:
            raise AcceptanceFailure('lab tests belong in a service package under ' + LAB_ROOT.as_posix() + ': ' + ', '.join(stray))
        misplaced = sorted(test for unit in registry_steps(registry) for test in unit['tests']
                           if Path(unit['package']) != acceptance[test])
        if misplaced:
            raise AcceptanceFailure('registered TestAcc must be defined in its partition package: ' + ', '.join(misplaced))
        selected_skips(registry)
    return counts


def selected_skips(registry, args=None):
    """Resolve exact test names before starting any tenant operation."""
    path = HERE / 'skips.json'
    skipped = json.loads(path.read_text()) if path.exists() else {}
    known = set(registered_tests(registry))
    updates = configuration_updates(registry)
    if not isinstance(skipped, dict):
        raise AcceptanceFailure('Acceptance skips must map exact TestAcc names to public reasons.')

    def names(option, variable):
        values = list(getattr(args, option, None) or [])
        values += re.split(r'[\s,]+', os.environ.get(variable, '').strip())
        result = {value for value in values if value}
        if any(not re.fullmatch(r'TestAcc[A-Za-z0-9_]+', value) for value in result) or result - known:
            raise AcceptanceFailure('Acceptance skip/include selections must name existing registered TestAcc tests exactly.')
        return result

    def reason_valid(reason):
        return isinstance(reason, str) and bool(reason.strip()) and len(reason) <= 500 and not any(ord(char) < 32 for char in reason)

    if set(skipped) - known or any(not reason_valid(reason) for reason in skipped.values()):
        raise AcceptanceFailure('Each configured acceptance skip needs a registered TestAcc name and a public single-line reason.')
    excluded = names('skip_test', 'MSTEAMS_ACC_SKIP_TESTS')
    included = names('include_test', 'MSTEAMS_ACC_INCLUDE_TESTS')
    if included & (set(CONFIGURATION_UPDATES) | {VOICEMAIL_PS_CONTROL}) - updates or excluded & updates:
        raise AcceptanceFailure('Use the exact manual configuration update selection; selected updates cannot be skipped.')
    included |= updates
    if excluded & included or included - set(skipped):
        raise AcceptanceFailure('Include only configured skipped tests; do not both skip and include a test.')
    reason = getattr(args, 'skip_reason', None) or os.environ.get('MSTEAMS_ACC_SKIP_REASON', '')
    if excluded and not reason_valid(reason):
        raise AcceptanceFailure('Selective acceptance skips require --skip-reason or MSTEAMS_ACC_SKIP_REASON with a public single-line reason.')
    for test in included:
        del skipped[test]
    skipped.update({test: reason.strip() for test in excluded})
    if updates and configuration_prerequisites(registry, updates) & set(skipped):
        raise AcceptanceFailure('Manual configuration read and authentication prerequisites cannot be skipped; explicitly include configured skips.')
    return skipped


def report_matches_selection(report, suite, skipped):
    tests = report.get('tests', [])
    expected = suite.get('tests', [])
    if [test.get('name') for test in tests] != expected:
        return False
    for test in tests:
        reason = skipped.get(test['name'])
        if reason is not None:
            if test.get('outcome') != 'skip' or test.get('skip_reason') != reason:
                return False
        elif test.get('outcome') != 'pass' or 'skip_reason' in test:
            return False
    outcome = 'skipped' if all(test in skipped for test in expected) else 'passed'
    return bool(expected) and report.get('outcome') == outcome


def user_fixture(values):
    try:
        fixture = json.loads(values['USER_FIXTURE_JSON'])
        valid = (set(fixture) == {'tenant_id', 'user_id', 'user_principal_name', 'display_name'}
                 and fixture['tenant_id'].lower() == values['TENANT_ID'].lower()
                 and re.fullmatch(r'[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}', fixture['user_id'])
                 and re.fullmatch(r'go-sdk-msteams-acceptance@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}', fixture['user_principal_name'])
                 and fixture['display_name'] == 'go-sdk-msteams acceptance user')
    except (ValueError, TypeError, AttributeError, KeyError):
        valid = False
    if not valid:
        raise AcceptanceFailure('Invalid repository Actions secret: MSTEAMS_LAB_USER_FIXTURE_JSON')
    return fixture


def group_fixture(values):
    try:
        fixture = json.loads(values['GROUP_FIXTURE_JSON'])
        valid = (set(fixture) == {'tenant_id', 'group_id', 'display_name', 'mail_nickname',
                                 'security_enabled', 'mail_enabled', 'role_assignable', 'empty_membership_verified'}
                 and fixture['tenant_id'].lower() == values['TENANT_ID'].lower()
                 and re.fullmatch(r'[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}', fixture['group_id'])
                 and fixture['display_name'] == 'go-sdk-msteams acceptance policy group'
                 and fixture['mail_nickname'] == 'go-sdk-msteams-acceptance-policy'
                 and fixture['security_enabled'] is True and fixture['mail_enabled'] is False
                 and fixture['role_assignable'] is False and fixture['empty_membership_verified'] is True)
    except (ValueError, TypeError, AttributeError, KeyError):
        valid = False
    if not valid:
        raise AcceptanceFailure('Invalid repository Actions secret: MSTEAMS_LAB_GROUP_FIXTURE_JSON')
    return fixture


def shared_calling_fixture(tenant_id, raw):
    try:
        fixture = json.loads(raw)
        numbers = fixture['emergency_numbers']
        valid = (set(fixture) == {'tenant_id', 'resource_account_id', 'emergency_numbers'}
                 and fixture['tenant_id'].lower() == tenant_id.lower()
                 and re.fullmatch(r'[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}', fixture['resource_account_id'])
                 and isinstance(numbers, list) and len(numbers) >= 2
                 and all(isinstance(number, str) and re.fullmatch(r'\+[1-9][0-9]{1,14}', number) for number in numbers)
                 and len(set(numbers)) == len(numbers))
    except (ValueError, TypeError, AttributeError, KeyError):
        valid = False
    if not valid:
        raise AcceptanceFailure('Invalid optional repository Actions secret: MSTEAMS_LAB_SHARED_CALLING_FIXTURE_JSON')
    return fixture


def auth_method():
    mode = os.environ.get('MSTEAMS_LAB_AUTH_METHOD', SERVICE_AUTH_METHOD)
    if mode not in {'certificate', 'client-secret', AUTH_PARTITION_METHOD}:
        raise ValueError('unsupported acceptance authentication method')
    return mode


def prepare(args):
    if os.environ.get('MSTEAMS_ACC_CONFIGURATION_UPDATES', '').strip() or os.environ.get('MSTEAMS_ACC_VOICEMAIL_CERT_DEBUG') or os.environ.get('GITHUB_JOB') == VOICEMAIL_CERT_JOB:
        registry = load_registry()
        selected_services(registry)
        selected_skips(registry, args)
        if voicemail_certificate_debug() and (os.environ.get('GITHUB_JOB') not in {'auth', 'auth-voicemail', VOICEMAIL_CERT_JOB} or auth_method() != AUTH_PARTITION_METHOD):
            raise AcceptanceFailure('Certificate diagnostic credentials belong only to the selected credential-owning jobs with all-method preparation.')
    # Ordinary services receive only the secret. Existing auth jobs and the
    # exact gated certificate diagnostic job own all-method preparation.
    keys = ['TENANT_ID', 'CLIENT_ID', 'CLIENT_SECRET', 'RECOVERY_CERTIFICATE_PEM', 'CALL_HOLD_AUDIO_FILE_ID', 'USER_FIXTURE_JSON', 'GROUP_FIXTURE_JSON']
    if auth_method() != SERVICE_AUTH_METHOD:
        keys[3:3] = ['CERTIFICATE_PEM', 'PRIVATE_KEY_PEM']
    values = {key: os.environ.get('MSTEAMS_LAB_' + key, '') for key in keys}
    missing = ['MSTEAMS_LAB_' + key for key, value in values.items() if not value.strip()]
    if missing:
        raise AcceptanceFailure('Missing repository Actions secrets: ' + ', '.join(missing))
    if not re.fullmatch(r'(?:[0-9a-fA-F]{32}|[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12})', values['CALL_HOLD_AUDIO_FILE_ID']):
        raise AcceptanceFailure('Invalid repository Actions secret: MSTEAMS_LAB_CALL_HOLD_AUDIO_FILE_ID')
    fixture = user_fixture(values)
    group = group_fixture(values)
    phone_json = os.environ.get('MSTEAMS_LAB_SHARED_CALLING_FIXTURE_JSON', '')
    phone = shared_calling_fixture(values['TENANT_ID'], phone_json) if phone_json else None
    base = Path(os.environ['RUNNER_TEMP']).resolve()
    private = Path(tempfile.mkdtemp(prefix='msteams-acceptance-', dir=base))
    certificate = private / 'certificate.pem'
    key = private / 'private-key.pem'
    if 'CERTIFICATE_PEM' in values:
        write_private(certificate, values['CERTIFICATE_PEM'])
        write_private(key, values['PRIVATE_KEY_PEM'])
    write_private(private / 'recovery-certificate.pem', values['RECOVERY_CERTIFICATE_PEM'])
    write_json(private / 'user-fixture.json', fixture)
    write_json(private / 'group-fixture.json', group)
    if phone is not None:
        write_json(private / 'shared-calling-fixture.json', phone)
    write_json(private / 'identity.json', {
        'tenant_id': values['TENANT_ID'], 'client_id': values['CLIENT_ID'],
        'client_secret': values['CLIENT_SECRET'],
        'call_hold_audio_file_id': values['CALL_HOLD_AUDIO_FILE_ID'],
        'certificate_file': str(certificate), 'private_key_file': str(key),
    })
    # Publish paths early so finalization also runs after a download/import failure.
    with Path(os.environ['GITHUB_ENV']).open('a') as stream:
        stream.write('MSTEAMS_LAB_PRIVATE_DIRECTORY=' + str(private) + '\n')
    spec = importlib.util.spec_from_file_location('acceptance_powershell', HERE / 'powershell.py')
    powershell = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(powershell)
    cache = getattr(args, 'cache_directory', None)
    cached = cache is not None and (cache / 'gallery.xml').is_file() and (cache / 'module.zip').is_file()
    metadata = args.metadata or (cache / 'gallery.xml' if cached else private / 'gallery.xml')
    archive = args.archive or (cache / 'module.zip' if cached else private / 'module.zip')
    if not args.metadata and not cached:
        powershell.fetch(f"{powershell.GALLERY}/api/v2/Packages(Id='MicrosoftTeams',Version='{powershell.VERSION}')", metadata, 1024 * 1024)
    if not args.archive and not cached:
        powershell.fetch(f'{powershell.GALLERY}/api/v2/package/MicrosoftTeams/{powershell.VERSION}', archive)
    # A cached download is only a transport optimisation: the pinned checksum
    # is verified on every run before the module is extracted.
    info = powershell.gallery_metadata(metadata.read_bytes(), powershell.VERSION)
    powershell.verify_archive(archive, info, powershell.PIN)
    if cache is not None and not cached:
        cache.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(metadata, cache / 'gallery.xml')
        shutil.copyfile(archive, cache / 'module.zip')
    powershell.extract_archive(archive, private / 'module')
    print(f'Repository secrets loaded: {len(values)}. MicrosoftTeams 8.1.0 checksum verified.', flush=True)


@functools.cache
def assertion_reasons(root=ROOT):
    """Retain checked-in assertion literals, never their format arguments."""
    reasons = set(FAILURE_REASONS)
    # Shared lab helpers live in ordinary .go files under tests/; their fixed
    # assertion text is as public as the text in the _test.go files.
    paths = set(root.rglob('*_test.go')) | set((root / 'tests').rglob('*.go'))
    for path in sorted(paths):
        if '.git' in path.parts:
            continue
        for literal in re.findall(r'\bt\.(?:Fatalf?|Errorf?)\(\s*("(?:[^"\\]|\\.)*")', path.read_text()):
            try:
                prefix = json.loads(literal).split('%', 1)[0].strip()
            except ValueError:
                continue
            if 8 <= len(prefix) <= 240 and not any(char in prefix for char in '\r\n'):
                reasons.add(prefix)
    return tuple(sorted(reasons, key=lambda value: (-len(value), value)))


def migration_diagnostic(output):
    marker = '[DEBUG-migration366] '
    if marker not in output:
        return None
    raw = output.split(marker, 1)[1].strip()
    if len(raw) > 4096:
        return None
    flags = {'route_match', 'authorization_present', 'jwt_parsed', 'audience_match',
             'tenant_match', 'client_match', 'issuer_match', 'time_valid', 'app_claim',
             'roles_present', 'directory_roles_present', 'scopes_present'}
    try:
        value = json.loads(raw)
        if (set(value) != flags | {'method', 'status', 'body_kind', 'challenge', 'token_format'}
                or any(type(value[key]) is not bool for key in flags)
                or value['method'] not in {'certificate', 'client-secret'}
                or value['token_format'] not in {'opaque', 'signed', 'encrypted', 'other'}
                or type(value['status']) is not int or not (value['status'] == 0 or 100 <= value['status'] <= 599)
                or value['body_kind'] not in {'unspecified', 'json', 'html', 'text', 'other'}
                or value['challenge'] not in {'missing', 'other', 'invalid_token', 'insufficient_claims', 'insufficient_scope'}):
            return None
    except (ValueError, TypeError, KeyError):
        return None
    return value


def migration_backend_diagnostic(output):
    marker = '[DEBUG-migration366-response] '
    if marker not in output:
        return None
    raw = output.split(marker, 1)[1].strip()
    if len(raw) > 1024:
        return None
    try:
        value = json.loads(raw)
        if (set(value) != {'method', 'category', 'aadsts_code', 'idx_code'}
                or value['method'] not in {'certificate', 'client-secret'}
                or value['category'] not in {'other', 'empty', 'oversized', 'app-only-unsupported', 'user-context',
                                             'audience', 'issuer', 'expired', 'authorization', 'token', 'unauthorized',
                                             'token-decryption', 'token-signature', 'token-format'}
                or type(value['idx_code']) is not int or not 0 <= value['idx_code'] <= 99999
                or type(value['aadsts_code']) is not int
                or not (value['aadsts_code'] == 0 or 10000 <= value['aadsts_code'] <= 99999999)):
            return None
    except (ValueError, TypeError, KeyError):
        return None
    return value


def migration_identity_inventory(output):
    marker = '[DEBUG-migration366-inventory] '
    if marker not in output:
        return None
    raw = output.split(marker, 1)[1].strip()
    if len(raw) > 4096:
        return None
    flags = {'metadata_available', 'account_enabled', 'directory_roles_available',
             'teams_administrator_present', 'teams_administrator_tenant_wide',
             'app_roles_available', 'skype_resource_available', 'skype_assignment_known',
             'skype_app_role_present', 'delegated_grants_available',
             'skype_delegated_grant_known', 'skype_delegated_grant_present',
             'graph_resource_available', 'organization_read_all_known', 'organization_read_all_present',
             'application_manifest_available', 'configured_skype_resource_present'}
    statuses = {'metadata_status', 'directory_roles_status', 'app_roles_status', 'skype_resource_status', 'delegated_grants_status', 'graph_resource_status', 'application_manifest_status'}
    try:
        value = json.loads(raw)
        if (set(value) != flags | statuses | {'method'}
                or value['method'] not in {'certificate', 'client-secret'}
                or any(type(value[key]) is not bool for key in flags)
                or any(type(value[key]) is not int or not (value[key] == 0 or 100 <= value[key] <= 599) for key in statuses)):
            return None
        for prefix in ('metadata', 'directory_roles', 'app_roles', 'skype_resource', 'delegated_grants', 'graph_resource', 'application_manifest'):
            if value[prefix + '_available'] and value[prefix + '_status'] != 200:
                return None
        if (not value['metadata_available'] and any(value[key] for key in flags - {'metadata_available'})
                or not value['directory_roles_available'] and (value['teams_administrator_present'] or value['teams_administrator_tenant_wide'])
                or value['teams_administrator_tenant_wide'] and not value['teams_administrator_present']
                or value['skype_assignment_known'] != (value['skype_resource_available'] and value['app_roles_available'])
                or value['skype_app_role_present'] and not value['skype_assignment_known']
                or value['skype_delegated_grant_known'] != (value['skype_resource_available'] and value['delegated_grants_available'])
                or value['skype_delegated_grant_present'] and not value['skype_delegated_grant_known']
                or value['organization_read_all_known'] != (value['graph_resource_available'] and value['app_roles_available'])
                or value['organization_read_all_present'] and not value['organization_read_all_known']
                or value['configured_skype_resource_present'] and not value['application_manifest_available']):
            return None
    except (ValueError, TypeError, KeyError):
        return None
    return value


def migration_audience_probe(output):
    marker = '[DEBUG-migration366-audience] '
    if marker not in output:
        return None
    raw = output.split(marker, 1)[1].strip()
    if len(raw) > 1024:
        return None
    try:
        value = json.loads(raw)
        if (set(value) != {'method', 'variant', 'acquired', 'status', 'category', 'aadsts_code', 'idx_code'}
                or value['variant'] not in {'templates', 'skype-admin'}
                or type(value['acquired']) is not bool
                or type(value['status']) is not int or not (value['status'] == 0 or 100 <= value['status'] <= 599)):
            return None
        backend = {key: value[key] for key in ('method', 'category', 'aadsts_code', 'idx_code')}
        if value['category'] == 'not-read':
            backend['category'] = 'other'
        if migration_backend_diagnostic('[DEBUG-migration366-response] ' + json.dumps(backend)) is None:
            return None
        if (not value['acquired'] and (value['status'] != 0 or value['category'] != 'not-read')
                or value['category'] == 'not-read' and (value['aadsts_code'] != 0 or value['idx_code'] != 0)):
            return None
    except (ValueError, TypeError, KeyError):
        return None
    return value


def voicemail_set_diagnostic(output):
    marker = '[DEBUG-voicemail185-set-read] '
    if marker not in output:
        return None
    raw = output.split(marker, 1)[1].strip()
    if len(raw) > 2048:
        return None
    flags = {'get_headers_match', 'set_headers_match', 'patch_blocked', 'patch_route_match', 'patch_headers_match',
             'patch_body_shape_match', 'unexpected_write_blocked', 'unexpected_route_blocked'}
    try:
        value = json.loads(raw)
        if (set(value) != flags | {'method', 'get_status', 'set_get_status', 'category', 'policy_rp_code'}
                or value['method'] not in {'certificate', 'client-secret'}
                or any(type(value[key]) is not bool for key in flags)
                or any(type(value[key]) is not int or not (value[key] == 0 or 100 <= value[key] <= 599) for key in ('get_status', 'set_get_status'))
                or value['category'] not in {'not-read', 'ok', 'empty', 'oversized', 'other', 'authorization', 'token', 'capability'}
                or type(value['policy_rp_code']) is not int or value['policy_rp_code'] not in {0, 40003, 40301}
                or value['patch_blocked'] and (value['set_get_status'] != 200 or not value['patch_route_match'])
                or value['patch_body_shape_match'] and not value['patch_blocked']
                or value['patch_headers_match'] and not value['patch_blocked']
                or value['category'] == 'ok' and value['set_get_status'] != 200):
            return None
    except (ValueError, TypeError, KeyError):
        return None
    return value


def voicemail_write_diagnostic(output):
    marker = '[DEBUG-voicemail185-write] '
    if marker not in output:
        return None
    raw = output.split(marker, 1)[1].strip()
    if len(raw) > 1024:
        return None
    try:
        value = json.loads(raw)
        if (set(value) != {'method', 'status', 'body_kind', 'category', 'policy_rp_code', 'aadsts_code', 'idx_code'}
                or value['method'] not in {'certificate', 'client-secret'}
                or type(value['status']) is not int or not (value['status'] == 0 or 100 <= value['status'] <= 599)
                or value['body_kind'] not in {'empty', 'oversized', 'json', 'html', 'text'}
                or value['category'] not in {'authorization', 'read-only', 'licence', 'feature-flag', 'invalid-field', 'token', 'other'}
                or type(value['policy_rp_code']) is not int or value['policy_rp_code'] not in {0, 40003, 40301}
                or type(value['aadsts_code']) is not int or not (value['aadsts_code'] == 0 or 10000 <= value['aadsts_code'] <= 99999999)
                or type(value['idx_code']) is not int or not 0 <= value['idx_code'] <= 99999
                or value['body_kind'] in {'empty', 'oversized'} and (value['category'] != 'other' or any(value[key] for key in ('policy_rp_code', 'aadsts_code', 'idx_code')))):
            return None
    except (ValueError, TypeError, KeyError):
        return None
    return value


def voicemail_ps_control_diagnostic(output):
    marker = '[DEBUG-voicemail185-ps-control] '
    if marker not in output:
        return None
    raw = output.split(marker, 1)[1].strip()
    if len(raw) > 2048:
        return None
    try:
        value = json.loads(raw)
        if (set(value) != {'action', 'success', 'stage', 'status', 'category', 'policy_rp_code', 'aadsts_code', 'idx_code', 'sdk_update_qualified'}
                or value['sdk_update_qualified'] is not False or type(value['success']) is not bool
                or value['action'] not in {'read', 'noop', 'toggle', 'restore', 'preflight'}
                or value['stage'] not in {'unknown', 'module', 'identity', 'authentication', 'metadata', 'read', 'precondition', 'set', 'confirmation', 'complete'}
                or value['category'] not in {'other', 'authorization', 'read-only', 'licence', 'feature-flag', 'invalid-field', 'token', 'unsupported-null-binding'}
                or type(value['status']) is not int or not (value['status'] == 0 or 100 <= value['status'] <= 599)
                or type(value['policy_rp_code']) is not int or value['policy_rp_code'] not in {0, 40003, 40301}
                or type(value['aadsts_code']) is not int or not (value['aadsts_code'] == 0 or 10000 <= value['aadsts_code'] <= 99999999)
                or type(value['idx_code']) is not int or not 0 <= value['idx_code'] <= 99999
                or value['success'] and value['stage'] != 'complete'
                or value['category'] == 'unsupported-null-binding' and (value['success'] or value['status'] or value['policy_rp_code'] or value['aadsts_code'] or value['idx_code'])):
            return None
    except (ValueError, TypeError, KeyError):
        return None
    return value


def evaluate(events, expected, process_exit, require_crud=False, proof=None, expected_children=None):
    proof = proof or ('owned-crud' if require_crud else None)
    proof_markers, oracle_marker, oracle_count = PROOFS[proof] if proof else ([], None, 0)
    outcomes = {}
    markers = {name: [] for name in expected}
    child_counts = {'pass': 0, 'fail': 0, 'skip': 0}
    http_statuses = {name: [] for name in expected}
    service_codes = {name: [] for name in expected}
    failure_reasons = {name: set() for name in expected}
    auth_diagnostics = {name: [] for name in expected}
    backend_diagnostics = {name: [] for name in expected}
    identity_inventories = {name: [] for name in expected}
    audience_probes = {name: [] for name in expected}
    voicemail_diagnostics = {name: [] for name in expected}
    voicemail_write_diagnostics = {name: [] for name in expected}
    voicemail_ps_diagnostics = {name: [] for name in expected}
    reasons = assertion_reasons()
    child_results = {name + '/' + child: None for name, children in (expected_children or {}).items() for child in children}
    child_markers = {name: [] for name in child_results}
    for event in events:
        test = event.get('Test', '')
        action = event.get('Action')
        if test in child_results and action in {'pass', 'fail', 'skip'}:
            child_results[test] = action
        if test in expected and action in {'pass', 'fail', 'skip'}:
            outcomes[test] = action
        if '/' in test and test.split('/', 1)[0] in expected and action in child_counts:
            child_counts[action] += 1
        owner = test.split('/', 1)[0]
        if owner in http_statuses and action == 'output':
            if owner == VOICEMAIL_PS_CONTROL:
                diagnostic = voicemail_ps_control_diagnostic(event.get('Output', ''))
                if diagnostic is not None:
                    voicemail_ps_diagnostics[owner].append(diagnostic)
            if owner == 'TestAccVoicemailValidationUpdateRestore':
                diagnostic = voicemail_write_diagnostic(event.get('Output', ''))
                if diagnostic is not None:
                    voicemail_write_diagnostics[owner].append(diagnostic)
            if owner == 'TestAccVoicemailValidationSetPreparationReadOnly':
                diagnostic = voicemail_set_diagnostic(event.get('Output', ''))
                if diagnostic is not None:
                    voicemail_diagnostics[owner].append(diagnostic)
            if owner in {'TestAccPrivateChannelMigrationReadOnly', 'TestAccPrivateChannelMigrationAuthentication'}:
                diagnostic = migration_diagnostic(event.get('Output', ''))
                if diagnostic is not None:
                    auth_diagnostics[owner].append(diagnostic)
                backend = migration_backend_diagnostic(event.get('Output', ''))
                if backend is not None:
                    backend_diagnostics[owner].append(backend)
                inventory = migration_identity_inventory(event.get('Output', ''))
                if inventory is not None:
                    identity_inventories[owner].append(inventory)
                audience_probe = migration_audience_probe(event.get('Output', ''))
                if audience_probe is not None:
                    audience_probes[owner].append(audience_probe)
            http_statuses[owner].extend(int(value) for value in re.findall(r'HTTP (\d{3})\b', event.get('Output', '')))
            service_codes[owner].extend(int(value) for value in re.findall(r'PolicyRP (\d+)\b', event.get('Output', '')))
            matched = next((reason for reason in reasons if reason in event.get('Output', '')), None)
            if matched:
                failure_reasons[owner].add(matched)
        if owner in markers and action == 'output':
            for marker in proof_markers + ([oracle_marker] if oracle_marker else []):
                if marker in event.get('Output', ''):
                    markers[owner].append(marker)
                    if test in child_markers:
                        child_markers[test].append(marker)
    tests = [{'name': name, 'outcome': outcomes.get(name, 'not-run')} for name in expected]
    passed = bool(expected) and len(set(expected)) == len(expected) and process_exit == 0
    passed = passed and all(item['outcome'] == 'pass' for item in tests) and not child_counts['skip'] and not child_counts['fail']
    passed = passed and all(value == 'pass' for value in child_results.values())
    if proof:
        passed = passed and all(all(marker in markers[name] for marker in proof_markers) and markers[name].count(oracle_marker) == oracle_count for name in expected)
    child_checks = {}
    if proof and expected_children:
        for name, seen in child_markers.items():
            count = len(expected_children[name.split('/', 1)[0]])
            child_checks[name] = (oracle_count % count == 0 and all(marker in seen for marker in proof_markers)
                                  and seen.count(oracle_marker) == oracle_count // count)
        passed = passed and all(child_checks.values())
    return {
        'outcome': 'passed' if passed else 'failed', 'tests': tests,
        'child_outcomes': child_counts, 'process_exit': process_exit,
        'required_child_outcomes': child_results,
        'required_child_checks': child_checks,
        'http_statuses': {name: sorted(set(values)) for name, values in http_statuses.items() if values},
        'service_error_codes': {name: sorted(set(values)) for name, values in service_codes.items() if values},
        'failure_reasons': {name: sorted(values) for name, values in failure_reasons.items() if values},
        'auth_diagnostics': {name: values for name, values in auth_diagnostics.items() if values},
        'backend_diagnostics': {name: values for name, values in backend_diagnostics.items() if values},
        'identity_inventories': {name: values for name, values in identity_inventories.items() if values},
        'audience_probes': {name: values for name, values in audience_probes.items() if values},
        'voicemail_set_diagnostics': {name: values for name, values in voicemail_diagnostics.items() if values},
        'voicemail_write_diagnostics': {name: values for name, values in voicemail_write_diagnostics.items() if values},
        'voicemail_ps_control_diagnostics': {name: values for name, values in voicemail_ps_diagnostics.items() if values},
        'mutation_assertions_observed': {(name + ': ' if len(expected) > 1 else '') + marker: marker in markers[name] for name in expected for marker in proof_markers},
        'mutation_powershell_comparisons': sum(values.count(oracle_marker) for values in markers.values()) if oracle_marker else 0,
        'mutation_powershell_comparisons_by_test': {name: values.count(oracle_marker) for name, values in markers.items()} if proof else {},
        'expected_powershell_comparisons': oracle_count,
    }


def selected_services(registry):
    """Services the plan job selected, else those named by MSTEAMS_ACC_SERVICES
    (a dispatch rerun), else all."""
    services = registry.get('services', {})
    updates = configuration_updates(registry)
    update_services = {manual_configuration_service(test) for test in updates}
    planned = os.environ.get('MSTEAMS_ACC_PLANNED_SERVICES', '').strip()
    if planned:
        planned_names = json.loads(planned)
        names = set(planned_names)
        if names - set(services):
            raise AcceptanceFailure('Planned acceptance services must name registered service partitions exactly.')
        if updates and (len(planned_names) != len(names) or names != update_services):
            raise AcceptanceFailure('Manual configuration jobs must match the exact selected configuration services.')
        return [name for name in services if name in names]
    names = {value for value in re.split(r'[\s,]+', os.environ.get('MSTEAMS_ACC_SERVICES', '').strip()) if value}
    if names - set(services):
        raise AcceptanceFailure('Acceptance service selections must name registered service partitions exactly.')
    if updates:
        raw_names = [value for value in re.split(r'[\s,]+', os.environ.get('MSTEAMS_ACC_SERVICES', '').strip()) if value]
        if len(raw_names) != len(names) or names and names != update_services:
            raise AcceptanceFailure('Manual configuration service selection must match the selected update tests.')
        return [name for name in services if name in update_services]
    return [name for name in services if not names or name in names]


# A pull request that changes any of these runs every service partition:
# they are shared by all clients, lab tests or tenant setup.
SHARED_PATTERNS = [re.compile(pattern) for pattern in [
    r'^go\.(mod|sum)$',
    r'^tools/acceptance/powershell\.py$',
    r'^internal/',
    r'^tests/integration/(auth|lab/internal)/',
    r'^msteams/[^/]+\.go$',
    r'^msteams/(auth|client|config|capabilities|internal)/',
    r'^msteams/[^/]+/(?!services\.go$)[^/]+\.go$',
    r'^msteams/[^/]+/(internal|policy)/',
]]


def changed_services(registry, files, base_registry, references=None):
    """The service partitions a pull request touches.

    A service is touched by a change to its lab test package, an SDK package
    of the same name, its suites.json entry, or a PowerShell oracle script its
    lab tests reference. A shared change (SHARED_PATTERNS) touches every
    service; unit test files in shared packages and acceptance workflow edits
    do not (the always-run auth partition exercises the partition steps).
    ci.py, docs and services.go wiring changes touch none: unit tests
    cover them, and pushes to main still run every partition."""
    services = registry.get('services', {})
    if any(pattern.search(path) for path in files if not path.endswith('_test.go') for pattern in SHARED_PATTERNS):
        return list(services)
    base_services = base_registry.get('services', {})
    references = references or {}
    oracles = {Path(path).name for path in files if path.startswith('tests/integration/lab/oracle/')}
    selected = []
    for name, entry in services.items():
        package = entry['package'].removeprefix('./').rstrip('/') + '/'
        sdk = re.compile(r'^msteams/[^/]+/' + re.escape(name) + '/')
        if (entry != base_services.get(name)
                or any(path.startswith(package) or sdk.search(path) for path in files)
                or (name == 'ext_integration' and any(
                    path.startswith(prefix + dependency + '/')
                    for path in files for prefix in ('msteams/teams_admin_api/', 'tests/integration/lab/')
                    for dependency in ('configuration_diagnostics', 'teams_feedback_policy', 'ai_agents', 'call_templates')))
                or (name == 'call_integration' and any(
                    path.startswith(prefix + dependency + '/')
                    for path in files for prefix in ('msteams/teams_admin_api/', 'tests/integration/lab/')
                    for dependency in ('auto_attendants', 'schedules')))
                or oracles & set(references.get(name, ()))):
            selected.append(name)
    return selected


def oracle_references(registry):
    """Oracle script names each service's lab test package mentions."""
    references = {}
    scripts = [path.name for path in (ROOT / 'tests/integration/lab/oracle').glob('*.ps1')]
    for name, entry in registry.get('services', {}).items():
        sources = ''.join(path.read_text() for path in (ROOT / entry['package']).glob('*.go'))
        references[name] = [script for script in scripts if script in sources]
    return references


def pull_request_services(registry, base):
    """Services changed between base (the PR merge commit's base parent) and HEAD."""
    def git(*command):
        return subprocess.run(['git', *command], cwd=ROOT, capture_output=True, text=True, check=True).stdout
    files = [line for line in git('diff', '--name-only', base, 'HEAD').splitlines() if line]
    try:
        base_registry = json.loads(git('show', base + ':tools/acceptance/suites.json'))
    except (subprocess.CalledProcessError, json.JSONDecodeError):
        base_registry = {}
    return changed_services(registry, files, base_registry, oracle_references(registry))


def plan(args):
    """Emit the service job matrices: locked and unlocked partitions.

    A pull request (MSTEAMS_ACC_DIFF_BASE set) plans only the services it
    touches, so concurrent PRs don't overflow the tenant-wide lock queue."""
    registry = load_registry()
    validate_registry(registry)
    services = selected_services(registry)
    base = os.environ.get('MSTEAMS_ACC_DIFF_BASE', '').strip()
    if base and not os.environ.get('MSTEAMS_ACC_SERVICES', '').strip():
        changed = set(pull_request_services(registry, base))
        services = [name for name in services if name in changed]
    entries = registry['services']
    updates = configuration_updates(registry)
    runnable_services = [name for name in services if not (voicemail_certificate_debug() and name == VOICEMAIL_SERVICE)]
    outputs = {
        'services': services,
        'services_unlocked': [name for name in runnable_services if not service_locked(entries[name], updates)],
        'services_locked': [name for name in runnable_services if service_locked(entries[name], updates)],
    }
    destination = os.environ.get('GITHUB_OUTPUT')
    for key, value in outputs.items():
        line = key + '=' + json.dumps(value, separators=(',', ':'))
        print(line, flush=True)
        if destination:
            with Path(destination).open('a') as stream:
                stream.write(line + '\n')
    return 0



EXT_FIXTURE_LABELS = {
    'configuration_diagnostics': {'integration_create_201', 'integration_generic_get'},
    'teams_feedback_policy': {'integration_typed_get', 'integration_replaced_get'},
    'call_templates': {'ext_integration_create', 'ext_integration_create_201'},
    'ai_agents': {'ext_integration_create', 'ext_integration_create_201', 'ext_integration_read'},
}
EXT_FIXTURE_LIMIT = 1 << 20


def ext_fixture_state(root):
    """Observe only four public testdata directories, never private lab data."""
    root = root.resolve()
    state = {}
    total = 0
    for service in EXT_FIXTURE_LABELS:
        directory = root / 'msteams' / 'teams_admin_api' / service / 'testdata'
        if directory.is_symlink() or directory.resolve() != directory:
            raise AcceptanceFailure('EXT fixture source must not traverse symlinks')
        if not directory.exists():
            continue
        for path in directory.iterdir():
            if path.is_symlink() or not path.is_file() or path.stat().st_size > EXT_FIXTURE_LIMIT:
                raise AcceptanceFailure('EXT fixture source must be bounded regular files')
            with path.open('rb') as stream:
                body = stream.read(EXT_FIXTURE_LIMIT + 1)
            if len(body) > EXT_FIXTURE_LIMIT:
                raise AcceptanceFailure('EXT fixture source exceeds file bound')
            total += len(body)
            if total > 16 * EXT_FIXTURE_LIMIT:
                raise AcceptanceFailure('EXT fixture source exceeds aggregate bound')
            state[path.relative_to(root).as_posix()] = body
    return state


def check_ext_fixture_json(body):
    try:
        value = json.loads(body)
    except (ValueError, UnicodeError, RecursionError):
        raise AcceptanceFailure('EXT response fixture is not valid JSON') from None
    if not isinstance(value, (dict, list)):
        raise AcceptanceFailure('EXT response fixture must be an object or collection')
    guid = re.compile(r'(?i)[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}')
    email = re.compile(r'[\w.+-]+@[\w.-]+\.[a-zA-Z]{2,}')
    def check(node, key=''):
        if isinstance(node, dict):
            for name, child in node.items():
                check(child, name)
        elif isinstance(node, list):
            for child in node:
                check(child, key)
        elif isinstance(node, str):
            normalized = re.sub(r'[^a-z]', '', key.lower())
            if any(part in normalized for part in ('password', 'secret', 'token', 'apikey', 'privatekey')) and node not in ('', 'fixture-secret', 'fixture-token'):
                raise AcceptanceFailure('EXT response fixture contains an unsanitized credential field')
            if any(not match.group().lower().startswith('00000000-0000-4000-8000-') for match in guid.finditer(node)) or any(not match.group().endswith('@example.invalid') for match in email.finditer(node)) or (node.startswith('eyJ') and node.count('.') == 2):
                raise AcceptanceFailure('EXT response fixture contains unsanitized private data')
    check(value)


def capture_ext_fixtures(root, report_directory, before, revision):
    """Export only changed, existing-writer sanitized JSON or empty receipts."""
    after = ext_fixture_state(root)
    changed = {name for name in set(before) | set(after) if before.get(name) != after.get(name)}
    outputs = []
    for name in sorted(changed):
        path = Path(name)
        service = path.parts[2]
        if name not in after or path.stem not in EXT_FIXTURE_LABELS[service] or path.suffix not in ('.json', '.body'):
            raise AcceptanceFailure('Unexpected EXT response fixture output')
        body = after[name]
        if path.suffix == '.body':
            if body:
                raise AcceptanceFailure('EXT non-JSON receipt must be empty')
        else:
            check_ext_fixture_json(body)
        outputs.append((path, body))
    if report_directory.is_symlink():
        raise AcceptanceFailure('EXT fixture report directory must not be a symlink')
    directory = report_directory.resolve() / 'response-fixtures'
    if directory.is_symlink():
        raise AcceptanceFailure('EXT fixture output must not traverse symlinks')
    directory.mkdir(parents=True, exist_ok=True)
    records = []
    for path, body in outputs:
        destination = directory / path.parts[2] / path.name
        if destination.parent.is_symlink() or destination.is_symlink() or destination.parent.resolve() != directory / path.parts[2]:
            raise AcceptanceFailure('EXT fixture output must not traverse symlinks')
        destination.parent.mkdir(exist_ok=True)
        destination.write_bytes(body)
        records.append({'source': path.as_posix(), 'artifact': destination.relative_to(report_directory.resolve()).as_posix(), 'sha256': hashlib.sha256(body).hexdigest(), 'bytes': len(body)})
    write_json(report_directory / 'response-fixtures.json', {'schema_version': 1, 'revision': revision, 'sanitizer': 'labkit.WriteResponseFixture', 'files': records})

def run(args):
    private = Path(os.environ['MSTEAMS_LAB_PRIVATE_DIRECTORY']).resolve()
    registry = load_registry()
    service = getattr(args, 'service', None)
    auth = bool(getattr(args, 'auth', False))
    if auth == bool(service):
        raise ValueError('choose the auth partition or one service partition')
    if service and service not in registry.get('services', {}):
        raise AcceptanceFailure('Unknown acceptance service partition: ' + service)
    units = registry_steps(registry, service=service, auth=auth)
    updates = configuration_updates(registry)
    certificate_debug = voicemail_certificate_debug()
    if certificate_debug and (service and os.environ.get('GITHUB_JOB') != VOICEMAIL_CERT_JOB or os.environ.get('GITHUB_JOB') == VOICEMAIL_CERT_JOB and (auth or service != VOICEMAIL_SERVICE)):
        raise AcceptanceFailure('The certificate voicemail writer must use its exact credential-owning job and service.')
    if updates and service and service not in {manual_configuration_service(test) for test in updates}:
        raise AcceptanceFailure('Manual configuration runs must use a selected service partition.')
    units = configuration_units(units, updates)
    wanted = set(getattr(args, 'step', None) or [])
    if wanted - {unit['id'] for unit in units}:
        raise ValueError('unknown acceptance step')
    if updates and service and wanted and any(unit.get('configuration_update') and unit['id'] in wanted for unit in units):
        if {unit['id'] for unit in units if not unit.get('mutation')} - wanted:
            raise AcceptanceFailure('Manual configuration mutation steps require every service read prerequisite in the same run.')
    units = [unit for unit in units if not wanted or unit['id'] in wanted]
    if auth and not wanted:
        services = set(selected_services(registry))
        units = [unit for unit in units if not unit.get('when_service') or unit['when_service'] in services]
    skipped = selected_skips(registry, args)
    revision = subprocess.run(['git', 'rev-parse', 'HEAD'], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()
    mode = auth_method()
    if auth and mode != AUTH_PARTITION_METHOD:
        raise AcceptanceFailure('The auth partition runs with MSTEAMS_LAB_AUTH_METHOD=all so it can prove every credential kind.')
    if service and mode != service_auth_method(service):
        if certificate_debug:
            raise AcceptanceFailure('The exact voicemail diagnostic writer requires certificate authentication.')
        raise AcceptanceFailure('Service partitions run with client-secret authentication only.')
    fixture_rules = (CALL_RESPONSE_FIXTURES if service == 'call_integration' else
                     {service: POL_RESPONSE_FIXTURES[service]} if service in POL_RESPONSE_FIXTURES else None)
    try:
        fixture_before = (ext_fixture_state(ROOT) if service == 'ext_integration' else
                          response_fixtures.state(ROOT, fixture_rules) if fixture_rules else None)
    except response_fixtures.ExportError as error:
        raise AcceptanceFailure(str(error)) from None
    reports = []
    blocked = False
    for unit in units:
        if unit.get('mutation') and (unit.get('proof') not in PROOFS or type(unit.get('journal_entries_per_test')) is not int or unit['journal_entries_per_test'] < 1):
            raise ValueError('mutation step requires explicit checks and journal entry count')
        active = [test for test in unit['tests'] if test not in skipped]
        env = {key: value for key, value in os.environ.items() if not key.startswith('MSTEAMS_')}
        env.update({
            'MSTEAMS_LAB_READ_ONLY': '1', 'MSTEAMS_LAB_MUTATIONS': '1' if unit.get('mutation') else '0',
            'MSTEAMS_LAB_CONSEQUENTIAL': '1' if unit.get('configuration_update') and active and set(active) <= updates else '0', 'MSTEAMS_LAB_TIMEOUT_SECONDS': '300',
            'MSTEAMS_LAB_IDENTITY_FILE': str(private / 'identity.json'),
            'MSTEAMS_LAB_USER_FIXTURE_FILE': str(private / 'user-fixture.json'),
            'MSTEAMS_LAB_GROUP_FIXTURE_FILE': str(private / 'group-fixture.json'),
            'MSTEAMS_LAB_MODULE_PATH': str(private / 'module'),
            'MSTEAMS_LAB_JOURNAL_DIRECTORY': str(private / 'journals'),
            'MSTEAMS_LAB_POWERSHELL_ORACLE': '1', 'MSTEAMS_LAB_AUTH_METHOD': mode,
            'MSTEAMS_LAB_ACCESS_PROFILE': 'teams-administrator', 'MSTEAMS_LIVE_ACCESS': '1',
        })
        if service == 'ext_integration' or service in POL_RESPONSE_FIXTURES:
            env['MSTEAMS_UPDATE_TESTDATA'] = '1'
        if certificate_debug and unit['tests'] == [VOICEMAIL_PS_CONTROL]:
            env['MSTEAMS_LAB_PS_VOICEMAIL_CONTROL'] = '1'
        if service == 'call_integration':
            env['MSTEAMS_LAB_CAPTURE_HOLIDAY_FIXTURE'] = '1'
        if (private / 'shared-calling-fixture.json').is_file():
            env['MSTEAMS_LAB_SHARED_CALLING_FIXTURE_FILE'] = str(private / 'shared-calling-fixture.json')
        pattern = '^(' + '|'.join(re.escape(test) for test in active) + ')$'
        command = ['go', 'test', '-json', '-count=1', '-race', '-timeout=12m', '-run', pattern, unit['package']]
        previous_journals = set((private / 'journals').glob('*.json'))
        label = unit['suite'].replace('/', '--')
        log = private / (label + '.jsonl')
        events = []
        process_exit = 0
        # A failed earlier step leaves the service in an unknown state, so its
        # later mutations do not start; their tests report not-run.
        started = bool(active) and not (blocked and unit.get('mutation'))
        if started:
            fd = os.open(log, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
            with os.fdopen(fd, 'w') as stream:
                process_exit = subprocess.run(command, cwd=ROOT, env=env, stdout=stream, stderr=subprocess.STDOUT).returncode
            for line in log.read_text().splitlines():
                try:
                    events.append(json.loads(line))
                except ValueError:
                    pass
        children = {test: cases for test, cases in unit.get('children', {}).items() if test in active}
        report = evaluate(events, active, process_exit, proof=unit.get('proof'), expected_children=children)
        if not active:
            report['outcome'] = 'skipped'
        elif not started:
            report['blocked_by_earlier_step'] = True
        outcomes = {test['name']: test for test in report['tests']}
        report['tests'] = [outcomes[test] if test in outcomes else {'name': test, 'outcome': 'skip', 'skip_reason': skipped[test]} for test in unit['tests']]
        if unit.get('mutation'):
            new_journals = set((private / 'journals').glob('*.json')) - previous_journals
            entries = [entry for path in new_journals for entry in json.loads(path.read_text())['entries']]
            report['cleanup_journal_entries'] = len(entries)
            report['cleanup_journal_entries_cleaned'] = sum(entry['state'] == 'cleaned' for entry in entries)
            report['expected_cleanup_journal_entries'] = len(active) * unit['journal_entries_per_test']
            if len(entries) != report['expected_cleanup_journal_entries'] or report['cleanup_journal_entries_cleaned'] != len(entries):
                report['outcome'] = 'failed'
        report.update(suite=unit['suite'], partition=unit['partition'], step=unit['id'], phase='writes' if is_write(unit) else 'reads',
                      revision=revision, auth_method=mode, cloud='commercial', baseline_version='8.1.0', powershell_oracle_enabled=True)
        if unit.get('configuration_update'):
            report['manual_configuration_update'] = bool(active) and set(active) <= updates
        if certificate_debug and service == VOICEMAIL_SERVICE:
            report['certificate_write_debug'] = True
        if unit['tests'] == [VOICEMAIL_PS_CONTROL]:
            report.update(implementation='powershell-8.1.0', sdk_update_qualified=False)
        if unit.get('service'):
            report['service'] = unit['service']
        blocked = blocked or report['outcome'] == 'failed'
        reports.append(report)
        name = label
        write_json(args.report_directory / (name + '.json'), report)
        print_report(report)
    outcome = ('skipped' if all(r['outcome'] == 'skipped' for r in reports)
               else 'passed' if all(r['outcome'] in {'passed', 'skipped'} for r in reports) else 'failed')
    summary = {'revision': revision, 'auth_method': mode, 'partition': 'auth' if auth else service, 'outcome': outcome,
               'passed_tests': sum(test['outcome'] == 'pass' for report in reports for test in report['tests']),
               'skipped_tests': sum(test['outcome'] == 'skip' for report in reports for test in report['tests']),
               'suites': [{'name': r['suite'], 'outcome': r['outcome']} for r in reports], 'coverage_claim': False}
    if fixture_before is not None:
        if service == 'ext_integration':
            capture_ext_fixtures(ROOT, args.report_directory, fixture_before, revision)
        else:
            try:
                response_fixtures.capture(ROOT, args.report_directory, fixture_before, revision, fixture_rules)
            except response_fixtures.ExportError as error:
                raise AcceptanceFailure(str(error)) from None
    write_json(args.report_directory / 'summary.json', summary)
    write_summary(reports)
    return 0 if summary['outcome'] in {'passed', 'skipped'} else 1


def failure_detail(report, test):
    statuses = report.get('http_statuses', {}).get(test['name'], [])
    details = (['HTTP ' + ', '.join(map(str, statuses))] if statuses else [])
    details += report.get('failure_reasons', {}).get(test['name'], [])
    return '; '.join(details) if details else test['outcome']


def print_report(report):
    passed = sum(test['outcome'] == 'pass' for test in report['tests'])
    print(f"{report['suite']} ({report['auth_method']}): {passed}/{len(report['tests'])} passed", flush=True)
    for test in report['tests']:
        if test['outcome'] == 'pass':
            continue
        if test['outcome'] == 'skip' and test.get('skip_reason'):
            print(f"SKIP {test['name']}: {test['skip_reason']}", flush=True)
            continue
        detail = failure_detail(report, test)
        message = test['name'] + ': ' + detail
        print('FAIL ' + message, flush=True)
        if os.environ.get('GITHUB_ACTIONS') == 'true':
            print('::error title=' + test['name'] + '::' + detail, flush=True)

    if report.get('step') == 'tenant-access-outcomes':
        for test in report['tests']:
            if test['outcome'] == 'pass':
                statuses = ', '.join(map(str, report.get('http_statuses', {}).get(test['name'], [])))
                codes = ', '.join(map(str, report.get('service_error_codes', {}).get(test['name'], [])))
                print(f"PASS {test['name']}: verified HTTP {statuses}; PolicyRP {codes}", flush=True)
    if report.get('process_exit', 0):
        print(f"FAIL {report['suite']}: go test exited {report['process_exit']}", flush=True)
    children = report.get('child_outcomes', {})
    for state in ['fail', 'skip']:
        if children.get(state, 0):
            print(f"FAIL {report['suite']}: {children[state]} child tests {state}", flush=True)
    for name, outcome in report.get('required_child_outcomes', {}).items():
        if outcome != 'pass':
            print(f'FAIL {name}: {outcome or "not-run"}', flush=True)
    for name, passed in report.get('required_child_checks', {}).items():
        if not passed:
            print(f'FAIL {name}: missing CRUD assertion or pinned comparison', flush=True)
    assertions = report.get('mutation_assertions_observed', report.get('crud_assertions_observed', {}))
    for name, observed in assertions.items():
        if not observed:
            print('FAIL missing mutation check: ' + name.removesuffix(': passed'), flush=True)
    expected_comparisons = report.get('expected_powershell_comparisons', 2)
    for name, count in report.get('mutation_powershell_comparisons_by_test', report.get('crud_powershell_comparisons_by_test', {})).items():
        if count != expected_comparisons:
            print(f'FAIL {name} PowerShell comparisons: {count}/{expected_comparisons}', flush=True)
    entries = report.get('cleanup_journal_entries')
    cleaned = report.get('cleanup_journal_entries_cleaned', 0)
    expected_entries = report.get('expected_cleanup_journal_entries', entries)
    if entries is not None and (entries != cleaned or entries != expected_entries):
        print(f'FAIL cleanup journals: {cleaned}/{entries} entries completed', flush=True)
        if entries != expected_entries:
            print(f'FAIL cleanup journal count: {entries}/{expected_entries} required entries', flush=True)


def write_summary(reports):
    lines = ['## TestAcc results', '', '| Auth | Suite | Result | Passed | Failed | Skipped | Not run |', '|---|---|---|---:|---:|---:|---:|']
    failed = []
    skipped = []
    for report in reports:
        counts = {state: sum(test['outcome'] == state for test in report['tests']) for state in ['pass', 'fail', 'skip', 'not-run']}
        lines.append(f"| {report['auth_method']} | {report['suite']} | {report['outcome']} | {counts['pass']} | {counts['fail']} | {counts['skip']} | {counts['not-run']} |")
        for test in report['tests']:
            if test['outcome'] == 'skip' and test.get('skip_reason'):
                reason = test['skip_reason'].replace('|', '\\|').replace('`', '\\`')
                skipped.append(f"| {report['auth_method']} | `{test['name']}` | {reason} |")
            elif test['outcome'] != 'pass':
                detail = failure_detail(report, test)
                failed.append(f"| {report['auth_method']} | `{test['name']}` | {detail} |")
    if failed:
        lines += ['', '| Auth | Failed test | Result |', '|---|---|---|'] + failed
    if skipped:
        lines += ['', '### Configured skips', '', 'Skipped tests did not run and provide no acceptance evidence.', '', '| Auth | Skipped test | Reason |', '|---|---|---|'] + skipped
    access = []
    for report in reports:
        if report.get('step') != 'tenant-access-outcomes':
            continue
        for test in report['tests']:
            statuses = ', '.join(map(str, report.get('http_statuses', {}).get(test['name'], [])))
            codes = ', '.join(map(str, report.get('service_error_codes', {}).get(test['name'], [])))
            access.append(f"| {report['auth_method']} | `{test['name']}` | {test['outcome']} | {statuses} | {codes} |")
    if access:
        lines += ['', '### Tenant access outcomes', '', '| Auth | Denial check | Result | HTTP | PolicyRP |', '|---|---|---|---|---|'] + access
    if os.environ.get('GITHUB_STEP_SUMMARY'):
        with Path(os.environ['GITHUB_STEP_SUMMARY']).open('a') as stream:
            stream.write('\n'.join(lines) + '\n')


def summarize(args):
    reports = []
    for path in sorted(args.report_directory.rglob('*.json')):
        report = json.loads(path.read_text())
        if 'suite' in report and 'tests' in report:
            reports.append(report)
    if not reports:
        raise AcceptanceFailure('No TestAcc reports were produced. Check the setup steps in the auth and service jobs.')
    registry = load_registry()
    skipped = selected_skips(registry, args)
    services = set(selected_services(registry))
    # Ordinary service reports use the secret; only the exact manually selected
    # diagnostic expects certificate reports for the voicemail partition.
    units = {unit['suite']: unit for unit in configuration_units(registry_steps(registry), configuration_updates(registry)) if (unit['partition'] == 'auth' and (not unit.get('when_service') or unit['when_service'] in services)) or unit['partition'] in services}
    expected = {(AUTH_PARTITION_METHOD if unit['partition'] == 'auth' else service_auth_method(unit['partition']), suite) for suite, unit in units.items()}
    actual = [(report.get('auth_method'), report.get('suite')) for report in reports]
    complete = set(actual) == expected and len(actual) == len(expected)
    for mode, name in sorted(expected - set(actual)):
        print(f'FAIL missing TestAcc report: {mode}/{name}', flush=True)
    if set(actual) - expected or len(actual) != len(set(actual)):
        print('FAIL unexpected or duplicate TestAcc reports', flush=True)
    for report in reports:
        print_report(report)
        diagnostic_report = voicemail_certificate_debug() and report.get('partition') == VOICEMAIL_SERVICE
        if report.get('certificate_write_debug', False) is not diagnostic_report:
            complete = False
            print('FAIL certificate diagnostic report binding differs', flush=True)
        if report.get('suite') in units and units[report['suite']]['tests'] == [VOICEMAIL_PS_CONTROL] and (report.get('sdk_update_qualified') is not False or report.get('implementation') != 'powershell-8.1.0'):
            complete = False
            print('FAIL PowerShell control cannot qualify an SDK update', flush=True)
        if report.get('suite') in units and not report_matches_selection(report, units[report['suite']], skipped):
            print(f"FAIL TestAcc selection or outcomes differ: {report['auth_method']}/{report['suite']}", flush=True)
            complete = False
    write_summary(reports)
    return 0 if complete and all(report['outcome'] in {'passed', 'skipped'} for report in reports) else 1


def finalize(args):
    private = Path(os.environ['MSTEAMS_LAB_PRIVATE_DIRECTORY']).resolve()
    base = Path(os.environ['RUNNER_TEMP']).resolve()
    if private.parent != base or not private.name.startswith('msteams-acceptance-'):
        raise ValueError('refusing cleanup outside the prepared private runner directory')
    payload = io.BytesIO()
    entries = []
    with tarfile.open(fileobj=payload, mode='w') as archive:
        for path in sorted((private / 'journals').glob('*.json')):
            if path.is_symlink() or not path.is_file():
                raise ValueError('invalid recovery journal')
            content = path.read_bytes()
            entries.extend(json.loads(content)['entries'])
            info = tarfile.TarInfo(path.name)
            info.size, info.mode = len(content), 0o600
            archive.addfile(info, io.BytesIO(content))
    args.report_directory.mkdir(parents=True, exist_ok=True)
    encrypted = args.report_directory / 'recovery.cms'
    result = subprocess.run(['openssl', 'cms', '-encrypt', '-aes-256-gcm', '-binary', '-outform', 'DER',
                             '-recip', str(private / 'recovery-certificate.pem'), '-keyopt', 'rsa_padding_mode:oaep',
                             '-keyopt', 'rsa_oaep_md:sha256', '-out', str(encrypted)], input=payload.getvalue(), capture_output=True)
    if result.returncode or not encrypted.is_file() or encrypted.stat().st_size == 0:
        raise ValueError('journal encryption failed; private recovery data retained')
    cleaned = sum(entry['state'] == 'cleaned' for entry in entries)
    write_json(args.report_directory / 'cleanup.json', {
        'journal_entries': len(entries), 'cleaned_entries': cleaned, 'unresolved_entries': len(entries) - cleaned,
        'recovery_encryption': 'CMS AES-256-GCM / RSA-OAEP-SHA256', 'recovery_private_key_in_ci': False,
    })
    shutil.rmtree(private)
    print(f'Cleanup: {cleaned}/{len(entries)} entries completed. Recovery journals encrypted; credential files removed.', flush=True)
    return 0 if cleaned == len(entries) else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest='command', required=True)
    commands.add_parser('check-names')
    commands.add_parser('plan', help='Write the auth and service job matrices to GITHUB_OUTPUT.')
    prep = commands.add_parser('prepare')
    prep.add_argument('--archive', type=Path)
    prep.add_argument('--metadata', type=Path)
    prep.add_argument('--cache-directory', type=Path, help='Reuse or populate a verified MicrosoftTeams download cache.')
    for name in ['run', 'finalize', 'summarize']:
        child = commands.add_parser(name)
        child.add_argument('--report-directory', type=Path, required=True)
        if name in {'run', 'summarize'}:
            child.add_argument('--skip-test', action='append', help='Skip an exact registered TestAcc name; repeat for multiple tests.')
            child.add_argument('--skip-reason', help='Public reason for the selective skips.')
            child.add_argument('--include-test', action='append', help='Run a test skipped by skips.json; repeat for multiple tests.')
        if name == 'run':
            target = child.add_mutually_exclusive_group(required=True)
            target.add_argument('--auth', action='store_true', help='Run the auth partition (MSTEAMS_LAB_AUTH_METHOD=all).')
            target.add_argument('--service', help='Run one service partition, in step order, with the client secret.')
            child.add_argument('--step', action='append', help='Run only this step id of the partition; repeatable.')
    args = parser.parse_args()
    try:
        if args.command == 'check-names':
            print(json.dumps(check_names()))
            return 0
        if args.command == 'plan':
            return plan(args)
        if args.command == 'prepare':
            prepare(args)
            return 0
        if args.command == 'run':
            return run(args)
        return summarize(args) if args.command == 'summarize' else finalize(args)
    except AcceptanceFailure as error:
        print('ERROR: ' + str(error), flush=True)
        return 1
    except (OSError, ValueError, KeyError, subprocess.SubprocessError) as error:
        # Never echo exceptions that may include private paths, selectors or responses.
        print('ERROR: ' + args.command + ': ' + type(error).__name__, flush=True)
        return 1


if __name__ == '__main__':
    raise SystemExit(main())
