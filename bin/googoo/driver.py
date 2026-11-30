#!/usr/bin/env python3
"""Build iris-go-backend (googoo) in isolation; reject wrong or incomplete results."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / 'bin/benchmark'))
from library_suite import copy_library_sources, library_cases, library_config, library_inputs


def run(command, work, log, env):
    print(' '.join(map(str, command)), flush=True)
    with (work / log).open('w') as out:
        result = subprocess.run(list(map(str, command)), cwd=work, env=env, stdout=out, stderr=subprocess.STDOUT)
    if result.returncode:
        raise RuntimeError((work / log).read_text()[-10000:] + f'\nSee {work / log}')


def resolve_googoo(env):
    if env.get('GOOGOO_BIN'):
        return Path(env['GOOGOO_BIN']).resolve()
    local = ROOT.parent / 'iris-go-backend/target/release/googoo'
    if local.is_file():
        return local.resolve()
    found = shutil.which('googoo', path=env.get('PATH'))
    if found:
        return Path(found).resolve()
    raise RuntimeError('googoo compiler not found; set GOOGOO_BIN or build ../iris-go-backend')


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument('--test')
    modes.add_argument('--wip-included', action='store_true', help='Include the WIP library cases after the core benchmarks')
    parser.add_argument('--expected')
    parser.add_argument('--artifact', type=Path, help='Frozen build directory; requires --run-only')
    parser.add_argument('-c', '--clean', action='store_true', help='Every build already uses a fresh directory')
    action = parser.add_mutually_exclusive_group()
    action.add_argument('--build-only', action='store_true')
    action.add_argument('--run-only', action='store_true')
    args = parser.parse_args()
    if args.artifact and not args.run_only:
        parser.error('--artifact requires --run-only')
    if args.run_only and args.clean:
        parser.error('--run-only conflicts with --clean')
    mode = 'test' if args.test else 'pure'
    include_library = args.wip_included
    spec = importlib.util.spec_from_file_location('validator', ROOT / 'bin/benchmark/validate.py')
    validator = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(validator)
    validator.expected_cases(mode, args.test, args.expected)
    if include_library:
        library_cases()
    base = ROOT / 'run/bak/googoo'
    store = base / 'output-runs'
    store.mkdir(parents=True, exist_ok=True)
    key = mode + ('-' + args.test if args.test else '') + ('-wip-included' if include_library else '')
    pointer = store / ('latest-' + key + '.json')
    env = os.environ.copy()
    env.setdefault('GOGC', '800')
    env.setdefault('GOWORK', 'off')
    env.setdefault('GOEXPERIMENT', 'simd')
    env.setdefault('GOCACHE', str(base / 'output-build-cache'))
    local_iris_go = ROOT.parent / 'iris-go'
    if local_iris_go.is_dir():
        env.setdefault('IRIS_GO', str(local_iris_go.resolve()))
    if args.run_only:
        work = args.artifact.resolve() if args.artifact else Path(json.loads(pointer.read_text())['artifact'])
    else:
        googoo = resolve_googoo(env)
        work = Path(tempfile.mkdtemp(prefix=key + '-', dir=store))
        print(f'Artifact: {work}', flush=True)
        library_fingerprint = library_inputs() if include_library else None
        (work / 'src/Test').mkdir(parents=True)
        for name in ['App.purs', 'Bench.purs']:
            shutil.copyfile(ROOT / 'src' / name, work / 'src' / name)
        shutil.copyfile(ROOT / 'bin/googoo/Bench.go', work / 'src/Bench.go')
        modules = list(validator.CASES) if not args.test else [args.test.removeprefix('Test.')]
        for name in modules:
            base_name = name.removesuffix('FFICheatcode').removesuffix('FFI')
            relative = Path(base_name.replace('.', '/')) / (name.rsplit('.', 1)[-1] + '.purs')
            source = ROOT / 'src/Test' / relative
            target = work / 'src/Test' / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(source, target)
        if args.test:
            (work / 'src/App.purs').write_text(
                'module App where\nimport Prelude\nimport Effect (Effect)\nimport Bench (runBench)\n'
                f'import Test.{modules[0]} as Selected\nmain :: Effect Unit\nmain = void (runBench Selected.describe Selected.act)\n'
            )
        elif include_library:
            copy_library_sources(work / 'src')
        config = (base / 'spago.googoo.yaml').read_text()
        (work / 'spago.yaml').write_text(library_config(config) if include_library else config)
        cached_spago = base / 'spago'
        if not cached_spago.is_dir():
            cached_spago = ROOT / 'run/bak/psgo/spago'
        if cached_spago.is_dir():
            shutil.copytree(cached_spago, work / '.spago')
        entry = 'AppAll.main' if include_library else 'App.main'
        out_dir = work / 'go-out'
        run([googoo, 'go', str(out_dir), '--entry', entry, '-v'], work, 'googoo.log', env)
        run(['go', 'build', '-buildvcs=false', '-mod=mod', '-pgo=off', '-o', str(work / 'Main'), '.'], out_dir, '../go-build.log', env)
        hashes = {str(p.relative_to(work)): hashlib.sha256(p.read_bytes()).hexdigest()
                  for folder in ['src', 'go-out'] for p in (work / folder).rglob('*')
                  if p.is_file()}
        if include_library and library_fingerprint != library_inputs():
            raise RuntimeError('WIP benchmark inputs changed during build')
        manifest = {
            'mode': mode, 'test': args.test, 'expected': args.expected,
            'include_library': include_library, 'entry': entry,
            'library_inputs': library_fingerprint,
            'binary_sha256': hashlib.sha256((work / 'Main').read_bytes()).hexdigest(),
            'source_sha256': hashes,
            'gogc': env['GOGC'], 'goexperiment': env['GOEXPERIMENT'], 'pgo': 'off',
            'googoo': subprocess.check_output([googoo, '--version'], text=True).strip(),
            'go': subprocess.check_output(['go', 'version'], env=env, text=True).strip(),
        }
        (work / 'manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
        pointer.write_text(json.dumps({'artifact': str(work)}) + '\n')
    if args.build_only:
        return
    manifest = json.loads((work / 'manifest.json').read_text())
    if [manifest[k] for k in ['mode', 'test', 'expected']] != [mode, args.test, args.expected]:
        raise RuntimeError('Artifact mode does not match requested benchmark')
    if manifest.get('include_library', False) != include_library:
        raise RuntimeError('Artifact WIP selection does not match requested benchmark')
    if include_library and manifest.get('library_inputs') != library_inputs():
        raise RuntimeError('WIP benchmark inputs changed since build')
    if hashlib.sha256((work / 'Main').read_bytes()).hexdigest() != manifest['binary_sha256']:
        raise RuntimeError('Benchmark binary changed since build')
    if env['GOGC'] != manifest['gogc']:
        raise RuntimeError('GOGC differs from build manifest')
    result = subprocess.run([str(work / 'Main')], cwd=work, env=env, capture_output=True, text=True)
    print(result.stdout, end='')
    print(result.stderr, end='', file=sys.stderr)
    (work / 'run.stdout').write_text(result.stdout)
    if result.returncode:
        raise RuntimeError(f'Benchmark exited {result.returncode}')
    checked = validator.validate_output(result.stdout, mode, args.test, args.expected,
                                        include_library=include_library)
    (work / 'validated.json').write_text(json.dumps(checked, indent=2) + '\n')


if __name__ == '__main__':
    try:
        main()
    except (ValueError, OSError, RuntimeError, subprocess.SubprocessError) as error:
        print(error, file=sys.stderr)
        sys.exit(1)
