#!/usr/bin/env python3
"""Build and validate isolated Go/Rust benchmark executables."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / 'bin/benchmark'))
from validate import expected_cases, validate_output
from go_profile import go_build_flags
from library_suite import (copy_library_sources, is_library_source,
                           library_cases, library_config, library_inputs)
from status_suite import generate_app_stable, suite_plan, validate_cases_output


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def write_json(path, value):
    temporary = path.with_suffix(path.suffix + '.tmp')
    temporary.write_text(json.dumps(value, indent=2) + '\n')
    temporary.replace(path)


def go_dependency_ports(config, relative_to):
    """Read the quoted local overrides used by this runner's Spago config."""
    ports = {(relative_to / json.loads(match[1])).resolve()
             for match in re.finditer(r'(?m)^\s*path:\s*("(?:[^"\\]|\\.)*")\s*$', config)}
    return sorted(port for port in ports if (port / 'go-dependencies.json').is_file())


def go_dependency_helper():
    return ROOT.parent / 'gopurs/gopurs/tools/library-go-dependencies.mjs'


def inputs(language, mode="pure", include_library=False, stable=False):
    result = {}
    for base in ['src', 'srx']:
        for path in sorted((ROOT / base).rglob('*')):
            if path.is_file() and path.suffix in {'.purs', '.' + ('go' if language == 'go' else 'rs')}:
                if base == 'src' and is_library_source(path.relative_to(ROOT / 'src')):
                    continue  # Library/WIP inputs are included separately when selected.
                result[str(path.relative_to(ROOT))] = digest(path)
    backend = ROOT.parent / ('gopurs/gopurs/bin' if language == 'go' else 'purust/purust/bin')
    backend_name = 'gopurs' if language == 'go' else 'purust'
    for path in [backend / backend_name, backend / (backend_name + '.js'), backend / (backend_name + '-native')]:
        if path.is_file():
            result[str(path)] = digest(path)
    spago_lock = ROOT / f'run/bak/{language}/spago.lock'
    for path in [ROOT / f'run/bak/{language}/spago.{language}.yaml',
                 *([spago_lock] if spago_lock.is_file() else []),
                 Path(__file__), ROOT / f'bin/{language}/run', ROOT / 'bin/benchmark/validate.py',
                 ROOT / 'bin/benchmark/go_profile.py', ROOT / 'bin/benchmark/library_suite.py',
                 ROOT / 'bin/benchmark/library-cases.json', ROOT / 'bin/benchmark/status_suite.py']:
        result[str(path.relative_to(ROOT))] = digest(path)
    if language == 'go':
        ports = go_dependency_ports((ROOT / 'run/bak/go/spago.go.yaml').read_text(), ROOT)
        if ports:
            helper = go_dependency_helper()
            helper_paths = [helper] if helper.is_file() else []
            for path in [*helper_paths, *(port / 'go-dependencies.json' for port in ports)]:
                result[str(path)] = digest(path)
    if include_library or stable:
        result.update(library_inputs(mode))
    return result


def logged(command, directory, log, env):
    command = list(map(str, command))
    print(' '.join(command), flush=True)
    with log.open('w') as output:
        output.write(json.dumps(command) + '\n')
        output.flush()
        result = subprocess.run(command, cwd=directory, env=env, stdout=output, stderr=subprocess.STDOUT)
    if result.returncode:
        print('\n'.join(log.read_text(errors='replace').splitlines()[-40:]), file=sys.stderr)
        raise RuntimeError(f'Command failed ({result.returncode}); full log: {log}')
    return command


def profile(language, args, env):
    if language == 'go':
        env['GOGC'] = env.get('GOGC', '800')
        env['GOWORK'] = 'off'
        env.pop('PPROF', None)
        return {'GOGC': env['GOGC'], 'pgo': args.pgo, 'backend_profile': 'dev' if args.dev else 'release',
                'go_build_flags': go_build_flags(args.dev),
                'GOFLAGS': env.get('GOFLAGS', ''), 'GOEXPERIMENT': env.get('GOEXPERIMENT', '')}
    # Override the generated O1/debug=true release profile without editing Purust.
    env.setdefault('CARGO_PROFILE_RELEASE_OPT_LEVEL', '3')
    env.setdefault('CARGO_PROFILE_RELEASE_DEBUG', 'false')
    if 'CARGO_BUILD_TARGET' in env:
        raise ValueError('CARGO_BUILD_TARGET is unsupported: this runner executes a host binary')
    return {key: value for key, value in sorted(env.items()) if key.startswith('CARGO_PROFILE_RELEASE_')
            or key in {'RUSTFLAGS', 'CARGO_ENCODED_RUSTFLAGS'}}


