#!/usr/bin/env python3
"""Build one PHP benchmark mode and measure three validated processes.

The build uses the isolated workspace machinery in driver.py. The measurement
reuses bin/benchmark/measure.py: a frozen plan, three independent processes,
validated outputs and the median per row. The printed total is the sum of the
cell medians, exactly like the published tables. Use bin/benchmark/php_readme.py
to publish a complete campaign archive (suite + diagnostics) to README.md.
"""
import argparse
import hashlib
import json
import math
import re
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / 'bin/benchmark'))
sys.path.insert(0, str(ROOT / 'bin/php'))
from driver import artifacts  # noqa: E402
from status_suite import suite_plan  # noqa: E402

MODES = {'pure': [], 'ffi': ['--ffi'], 'fficc': ['--fficc']}
COLUMNS = {'pure': 0, 'ffi': 1, 'fficc': 2}
README = ROOT / 'README.md'

TOTAL = re.compile(r'~\s*[0-9.]+ ms')


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def stamp():
    return datetime.now(timezone.utc).strftime('%Y%m%dT%H%M%SZ')


def section(text, title):
    match = re.search(r'#### ' + re.escape(title) + r'\n(.*?)(?=\n#### |\n### |\n## |\n> |\Z)', text, re.S)
    if not match:
        raise ValueError('Missing README section: ' + title)
    return match


def toolchain():
    backend = ROOT.parent / 'phpurs/phpurs'

    def git(*arguments):
        result = subprocess.run(['git', '-C', str(backend), *arguments], capture_output=True, text=True)
        return result.stdout.strip() if result.returncode == 0 else ''

    def version(binary):
        result = subprocess.run([str(binary), '--version'], capture_output=True, text=True)
        return result.stdout.strip() if result.returncode == 0 else 'unavailable'

    native_bin = backend / 'bin/phpurs-native'
    js_bin = backend / 'bin/phpurs.js'
    active_bin = native_bin if native_bin.is_file() else js_bin
    return {
        'phpurs_bin': active_bin.name,
        'phpurs_bin_sha256': digest(active_bin) if active_bin.is_file() else 'missing',
        'phpurs_version': version(active_bin) if active_bin.is_file() else 'missing',
        'phpurs_head': git('rev-parse', 'HEAD'),
        'phpurs_dirty': bool(git('status', '--porcelain')),
    }


def build(mode, build_dir, clean, include_wip=False):
    selection = ['--wip-included'] if include_wip else ['--stable']
    command = [sys.executable, '-B', str(ROOT / 'bin/php/driver.py'), *MODES[mode], *selection,
               '--build-only', '--build-dir', str(build_dir)]
    if clean:
        command.append('--clean')
    print('Building PHP ' + mode + ' in ' + str(build_dir), flush=True)
    subprocess.run(command, check=True)


def plan(mode, build_dir, include_wip=False):
    manifest = build_dir / 'manifest.json'
    payload = {}
    for relative in artifacts(build_dir):
        path = build_dir / relative
        payload[str(path)] = digest(path)
    selection = ['--wip-included'] if include_wip else ['--stable']
    return {
        'key': 'php-' + mode,
        'mode': mode,
        'runtime': 'php',
        'include_wip': bool(include_wip),
        'command': [str(ROOT / 'bin/php/run'), '--run-only', *MODES[mode], *selection, '--build-dir', str(build_dir)],
        'cwd': str(ROOT),
        'artifact': str(build_dir),
        'manifest': str(manifest),
        'manifest_sha256': digest(manifest),
        'payload_sha256': payload,
    }


def measure(mode, build_dir, campaign_dir, include_wip=False):
    if campaign_dir.exists():
        raise ValueError('Campaign directory already exists: ' + str(campaign_dir))
    plan_path = campaign_dir.with_suffix('.plan.json')
    plan_path.write_text(json.dumps([plan(mode, build_dir, include_wip=include_wip)], indent=2) + '\n')
    print('Plan: ' + str(plan_path) + '\nCampaign: ' + str(campaign_dir), flush=True)
    subprocess.run([sys.executable, '-B', str(ROOT / 'bin/benchmark/measure.py'),
                    '--plan', str(plan_path), '--output', str(campaign_dir)], check=True)
    return json.loads((campaign_dir / 'results.json').read_text())['php-' + mode]


def verify(result, mode, include_wip=False):
    expected = len(suite_plan('php', include_wip=include_wip, mode=mode)['cases'])
    if len(result['times_us']) != expected or not result['values_validated']:
        raise ValueError('Campaign did not validate every benchmark result')
    total = sum(result['times_us']) / 1000.0
    if not math.isclose(total, result['total_ms'], rel_tol=1e-12, abs_tol=1e-12):
        raise ValueError('Campaign total is not the sum of the median cells')
    if len(result.get('process_runs', [])) != 3:
        raise ValueError('A campaign needs three recorded processes')
    return total


def published(mode):
    """Return the README total for one PHP column, or None when unreadable."""
    try:
        php = section(README.read_text(), 'PHP')
        total = None
        for line in php.group(1).splitlines():
            if line.split('|', 1)[0].strip() == '**Total Execution Time**':
                cells = line.split('|')
                match = TOTAL.search(cells[COLUMNS[mode] + 1])
                total = float(match.group(0).split('~')[1].split('ms')[0]) if match else None
        return total
    except (OSError, ValueError):
        return None


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--mode', choices=list(MODES), default='pure')
    parser.add_argument('--wip-included', action='store_true')
    parser.add_argument('--build-dir', type=Path, help='isolated build workspace')
    parser.add_argument('--campaign-dir', type=Path, help='new campaign output directory')
    parser.add_argument('--clean', action='store_true', help='rebuild the workspace from scratch')
    parser.add_argument('--build-only', action='store_true')
    args = parser.parse_args()
    mode = args.mode
    campaign_dir = (args.campaign_dir or ROOT / 'var/benchmark' / ('php-' + mode + '-' + stamp())).resolve()
    build_dir = (args.build_dir or ROOT / 'run/bak/php/modes' / ('campaign-' + mode + ('-wip' if args.wip_included else '-stable'))).resolve()
    if str(build_dir) in {str(ROOT), *map(str, ROOT.parents)}:
        raise ValueError('Unsafe build directory: ' + str(build_dir))
    build(mode, build_dir, args.clean, include_wip=args.wip_included)
    if args.build_only:
        print('Built PHP ' + mode + '; manifest ' + str(build_dir / 'manifest.json'))
        return
    result = measure(mode, build_dir, campaign_dir, include_wip=args.wip_included)
    (campaign_dir / 'toolchain.json').write_text(json.dumps(toolchain(), indent=2) + '\n')
    total = verify(result, mode, include_wip=args.wip_included)
    print('', flush=True)
    for label, value in zip(result['labels'], result['times_us']):
        print(f'  {label:60} ~ {value:14.3f} μs')
    print(f'  {"Total Execution Time":60} ~ {total:14.3f} ms')
    reference = published(mode)
    if reference:
        print(f'  Published README php-{mode} total: {reference:.2f} ms; '
              f'this campaign: {result["total_ms"]:.2f} ms '
              f'({100.0 * (result["total_ms"] - reference) / reference:+.1f}%)')
    print('Campaign: ' + str(campaign_dir / 'results.json'), flush=True)


if __name__ == '__main__':
    try:
        main()
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        print(f'ERROR: {error}', file=sys.stderr)
        sys.exit(1)
