#!/usr/bin/env python3
"""Measure cold end-to-end compilation time for phpurs across JS host, Native host, and Native --dev.

Measures `[phpurs] backend total` (including the in-process `mu` frontend) from a clean
`output/`, `.phpurs-cache`, and `.mu-cache` on every run, with 1 warmup + 3 measured rounds
(median reported) and byte-exact JS == Native Release output identity verification on each project.
"""
import argparse
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import statistics
import subprocess
import sys
import time

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / 'bin/benchmark'))
from status_suite import suite_plan  # noqa: E402
HTDOCS = ROOT.parent
PHPURS_DIR = HTDOCS / 'phpurs/phpurs'
PHPURS_NATIVE = PHPURS_DIR / 'bin/phpurs-native'
PHPURS_JS = PHPURS_DIR / 'bin/phpurs.js'

PHPURS_LIBS = [
    'phpurs-avar',
    'phpurs-console',
    'phpurs-enums',
    'phpurs-foldable-traversable',
    'phpurs-js-promise-aff',
    'phpurs-node-fs',
    'phpurs-node-http',
    'phpurs-now',
    'phpurs-nullable',
    'phpurs-partial',
    'phpurs-record',
    'phpurs-refs',
    'phpurs-run',
    'phpurs-simple-json',
    'phpurs-st',
    'phpurs-strings-extra',
    'phpurs-unfoldable',
    'phpurs-unsafe-coerce',
    'phpurs-uuid',
]

TOTAL_RE = re.compile(r'^\[phpurs\] backend total: (\d+) ms$', re.M)
PHASE_RE = re.compile(r'^\[phpurs\] ([a-zA-Z0-9 +_-]+): (\d+) ms$', re.M)
MU_RE = re.compile(r'^\[phpurs\] mu: (\d+) compiled, \d+ cached \((\d+) total\)', re.M)


def clean_state(cwd: Path) -> None:
    for name in ['output', '.phpurs-cache', '.mu-cache']:
        target = cwd / name
        if target.exists():
            shutil.rmtree(target)


def hash_output(out_dir: Path) -> dict[str, str]:
    result = {}
    for p in sorted(out_dir.rglob('*')):
        if p.is_file():
            rel = p.relative_to(out_dir)
            if any(part in {'.phpurs-cache', '.mu-cache'} for part in rel.parts):
                continue
            result[str(rel)] = hashlib.sha256(p.read_bytes()).hexdigest()
    return result


def run_once(cwd: Path, main_mod: str, host: str) -> tuple[int, float, dict[str, int], int, dict[str, str]]:
    clean_state(cwd)
    spago_flag = '--spago-test' if main_mod == 'Test.Main' else '--spago'
    if host == 'js':
        cmd = ['node', '--stack-size=4096', str(PHPURS_JS), spago_flag, '--no-cache', '--verbose', '--main', main_mod]
    elif host == 'native':
        cmd = [str(PHPURS_NATIVE), spago_flag, '--no-cache', '--verbose', '--main', main_mod]
    elif host == 'native-dev':
        cmd = [str(PHPURS_NATIVE), spago_flag, '--no-cache', '--verbose', '--dev', '--main', main_mod]
    else:
        raise ValueError(host)
    t0 = time.perf_counter()
    proc = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, timeout=180)
    wall_ms = (time.perf_counter() - t0) * 1000.0
    if proc.returncode != 0:
        raise RuntimeError(f'{host} failed in {cwd} ({proc.returncode}):\n{proc.stderr[-1500:]}')
    raw = proc.stderr + '\n' + proc.stdout
    m = TOTAL_RE.search(raw)
    if not m:
        raise RuntimeError(f'Missing backend total in {cwd} ({host}):\n{raw[-1000:]}')
    total_ms = int(m.group(1))
    phases = {k.strip(): int(v) for k, v in PHASE_RE.findall(raw)}
    mu_m = MU_RE.search(raw)
    modules = int(mu_m.group(2)) if mu_m else 0
    files = hash_output(cwd / 'output') if host in {'js', 'native'} else {}
    return total_ms, wall_ms, phases, modules, files