def yaml_direct_dependencies(config):
    match = re.search(r'(?m)^  dependencies:\n((?:    - [^\n]+\n)*)', config)
    if match is None:
        return []
    return re.findall(r'(?m)^    - ([^\n]+)$', match[1])


PBO_ENV_VAR = {
    'gopurs': 'GOPURS_PBO_DIR',
    'purust': 'PURUST_PBO_DIR',
    'phpurs': 'PHPURS_PBO_DIR',
    'sharpurs': 'SHARPURS_PBO_DIR',
    'javapurs': 'JAVAPURS_PBO_DIR',
}


def compiler_build_env(backend_name, env):
    """When invoked from altbak.pub-<backend>, point PBO to purescript-backend-optimizer-<backend>."""
    build_env = dict(env)
    var = PBO_ENV_VAR.get(backend_name)
    if var and not build_env.get(var) and ROOT.name == f'altbak.pub-{backend_name}':
        worktree_pbo = ROOT.parent / f'purescript-backend-optimizer-{backend_name}'
        if worktree_pbo.is_dir():
            build_env[var] = str(worktree_pbo)
    return build_env


def spago_cache_ready(directory):
    """Return True if spago.lock and .spago/p cover all direct and transitive dependencies."""
    yaml_path = directory / 'spago.yaml'
    lock_path = directory / 'spago.lock'
    if not (yaml_path.is_file() and lock_path.is_file() and (directory / '.spago/p').is_dir()):
        return False
    try:
        lock = json.loads(lock_path.read_text())
    except (OSError, ValueError):
        return False
    ws_pkgs = (lock.get('workspace') or {}).get('packages') or {}
    pkgs = lock.get('packages') or {}
    yaml_deps = set(yaml_direct_dependencies(yaml_path.read_text()))
    if not ws_pkgs:
        return False
    seeds = set()
    for pkg in ws_pkgs.values():
        if isinstance(pkg, dict) and isinstance(pkg.get('core'), dict):
            core = pkg['core']
            seeds.update(core.get('build_plan') or core.get('dependencies') or [])
    if not yaml_deps.issubset(seeds):
        return False
    visited = set()
    queue = list(seeds)
    while queue:
        name = queue.pop()
        if name in visited:
            continue
        visited.add(name)
        if name in ws_pkgs:
            continue
        entry = pkgs.get(name)
        if not isinstance(entry, dict):
            return False
        pkg_type = entry.get('type')
        if pkg_type == 'local':
            p = entry.get('path')
            if not isinstance(p, str) or not (directory / p).is_dir():
                return False
        elif pkg_type == 'registry':
            ver = entry.get('version')
            if not isinstance(ver, str) or not (directory / '.spago/p' / f'{name}-{ver}').is_dir():
                return False
        elif pkg_type == 'git':
            rev = entry.get('rev')
            if not isinstance(rev, str):
                return False
            if not ((directory / '.spago/p' / name / rev).is_dir()
                    or (directory / '.spago/p' / f'{name}-{rev}').is_dir()):
                return False
        for dep in entry.get('dependencies') or []:
            if dep not in visited:
                queue.append(dep)
    return True


def prepare_spago_cache(directory, language, include_library=False):
    """Populate .spago/ and resolved spago.lock so embedded mu needs zero spago/purs."""
    cached_spago = ROOT / f'run/bak/{language}/spago'
    target_spago = directory / '.spago'
    if cached_spago.is_dir() and not target_spago.exists():
        shutil.copytree(cached_spago, target_spago)
    if include_library:
        return spago_cache_ready(directory)
    source_lock = ROOT / f'run/bak/{language}/spago.lock'
    if not source_lock.is_file():
        return spago_cache_ready(directory)
    lock = json.loads(source_lock.read_text())
    workspace = lock.get('workspace') or {}
    for entry in (workspace.get('extra_packages') or {}).values():
        if isinstance(entry, dict) and isinstance(entry.get('path'), str):
            entry['path'] = str((ROOT / entry['path']).resolve())
    for entry in (lock.get('packages') or {}).values():
        if isinstance(entry, dict) and entry.get('type') == 'local' and isinstance(entry.get('path'), str):
            entry['path'] = str((ROOT / entry['path']).resolve())
    (directory / 'spago.lock').write_text(json.dumps(lock, indent=2) + '\n')
    return spago_cache_ready(directory)


