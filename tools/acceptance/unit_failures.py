"""Emit only bounded Go quality failure identities; never forward test output."""
import json
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[2]
PREFIX = 'github.com/deploymenttheory/go-sdk-msteams/'
MAX_LINE = 256 * 1024
MAX_BYTES = 128 * 1024 * 1024
MAX_RECORDS = 1_000_000
INVALID = '::error title=Offline unit diagnostics::Missing or invalid Go test metadata.'
NAME = re.compile(r'(?:TestUnit[A-Za-z0-9_]+|Example[A-Za-z0-9_]*)\Z')
PATH = re.compile(r'[A-Za-z0-9_-]+(?:/[A-Za-z0-9_-]+)*\Z')
ACTIONS = {'start', 'run', 'pause', 'cont', 'pass', 'bench', 'fail', 'output', 'skip'}


def run(stream, output):
    failures, packages, checked = set(), set(), set()
    test_pass, package_pass, total, records = False, False, 0, 0
    try:
        while True:
            raw = stream.readline(MAX_LINE + 1)
            if not raw:
                break
            total += len(raw)
            records += 1
            if len(raw) > MAX_LINE or total > MAX_BYTES or records > MAX_RECORDS:
                raise ValueError
            event = json.loads(raw)
            if not isinstance(event, dict) or event.get('Action') not in ACTIONS:
                raise ValueError
            package = event.get('Package')
            if not isinstance(package, str) or not package.startswith(PREFIX):
                raise ValueError
            relative = package[len(PREFIX):]
            if not PATH.fullmatch(relative):
                raise ValueError
            if package not in checked:
                directory = (ROOT / relative).resolve()
                if not directory.is_relative_to(ROOT) or not directory.is_dir() or not any(directory.glob('*.go')):
                    raise ValueError
                checked.add(package)
            name = event.get('Test')
            if name is not None:
                if not isinstance(name, str) or len(name) > 4096:
                    raise ValueError
                # Subtest names may contain fixture data; only their static parent
                # is eligible, and Output is never inspected or forwarded.
                name = name.split('/', 1)[0]
                if not NAME.fullmatch(name):
                    raise ValueError
            if event['Action'] == 'fail':
                if name:
                    failures.add((package, name))
                else:
                    packages.add(package)
            if event['Action'] == 'pass':
                test_pass |= name is not None
                package_pass |= name is None
        if not failures and not packages and not (test_pass and package_pass):
            raise ValueError
    except (ValueError, TypeError, OSError, UnicodeError, RecursionError):
        print(INVALID, file=output)
        return 1
    for package, name in sorted(failures):
        print(f'::error title=Offline unit test failed::package={package} test={name}', file=output)
    for package in sorted(packages):
        print(f'::error title=Offline unit package failed::package={package}', file=output)
    return int(bool(failures or packages))


if __name__ == '__main__':
    raise SystemExit(run(sys.stdin.buffer, sys.stdout))