def measure_project(name: str, url: str, cwd: Path, main_mod: str, rounds: int) -> dict:
    # Prepare isolated scratch copy so we never dirty source checkouts or benchmark workspaces
    work = ROOT / 'run/bak/php/compile-bench' / name.replace('/', '_')
    if work.exists():
        shutil.rmtree(work)
    work.parent.mkdir(parents=True, exist_ok=True)
    shutil.copytree(
        cwd,
        work,
        symlinks=True,
        ignore=shutil.ignore_patterns('.git', 'output', '.phpurs-cache', '.mu-cache', 'opcache', 'logs', 'vendor', 'node_modules', '.purmeta'),
    )
    # Resolve spago.yaml symlink and rewrite relative extraPackages paths to absolute
    spago_yaml = work / 'spago.yaml'
    if spago_yaml.is_symlink():
        target = (cwd / os.readlink(spago_yaml)).resolve()
        spago_yaml.unlink()
        shutil.copy2(target, spago_yaml)
    yaml_text = spago_yaml.read_text()
    lib_root = HTDOCS / 'phpurs'
    yaml_text = re.sub(
        r'(?m)^([ \t]*)git:\s*"https://github\.com/0x000000000000000000001/(phpurs-[a-z0-9-]+)\.git"\r?\n[ \t]*ref:\s*"[^"]*"',
        lambda m: (
            f'{m.group(1)}path: {json.dumps(str((lib_root / m.group(2)).resolve()))}'
            if (lib_root / m.group(2)).is_dir()
            else m.group(0)
        ),
        yaml_text,
    )
    yaml_text = re.sub(
        r'(?m)^(\s*path:\s*)(?:"([^"\n]+)"|\'([^\'\n]+)\'|([^\s#\n]+))',
        lambda m: m.group(1) + json.dumps(str((cwd / (m.group(2) or m.group(3) or m.group(4))).resolve())),
        yaml_text,
    )
    spago_yaml.write_text(yaml_text)
    if not (work / '.spago').is_dir() or not (work / 'spago.lock').is_file():
        spago_bin = PHPURS_DIR / 'node_modules/.bin/spago'
        cmd = [str(spago_bin) if spago_bin.is_file() else 'spago', 'fetch']
        subprocess.run(cmd, cwd=work, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE, text=True)

    # Warmup + byte-exact JS == Native Release identity verification
    _, _, _, modules, js_files = run_once(work, main_mod, 'js')
    _, _, _, _, native_files = run_once(work, main_mod, 'native')
    if js_files != native_files:
        diff_keys = sorted(set(js_files) ^ set(native_files))
        changed = sorted(k for k in set(js_files) & set(native_files) if js_files[k] != native_files[k])
        raise RuntimeError(f'{name}: JS vs Native output mismatch: diff={diff_keys[:5]}, changed={changed[:5]}')
    run_once(work, main_mod, 'native-dev')

    samples = {'js': [], 'native': [], 'native-dev': []}
    walls = {'js': [], 'native': [], 'native-dev': []}
    phase_runs = {'js': [], 'native': [], 'native-dev': []}
    orders = [['js', 'native', 'native-dev'], ['native', 'native-dev', 'js'], ['native-dev', 'js', 'native']]
    for r in range(rounds):
        for host in orders[r % len(orders)]:
            ms, wall, phases, _, _ = run_once(work, main_mod, host)
            samples[host].append(ms)
            walls[host].append(wall)
            phase_runs[host].append(phases)

    shutil.rmtree(work)
    summary = {}
    for host in ['js', 'native', 'native-dev']:
        summary[host] = {
            'samples_ms': samples[host],
            'median_ms': float(statistics.median(samples[host])),
            'wall_samples_ms': [round(w, 1) for w in walls[host]],
            'wall_median_ms': round(float(statistics.median(walls[host])), 1),
            'min_ms': min(samples[host]),
            'max_ms': max(samples[host]),
            'phases_median_ms': {
                k: float(statistics.median(p[k] for p in phase_runs[host] if k in p))
                for k in phase_runs[host][0]
            },
        }
    print(
        f'{name:28s} ({modules:3d} mods, {len(js_files):4d} files exact): '
        f'JS={summary["js"]["wall_median_ms"]:6.0f}ms ({summary["js"]["median_ms"]:5.0f}ms) | '
        f'Native={summary["native"]["wall_median_ms"]:5.0f}ms ({summary["native"]["wall_median_ms"]/summary["js"]["wall_median_ms"]:.2f}x) | '
        f'Dev={summary["native-dev"]["wall_median_ms"]:5.0f}ms ({summary["native-dev"]["wall_median_ms"]/summary["js"]["wall_median_ms"]:.2f}x)',
        flush=True,
    )
    return {
        'name': name,
        'url': url,
        'main': main_mod,
        'modules': modules,
        'identical_files': len(js_files),
        'hosts': summary,
    }


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--rounds', type=int, default=3)
    parser.add_argument('--only', help='Optional substring filter for quick testing')
    default_out = ROOT / 'var/benchmark' / f'{datetime.now(timezone.utc).strftime("%Y-%m-%d")}-phpurs-compile.json'
    parser.add_argument('--output', type=Path, default=default_out)
    args = parser.parse_args()

    # Refresh AppStable (and AppWip if WIP differs) isolated workspaces so suite counts stay current
    stable_count = len(suite_plan('php', include_wip=False, mode='pure')['cases'])
    wip_count = len(suite_plan('php', include_wip=True, mode='pure')['cases'])
    app_stable_dir = ROOT / 'run/bak/php/modes/stable'
    subprocess.run([sys.executable, '-B', str(ROOT / 'bin/php/driver.py'), '--stable', '--build-only'], check=True)
    projects = [
        (f'altbak.pub AppStable ({stable_count})', 'https://github.com/0x000000000000000000001/altbak.pub', app_stable_dir, 'AppStable'),
    ]
    if wip_count != stable_count:
        app_wip_dir = ROOT / 'run/bak/php/modes/pure-wip-included'
        subprocess.run([sys.executable, '-B', str(ROOT / 'bin/php/driver.py'), '--wip-included', '--build-only'], check=True)
        projects.append(
            (f'altbak.pub AppWip ({wip_count})', 'https://github.com/0x000000000000000000001/altbak.pub', app_wip_dir, 'AppWip'),
        )
    for lib in PHPURS_LIBS:
        d = HTDOCS / 'phpurs' / lib
        projects.append((lib, f'https://github.com/0x000000000000000000001/{lib}', d, 'Test.Main'))

    if args.only:
        projects = [p for p in projects if args.only in p[0]]
    results = []
    for name, url, cwd, main_mod in projects:
        results.append(measure_project(name, url, cwd, main_mod, args.rounds))

    archive = {
        'created_at_utc': datetime.now(timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ'),
        'rounds': args.rounds,
        'protocol': 'Cold end-to-end (mu frontend + PBO + PHP codegen + emit), fresh output/.phpurs-cache/.mu-cache per run, 1 warmup + interleaved rounds, byte-exact JS == Native Release verified per project.',
        'phpurs_version': subprocess.check_output([str(PHPURS_NATIVE), '--version'], text=True).strip(),
        'node_version': subprocess.check_output(['node', '--version'], text=True).strip(),
        'results': results,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(archive, indent=2) + '\n')
    print(f'Wrote {args.output}', flush=True)


if __name__ == '__main__':
    main()