def sync_embedded_runtime(backend_directory):
    """Keep src/Gopurs/Runtime/{Source,Simd}.{go,js} in sync with runtime/* without Node."""
    pkg = json.loads((backend_directory / 'package.json').read_text())
    version = pkg.get('version') if isinstance(pkg.get('version'), str) and pkg.get('version') else '0.0.0'
    runtime = (backend_directory / 'runtime/runtime.go').read_text()
    header = (
        '// Generated by tools/build/embed-runtime.mjs from runtime/runtime.go and package.json.\n'
        '// Edit the Go source, then run npm run build.\n'
    )
    rt_json = json.dumps(runtime, ensure_ascii=False)
    ver_json = json.dumps(version, ensure_ascii=False)
    targets = [
        (backend_directory / 'src/Gopurs/Runtime/Source.js',
         header + f'export const runtimeGoCode = {rt_json};\nexport const gopursVersion = {ver_json};\n'),
        (backend_directory / 'src/Gopurs/Runtime/Source.go',
         header + f'package Gopurs_Runtime_Source\n\nvar RuntimeGoCode = {rt_json}\nvar GopursVersion = {ver_json}\n'),
    ]
    simd_specs = [
        ('simdAsmGoCode', 'SimdAsmGoCode', 'simd_asm.go'),
        ('simdGenericGoCode', 'SimdGenericGoCode', 'simd_generic.go'),
        ('simdArm64AsmCode', 'SimdArm64AsmCode', 'simd_arm64.s'),
        ('simdAmd64AsmCode', 'SimdAmd64AsmCode', 'simd_amd64.s'),
    ]
    simd_entries = [(js_name, go_name, json.dumps((backend_directory / 'runtime' / fname).read_text(), ensure_ascii=False))
                    for js_name, go_name, fname in simd_specs]
    simd_header = (
        '// Generated by tools/build/embed-runtime.mjs from runtime/simd_*.\n'
        '// Edit the runtime SIMD sources, then run npm run build.\n'
    )
    targets.extend([
        (backend_directory / 'src/Gopurs/Runtime/Simd.js',
         simd_header + ''.join(f'export const {js_name} = {val};\n' for js_name, _, val in simd_entries)),
        (backend_directory / 'src/Gopurs/Runtime/Simd.go',
         simd_header + 'package Gopurs_Runtime_Simd\n\n'
         + ''.join(f'var {go_name} = {val}\n' for _, go_name, val in simd_entries)),
    ])
    updated = []
    for path, expected in targets:
        previous = path.read_text() if path.is_file() else None
        if previous != expected:
            path.write_text(expected)
            updated.append(path)
    return updated


def prepare(directory, language, args, stable_cases=None):
    include_library = getattr(args, 'include_library', False)
    stable = getattr(args, 'stable', False)
    needs_library = include_library or (stable and any(c['kind'] == 'library' for c in (stable_cases or [])))
    marker = directory / '.altbak-native-workspace'
    identity = f'{ROOT}\n{language}\n'
    if directory.is_symlink() or directory == ROOT or directory in ROOT.parents:
        raise ValueError(f'Unsafe workspace: {directory}')
    if directory.exists() and any(directory.iterdir()) and (not marker.is_file() or marker.read_text() != identity):
        raise ValueError(f'Nonempty directory is not our isolated workspace: {directory}')
    if args.clean and directory.exists():
        shutil.rmtree(directory)
    directory.mkdir(parents=True, exist_ok=True)
    marker.write_text(identity)
    # Invalidate the previous build before touching its inputs; retain dependency caches.
    (directory / 'manifest.json').unlink(missing_ok=True)
    for name in ['src', 'output', 'logs']:
        target = directory / name
        if target.is_symlink():
            target.unlink()
        elif target.exists():
            shutil.rmtree(target)
    # Optional library/WIP sources are copied when needed; JSON diagnostics have separate workspaces.
    ignore_json = shutil.ignore_patterns('JsonTypedAst', 'JsonTypedAst.purs',
                                         'JsonTypedAst.go', 'JsonTypedAst.js',
                                         'JsonDecoding', 'JsonDecoding.purs',
                                         'JsonDecoding.go', 'JsonDecoding.js')
    shutil.copytree(ROOT / 'src', directory / 'src',
                    ignore=lambda source, names: ignore_json(source, names) | {
                        name for name in names
                        if is_library_source((Path(source) / name).relative_to(ROOT / 'src'))})
    entry = {'pure': 'App', 'ffi': 'AppFFI', 'fficc': 'AppFFICheatcode',
             'test': 'AppX', 'x': 'AppX'}[args.mode]
    if stable:
        entry = 'AppStable'
    elif include_library:
        entry = 'AppAll'
    if args.mode == 'test':
        # Only the workspace copy is replaced; the user's AppX never changes.
        (directory / 'src/AppX.purs').write_text(f'''module AppX where
import Prelude
import Effect (Effect)
import Bench (runBench)
import Test.{args.test} as Case
main :: Effect Unit
main = void $ runBench Case.describe Case.act
''')
    elif args.mode == 'x':
        for path in sorted((ROOT / 'srx').rglob('*')):
            if path.is_file():
                target = directory / 'src' / path.relative_to(ROOT / 'srx')
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copy2(path, target)
        (directory / 'var').mkdir(exist_ok=True)
    elif stable:
        if needs_library:
            copy_library_sources(directory / 'src', args.mode)
        (directory / 'src/AppStable.purs').write_text(generate_app_stable(stable_cases, args.mode))
    elif include_library:
        copy_library_sources(directory / 'src', args.mode)
    source = ROOT / f'run/bak/{language}/spago.{language}.yaml'
    config = re.sub(r'(?m)^(\s*path:\s*)"([^"\n]+)"',
                    lambda match: match[1] + json.dumps(str((ROOT / match[2]).resolve())), source.read_text())
    if needs_library:
        config = library_config(config)
    (directory / 'spago.yaml').write_text(config)
    prepare_spago_cache(directory, language, include_library=needs_library)
    # An independent lock/cache is kept per mode; no root links or config files are changed.
    return entry


def execute(binary, directory, env, args, name='results', stable_cases=None):
    if args.mode == 'x':
        (directory / 'var').mkdir(exist_ok=True)
    raw = directory / (name + '.log')
    with raw.open('w') as output:
        process = subprocess.Popen([str(binary)], cwd=directory, env=env, stdout=subprocess.PIPE,
                                   stderr=subprocess.STDOUT, text=True, bufsize=1)
        chunks = []
        assert process.stdout is not None
        for line in process.stdout:
            print(line, end='', flush=True)
            output.write(line)
            output.flush()
            chunks.append(line)
        code = process.wait()
    if code:
        raise RuntimeError(f'Benchmark exited {code}; see {raw}')
    if getattr(args, 'stable', False):
        result = validate_cases_output(''.join(chunks), stable_cases, args.mode)
    else:
        result = validate_output(''.join(chunks), args.mode, args.test, args.expected,
                                 include_library=getattr(args, 'include_library', False))
    write_json(directory / (name + '.json'), result)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument('language', choices=['go', 'rust'])
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument('--ffi', action='store_true')
    modes.add_argument('--fficc', action='store_true')
    modes.add_argument('--test')
    modes.add_argument('--x', action='store_true')
    selection = parser.add_mutually_exclusive_group()
    selection.add_argument('--stable', action='store_true',
                           help='Run only the Stable benchmarks listed for this backend in README.md')
    selection.add_argument('--wip-included', action='store_true',
                           help='Include all Stable + WIP benchmarks')
    parser.add_argument('--expected')
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument('--build-only', action='store_true')
    actions.add_argument('--run-only', action='store_true')
    parser.add_argument('-c', '--clean', action='store_true',
                        help='rebuild the backend compiler and clean this isolated workspace')
    parser.add_argument('-d', '--dev', action='store_true',
                        help='Go: use gopurs Dev and disable Go optimization/inlining for generated packages')
    parser.add_argument('--pgo', action='store_true', help='Go: train and rebuild, using the same GOGC')
    parser.add_argument('--pgo-profile', type=Path, help='Go: use an existing profile; avoids a training run')
    parser.add_argument('--build-dir', type=Path, help='override the isolated workspace directory')
    args = parser.parse_args()
    if args.test:
        args.test = args.test.removeprefix('Test.')
        if not re.fullmatch(r'[A-Z][A-Za-z0-9_]*(?:\.[A-Z][A-Za-z0-9_]*)*', args.test):
            parser.error('invalid --test module')
    args.mode = 'test' if args.test else 'x' if args.x else 'ffi' if args.ffi else 'fficc' if args.fficc else 'pure'
    args.include_library = bool(args.wip_included)
    if (args.include_library or args.stable) and args.mode not in {'pure', 'ffi', 'fficc'}:
        parser.error('--stable / --wip-included require the pure, FFI or imperative FFI suite')
    if (args.include_library or args.stable) and args.language == 'rust' and args.mode != 'pure':
        parser.error('Full/Stable FFI variants are configured for JS and Go only')
    stable_cases = None
    if args.stable:
        stable_cases = suite_plan(args.language, include_wip=False)['app_cases']
        if not stable_cases:
            parser.error(f'No Stable in-process benchmarks configured for {args.language} in README.md')
    else:
        expected_cases(args.mode, args.test, args.expected)  # Fail before writes/builds for unknown contracts.
    if args.include_library:
        library_cases()
    if args.run_only and args.clean:
        parser.error('--run-only is incompatible with --clean (requires a compiler and executable rebuild)')
    if args.language != 'go' and (args.pgo or args.pgo_profile):
        parser.error('PGO options are Go-only')
    if args.language != 'go' and args.dev:
        parser.error('--dev is Go-only')
    if args.pgo_profile:
        args.pgo = True
        args.pgo_profile = args.pgo_profile.resolve(strict=True)
    if args.pgo and args.build_only and not args.pgo_profile:
        parser.error('--build-only --pgo requires --pgo-profile; training executes the benchmark')
    key = args.mode + ('-' + args.test.replace('.', '-') if args.test else '')
    if args.stable:
        key = 'stable' if args.mode == 'pure' else f'{args.mode}-stable'
    elif args.include_library:
        key += '-wip-included'
    if args.pgo:
        key += '-pgo'
    if args.dev:
        key += '-dev'
    selected_directory = args.build_dir or ROOT / f'run/bak/{args.language}/modes/{key}'
    if selected_directory.is_symlink():
        raise ValueError('Build directory must not be a symlink')
    directory = selected_directory.resolve()
    env = os.environ.copy()
    env['PATH'] = str(ROOT / 'run/bak/js/node_modules/.bin') + os.pathsep + env['PATH']
    config = profile(args.language, args, env)
    if args.dev:
        print('[altbak/go] Build mode: DEV (--dev); generated Go packages use -N -l.', flush=True)
    print(f'{args.language}: mode={args.mode}, profile={json.dumps(config, sort_keys=True)}', flush=True)
    binary = directory / 'benchmark'
    manifest_path = directory / 'manifest.json'
    stable_labels = [c['readme_label'] for c in stable_cases] if args.stable else None
    if args.run_only:
        fingerprint = inputs(args.language, args.mode, args.include_library, stable=args.stable)
        manifest = json.loads(manifest_path.read_text())
        required = {'language': args.language, 'mode': args.mode, 'test': args.test,
                    'expected': args.expected, 'profile': config, 'inputs': fingerprint,
                    'include_library': args.include_library}
        if args.stable:
            required['stable'] = True
            required['stable_cases'] = stable_labels
        else:
            if manifest.get('stable'):
                raise ValueError('Stale or incompatible build (stable); rebuild without --run-only')
        for name, value in required.items():
            if manifest.get(name) != value:
                raise ValueError(f'Stale or incompatible build ({name}); rebuild without --run-only')
        if args.pgo_profile and digest(args.pgo_profile) != manifest.get('pgo_profile_sha256'):
            raise ValueError('Requested PGO profile differs from the compiled profile')
        if digest(binary) != manifest['binary_sha256']:
            raise ValueError('Executable SHA differs from its build manifest')
        execute(binary, directory, env, args, stable_cases=stable_cases)
        return
    library_fingerprint = library_inputs(args.mode) if (args.include_library or args.stable) else None
    entry = prepare(directory, args.language, args, stable_cases=stable_cases)
    logs = directory / 'logs'
    logs.mkdir(exist_ok=True)
    commands = []
    if args.clean:
        backend_name = 'gopurs' if args.language == 'go' else 'purust'
        backend_directory = ROOT.parent / backend_name / backend_name
        if args.language == 'go':
            if env.get('GOPURS_JS') == '1':
                commands.append(logged(['npm', 'run', 'build', '--silent'], backend_directory,
                                       logs / 'compiler-build.log', env))
            elif (env.get('GOPURS_LEGACY_BOOTSTRAP') != '1'
                  and (backend_directory / 'bin/gopurs-native').is_file()
                  and os.access(backend_directory / 'bin/gopurs-native', os.X_OK)
                  and (backend_directory / 'tools/bootstrap-selfhosted.sh').is_file()):
                # Pure self-hosted Go bootstrap using embedded mu + PBO (zero purs/spago/node).
                sync_embedded_runtime(backend_directory)
                bootstrap_cmd = ['bash', 'tools/bootstrap-selfhosted.sh', '--install']
                if env.get('GOPURS_BOOTSTRAP_STAGES') != '2':
                    bootstrap_cmd.insert(2, '--once')
                commands.append(logged(bootstrap_cmd, backend_directory,
                                       logs / 'compiler-build.log', compiler_build_env('gopurs', env)))
            else:
                commands.append(logged(['npm', 'run', 'build:native', '--silent'], backend_directory,
                                       logs / 'compiler-build.log', compiler_build_env('gopurs', env)))
        else:
            if env.get('PURUST_JS') == '1':
                commands.append(logged(['npm', 'run', 'build', '--silent'], backend_directory,
                                       logs / 'compiler-build.log', env))
            elif (backend_directory / 'tools/build-native.sh').is_file():
                commands.append(logged(['bash', 'tools/build-native.sh'], backend_directory,
                                       logs / 'compiler-build.log', compiler_build_env('purust', env)))
            else:
                commands.append(logged(['npm', 'run', 'build:native', '--silent'], backend_directory,
                                       logs / 'compiler-build.log', compiler_build_env('purust', env)))
    # --clean changes the compiler artifacts; record them after rebuilding.
    fingerprint = inputs(args.language, args.mode, args.include_library, stable=args.stable)
    use_legacy_spago = (
        env.get('PURS_IRIS') == '1'
        or (args.language == 'go' and (env.get('GOPURS_LEGACY_SPAGO') == '1' or env.get('GOPURS_JS') == '1'))
        or (args.language == 'rust' and (env.get('PURUST_LEGACY_SPAGO') == '1' or env.get('PURUST_JS') == '1'))
    )
    if not use_legacy_spago:
        # Ensure .spago/p and spago.lock cover all spago.yaml dependencies (fetch only, never purs).
        if not spago_cache_ready(directory):
            (directory / 'spago.lock').unlink(missing_ok=True)
            commands.append(logged(['spago', 'fetch'], directory, logs / 'spago-fetch.log', env))
    if use_legacy_spago:
        spago_env = env
        if env.get('PURS_IRIS') == '1':
            iris_shim = Path(env.get('PURS_IRIS_SHIM') or (ROOT.parent / 'purescript-iris/tools/iris-purs-shim'))
            if not (iris_shim.is_file() and os.access(iris_shim, os.X_OK)):
                raise RuntimeError(f'PURS_IRIS=1 requires executable iris shim: {iris_shim}')
            iris_bin = directory / '.iris-bin'
            iris_bin.mkdir(exist_ok=True)
            iris_purs = iris_bin / 'purs'
            iris_purs.unlink(missing_ok=True)
            iris_purs.symlink_to(iris_shim.resolve())
            spago_env = dict(env, PATH=str(iris_bin) + os.pathsep + env['PATH'])
            print(f'[altbak/{args.language}] Frontend: iris ({iris_shim})', flush=True)
        commands.append(logged(['spago', 'build'], directory, logs / 'spago.log', spago_env))
    if args.language == 'go':
        backend = ROOT.parent / 'gopurs/gopurs/bin/gopurs'
        project = directory / 'output'
        if use_legacy_spago:
            ports = go_dependency_ports((directory / 'spago.yaml').read_text(), directory)
            if ports:
                # Package/overlay exports run go list -mod=readonly inside gopurs.
                # Prepare exact declared versions after cleanup and before that call.
                commands.append(logged(['node', go_dependency_helper(), project, *ports],
                                       directory, logs / 'go-dependencies.log', env))
            commands.append(logged([backend, '--main', entry, *(['--dev'] if args.dev else [])],
                                   directory, logs / 'backend.log', env))
            if not (project / 'main/main.go').is_file():
                raise RuntimeError('Gopurs did not generate main/main.go')
            commands.append(logged(['go', 'mod', 'tidy'], project, logs / 'modules.log', env))
        elif not args.dev and not args.pgo:
            # Autonomous single-command build: embedded mu + PBO + Go codegen + go build.
            commands.append(logged([backend, '--spago', '--main', entry, '-o', binary],
                                   directory, logs / 'backend.log', env))
            if not (project / 'main/main.go').is_file():
                raise RuntimeError('Gopurs did not generate main/main.go')
        else:
            # Embedded mu + PBO + Go codegen (zero purs/spago/node); keep driver go build
            # for --dev (-gcflags=gopurs/output/...=-N -l) and --pgo training passes.
            commands.append(logged([backend, '--spago', '--main', entry, *(['--dev'] if args.dev else [])],
                                   directory, logs / 'backend.log', env))
            if not (project / 'main/main.go').is_file():
                raise RuntimeError('Gopurs did not generate main/main.go')
        profile_path = args.pgo_profile
        if args.pgo and profile_path is None:
            commands.append(logged(['go', 'build', *config['go_build_flags'], '-pgo=off',
                                    '-o', directory / 'training', './main'], project,
                                   logs / 'training-build.log', env))
            profile_path = directory / 'cpu.prof'
            profile_path.unlink(missing_ok=True)
            training_env = dict(env, PPROF='1')
            execute(directory / 'training', directory, training_env, args, 'training-results', stable_cases=stable_cases)
            if not profile_path.is_file() or not profile_path.stat().st_size:
                raise RuntimeError('PGO training produced no profile')
        if use_legacy_spago or args.dev or args.pgo:
            commands.append(logged(['go', 'build', *config['go_build_flags'],
                                    '-pgo=' + (str(profile_path) if profile_path else 'off'),
                                    '-o', binary, './main'], project, logs / 'build.log', env))
        toolchain = subprocess.check_output(['go', 'version'], text=True, env=env).strip()
    else:
        backend = ROOT.parent / 'purust/purust/bin/purust'
        command = [backend, *([] if use_legacy_spago else ['--spago']),
                   '--main', entry, '--source', 'output', '--out', 'output/purust_output']
        if args.mode == 'x':
            command.append('--threaded')
        commands.append(logged(command, directory, logs / 'backend.log', env))
        project = directory / 'output/purust_output'
        if not (project / 'Cargo.toml').is_file() or not (project / 'src/main.rs').is_file():
            raise RuntimeError('Purust did not generate a Rust executable project')
        target = directory / 'target'
        commands.append(logged(['cargo', 'build', '--release', '--target-dir', target, '--bin', 'purust_output'],
                               project, logs / 'build.log', env))
        shutil.copy2(target / 'release/purust_output', binary)
        toolchain = subprocess.check_output(['rustc', '--version'], text=True, env=env).strip()
    if fingerprint != inputs(args.language, args.mode, args.include_library, stable=args.stable):
        raise RuntimeError('Sources changed during build; no executable manifest was accepted')
    if (args.include_library or args.stable) and library_fingerprint != library_inputs(args.mode):
        raise RuntimeError('Library sources or oracles changed during build; no executable manifest was accepted')
    manifest = {'language': args.language, 'mode': args.mode, 'test': args.test, 'expected': args.expected,
                'include_library': args.include_library,
                'entry': entry, 'profile': config, 'inputs': fingerprint, 'binary_sha256': digest(binary),
                'toolchain': toolchain, 'commands': commands}
    if args.stable:
        manifest['stable'] = True
        manifest['stable_cases'] = stable_labels
    if args.language == 'go' and args.pgo:
        manifest['pgo_profile_sha256'] = digest(profile_path)
    write_json(manifest_path, manifest)
    print(f'Built {binary}; manifest {manifest_path}', flush=True)
    if not args.build_only:
        execute(binary, directory, env, args, stable_cases=stable_cases)


if __name__ == '__main__':
    try:
        main()
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        print(f'ERROR: {error}', file=sys.stderr)
        sys.exit(1)
