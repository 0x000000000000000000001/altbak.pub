#!/usr/bin/env python3
"""Runner contracts with simulated tools: no compiler or benchmark is launched."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[3]
spec = importlib.util.spec_from_file_location('native_driver', ROOT / 'bin/native/driver.py')
driver = importlib.util.module_from_spec(spec)
spec.loader.exec_module(driver)


class RunnerContracts(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.root = Path(self.temporary.name) / 'project'
        self.root.mkdir()
        for path, contents in {
            'src/common/AppX.purs': 'user-owned AppX', 'src/core/Test/Fib/Fib.purs': 'source',
            'src/extended/AppX.purs': 'extended entry', 'src/extended/Test/Extended.purs': 'extended source',
            'run/bak/go/spago.go.yaml': 'package:\n  dependencies:\n    - prelude\npath: "../gopurs/gopurs-prelude"\n',
            'run/bak/rust/spago.rust.yaml': 'package:\n  dependencies:\n    - prelude\npath: "../purust/purust-prelude"\n',
        }.items():
            target = self.root / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(contents)
        self.directory = self.root / 'work'
        self.root_patch = patch.object(driver, 'ROOT', self.root)
        self.root_patch.start()
        self.addCleanup(self.root_patch.stop)
        self.addCleanup(self.temporary.cleanup)

    def args(self, **kwargs):
        return argparse.Namespace(clean=False, mode='test', test='Fib', dev=False, **kwargs)

    def test_workspace_preserves_appx_and_absolutizes_package_paths(self):
        driver.prepare(self.directory, 'go', self.args())
        self.assertEqual((self.root / 'src/common/AppX.purs').read_text(), 'user-owned AppX')
        self.assertIn('import Test.Fib as Case', (self.directory / 'src/AppX.purs').read_text())
        self.assertIn(str(self.root.parent / 'gopurs/gopurs-prelude'), (self.directory / 'spago.yaml').read_text())
        args = self.args(); args.mode='x'
        driver.prepare(self.directory, 'go', args)
        self.assertEqual((self.directory / 'src/AppX.purs').read_text(), 'extended entry')
        self.assertEqual((self.root / 'src/common/AppX.purs').read_text(), 'user-owned AppX')

    def test_unowned_directory_rejected_and_manifest_invalidated(self):
        self.directory.mkdir(); (self.directory / 'user.txt').write_text('keep')
        with self.assertRaises(ValueError):
            driver.prepare(self.directory, 'go', self.args())
        self.assertEqual((self.directory / 'user.txt').read_text(), 'keep')
        (self.directory / 'user.txt').unlink()
        driver.prepare(self.directory, 'go', self.args())
        (self.directory / 'manifest.json').write_text('old build')
        driver.prepare(self.directory, 'go', self.args())
        self.assertFalse((self.directory / 'manifest.json').exists())

    def test_go_gc_and_rust_explicit_profile(self):
        args = self.args(pgo=False)
        normal = {'PPROF':'1'}; pgo = {'PPROF':'1'}
        first = driver.profile('go', args, normal)
        args.pgo=True
        second = driver.profile('go', args, pgo)
        self.assertEqual(first['GOGC'], second['GOGC'])
        self.assertEqual(first['GOGC'], '800')
        self.assertEqual(first['go_build_flags'], [])
        args.dev = True
        dev_env = {'GOFLAGS': '-trimpath'}
        dev = driver.profile('go', args, dev_env)
        self.assertEqual(dev['go_build_flags'], ['-gcflags=gopurs/output/...=-N -l'])
        self.assertEqual(dev_env['GOFLAGS'], '-trimpath')
        self.assertNotIn('PPROF', normal)
        env = {}; result = driver.profile('rust', args, env)
        self.assertEqual(result['CARGO_PROFILE_RELEASE_OPT_LEVEL'], '3')
        self.assertEqual(result['CARGO_PROFILE_RELEASE_DEBUG'], 'false')
        env = {'CARGO_PROFILE_RELEASE_OPT_LEVEL':'1'}
        self.assertEqual(driver.profile('rust', args, env)['CARGO_PROFILE_RELEASE_OPT_LEVEL'], '1')

    def test_build_only_run_only_and_stale_manifest(self):
        # Fake only tool effects; the production orchestration and manifest code run unchanged.
        def tools(command, directory, log, env):
            command=list(map(str, command))
            if 'gopurs' in command[0]:
                target=directory/'output/main/main.go'; target.parent.mkdir(parents=True); target.write_text('generated')
                if '-o' in command:
                    Path(command[command.index('-o')+1]).write_text('compiled')
            if command[:2] == ['go','build']:
                Path(command[command.index('-o')+1]).write_text('compiled')
            return command
        argv=['driver.py','go','--ffi','--build-only','--build-dir',str(self.directory)]
        with patch.object(sys,'argv',argv), patch.object(driver,'expected_cases'), \
             patch.object(driver,'inputs',return_value={'source':'abc'}), \
             patch.object(driver,'logged',side_effect=tools), \
             patch.object(driver.subprocess,'check_output',return_value='go test'), \
             patch.object(driver,'execute') as execute:
            driver.main(); execute.assert_not_called()
            argv[3]='--run-only'; driver.main(); execute.assert_called_once()
            argv[2]='--fficc'
            with self.assertRaisesRegex(ValueError,'mode'):
                driver.main()
            argv[2]='--ffi'; (self.directory/'benchmark').write_text('other executable')
            with self.assertRaisesRegex(ValueError,'SHA'):
                driver.main()

    def test_go_dependency_pins_precede_backend_after_workspace_cleanup(self):
        port = self.root.parent / 'selected library'
        port.mkdir()
        (port / 'go-dependencies.json').write_text(json.dumps({
            'schema': 1, 'require': {'example.test/regex': 'v1.2.3'}}))
        # An unrelated sibling must not supply dependencies to this application.
        unrelated = self.root.parent / 'unselected library'
        unrelated.mkdir()
        (unrelated / 'go-dependencies.json').write_text('invalid manifest')
        (self.root / 'run/bak/go/spago.go.yaml').write_text(
            'workspace:\n  extraPackages:\n    selected:\n      path: '
            + json.dumps(str(port)) + '\n')
        helper = self.root.parent / 'gopurs/gopurs/tools/library-go-dependencies.mjs'
        for clean, fail in [(False, False), (True, False), (True, True)]:
            with self.subTest(clean=clean, fail=fail):
                driver.prepare(self.directory, 'go', self.args())
                (self.directory / 'output').mkdir()
                (self.directory / 'output/go.mod').write_text('stale dependency')
                calls = []

                def tools(command, directory, log, env):
                    command = list(map(str, command)); calls.append(command)
                    self.assertEqual(env['GOPURS_GO_PACKAGES'], '1')
                    self.assertEqual(env['GOPURS_GO_PACKAGE_OVERLAY'], '1')
                    project = self.directory / 'output'
                    if command[0] == 'node':
                        self.assertEqual(command, ['node', str(helper), str(project.resolve()), str(port.resolve())])
                        self.assertFalse((project / 'go.mod').exists(), 'cleanup must precede preparation')
                        if fail:
                            raise RuntimeError('dependency preparation failed')
                        project.mkdir(exist_ok=True)
                        (project / 'go.mod').write_text('module gopurs/output\nrequire example.test/regex v1.2.3\n')
                    elif Path(command[0]).name == 'gopurs':
                        self.assertTrue((project / 'go.mod').is_file(), 'dependency pin missing before backend')
                        self.assertIn('v1.2.3', (project / 'go.mod').read_text())
                        target = project / 'main/main.go'; target.parent.mkdir(); target.write_text('generated')
                    elif command[:2] == ['go', 'build']:
                        Path(command[command.index('-o') + 1]).write_text('compiled')
                    return command

                argv = ['driver.py', 'go', '--build-only', '--build-dir', str(self.directory)]
                if clean: argv.append('--clean')
                with patch.dict(os.environ, {'GOPURS_GO_PACKAGES': '1', 'GOPURS_GO_PACKAGE_OVERLAY': '1',
                                             'GOPURS_LEGACY_SPAGO': '1'}), \
                     patch.object(sys, 'argv', argv), patch.object(driver, 'expected_cases'), \
                     patch.object(driver, 'inputs', return_value={'source': 'abc'}), \
                     patch.object(driver, 'logged', side_effect=tools), \
                     patch.object(driver.subprocess, 'check_output', return_value='go test'):
                    if fail:
                        with self.assertRaisesRegex(RuntimeError, 'dependency preparation failed'):
                            driver.main()
                        self.assertFalse(any(Path(c[0]).name == 'gopurs' for c in calls))
                        self.assertFalse((self.directory / 'manifest.json').exists())
                    else:
                        driver.main()
                        self.assertEqual(sum(c[0] == 'node' for c in calls), 1)
                        self.assertTrue((self.directory / 'manifest.json').exists())
                        calls.clear()
                        argv.remove('--build-only'); argv.append('--run-only')
                        if '--clean' in argv: argv.remove('--clean')
                        with patch.object(driver, 'execute') as execute:
                            driver.main(); execute.assert_called_once()
                        self.assertEqual(calls, [])

    def test_go_dependency_manifests_and_helper_invalidate_saved_inputs(self):
        port = self.root.parent / 'selected library'; port.mkdir()
        dependency = port / 'go-dependencies.json'
        dependency.write_text('{"schema":1,"require":{"example.test/regex":"v1.2.3"}}')
        config = 'workspace:\n  extraPackages:\n    selected:\n      path: "../selected library"\n'
        (self.root / 'run/bak/go/spago.go.yaml').write_text(config)
        helper = driver.go_dependency_helper(); helper.parent.mkdir(parents=True)
        helper.write_text('helper v1')
        for relative in ['bin/native/driver.py', 'bin/go/run', 'bin/benchmark/validate.py',
                         'bin/benchmark/go_profile.py', 'bin/benchmark/status_suite.py',
                         'bin/benchmark/cases.json']:
            path = self.root / relative; path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text('fixture')
        with patch.object(driver, '__file__', str(self.root / 'bin/native/driver.py')):
            first = driver.inputs('go')
            key = str(dependency.resolve())
            self.assertEqual(first[key], driver.digest(dependency))
            self.assertEqual(first[str(helper)], driver.digest(helper))
            dependency.write_text(dependency.read_text().replace('v1.2.3', 'v1.2.4'))
            second = driver.inputs('go')
            self.assertNotEqual(first[key], second[key])
            helper.write_text('helper v2')
            self.assertNotEqual(second[str(helper)], driver.inputs('go')[str(helper)])

    def test_cli_rejects_incompatible_modes_before_build(self):
        for arguments in [['go','--ffi','--fficc'], ['go','--test','bad/name'],
                          ['go', '--wip'], ['go', '--wip-included', '--x'],
                          ['rust','--pgo'], ['rust', '--dev'], ['go','--pgo','--build-only'],
                          ['go','--run-only','--clean'], ['rust','--run-only','--clean']]:
            with self.subTest(arguments=arguments), patch.object(sys,'argv',['driver.py']+arguments), \
                 patch.object(driver,'expected_cases'), patch.object(driver,'prepare') as prepare, \
                 patch.object(driver,'logged') as logged, patch.object(driver,'inputs') as inputs:
                with self.assertRaises(SystemExit): driver.main()
                prepare.assert_not_called()
                logged.assert_not_called()
                inputs.assert_not_called()

    def test_clean_rebuilds_compiler_before_snapshot_and_executable(self):
        for language, selectors, script, host, dev in [
            ('go', {'GOPURS_LEGACY_BOOTSTRAP': '1', 'GOPURS_LEGACY_SPAGO': '1'}, 'build:native', 'native', False),
            ('go', {'GOPURS_JS': '1'}, 'build', 'js', False),
            ('go', {'GOPURS_LEGACY_BOOTSTRAP': '1', 'GOPURS_LEGACY_SPAGO': '1'}, 'build:native', 'native', True),
            ('go', {'GOPURS_JS': '1'}, 'build', 'js', True),
            ('rust', {'PURUST_JS': '1'}, 'build', 'js', False),
        ]:
            for clean in [False, True]:
                with self.subTest(language=language, host=host, clean=clean, dev=dev):
                    directory = self.root / f'{language}-{host}-{clean}-{dev}'
                    driver.prepare(directory, language, self.args())
                    (directory / 'old-artifact').write_text('cached')
                    versions = {'js': 'old', 'native': 'old'}
                    events = []
                    backend_name = 'gopurs' if language == 'go' else 'purust'
                    backend_directory = self.root.parent / backend_name / backend_name
                    compiler_command = ['npm', 'run', script, '--silent']

                    def inputs(selected):
                        self.assertEqual(selected, language)
                        events.append(('snapshot', versions[host]))
                        return {'compiler': dict(versions), 'source': 'unchanged'}

                    def tools(command, working_directory, log, env):
                        command = list(map(str, command))
                        events.append(('command', command))
                        if command[0] == 'npm':
                            self.assertFalse(any('gcflags' in arg for arg in command))
                            self.assertEqual(env.get('GOFLAGS'), '-trimpath')
                            self.assertEqual(working_directory, backend_directory)
                            self.assertEqual(log, (directory / 'logs/compiler-build.log').resolve())
                            self.assertFalse((directory / 'old-artifact').exists())
                            # Rebuilding JS does not refresh the native executable.
                            versions['js'] = 'rebuilt'
                            if command[2] == 'build:native':
                                versions['native'] = 'rebuilt'
                        elif Path(command[0]).name == 'gopurs':
                            self.assertEqual(command[1:], ['--main', 'AppStable', *(['--dev'] if dev else [])])
                            self.assertEqual(versions[host], 'rebuilt' if clean else 'old',
                                             'the selected compiler still embeds the old runtime')
                            target = directory / 'output/main/main.go'
                            target.parent.mkdir(parents=True)
                            target.write_text('generated')
                        elif Path(command[0]).name == 'purust':
                            project = directory / 'output/purust_output'
                            (project / 'src').mkdir(parents=True)
                            (project / 'Cargo.toml').write_text('generated')
                            (project / 'src/main.rs').write_text('generated')
                        elif command[:2] == ['go', 'build']:
                            self.assertEqual([arg for arg in command if arg.startswith('-gcflags=')],
                                             ['-gcflags=gopurs/output/...=-N -l'] if dev else [])
                            Path(command[command.index('-o') + 1]).write_text('compiled')
                        elif command[:2] == ['cargo', 'build']:
                            target = directory / 'target/release/purust_output'
                            target.parent.mkdir(parents=True)
                            target.write_text('compiled')
                        return command

                    argv = ['driver.py', language, '--build-only', '--build-dir', str(directory)]
                    if clean:
                        argv.append('--clean')
                    if dev:
                        argv.append('-d')
                    with patch.dict(os.environ, {'GOPURS_JS': '0', 'GOPURS_RUST': '0',
                                                 'GOFLAGS': '-trimpath', **selectors}), \
                         patch.object(sys, 'argv', argv), patch.object(driver, 'expected_cases'), \
                         patch.object(driver, 'inputs', side_effect=inputs), \
                         patch.object(driver, 'logged', side_effect=tools), \
                         patch.object(driver.subprocess, 'check_output', return_value='simulated toolchain'), \
                         patch.object(driver, 'execute') as execute:
                        driver.main()
                        execute.assert_not_called()
                    manifest = json.loads((directory / 'manifest.json').read_text())
                    commands = manifest['commands']
                    self.assertEqual(manifest['inputs']['compiler'], versions)
                    self.assertEqual(sum(command[0] == 'npm' for command in commands), int(clean))
                    self.assertEqual((directory / 'old-artifact').exists(), not clean)
                    if clean:
                        self.assertEqual(events[0], ('command', compiler_command))
                        self.assertEqual(events[1], ('snapshot', 'rebuilt'))
                        self.assertEqual(commands[1], ['spago', 'build'])
                    else:
                        self.assertEqual(commands[0], ['spago', 'build'])

    def test_dev_aliases_modes_and_saved_profile(self):
        def tools(command, directory, log, env):
            command = list(map(str, command))
            if Path(command[0]).name == 'gopurs':
                self.assertEqual(command[-1], '--dev')
                target = directory / 'output/main/main.go'
                target.parent.mkdir(parents=True)
                target.write_text('generated')
            if command[:2] == ['go', 'build']:
                self.assertNotIn('--dev', command)
                self.assertIn('-gcflags=gopurs/output/...=-N -l', command)
                Path(command[command.index('-o') + 1]).write_text('compiled')
            return command

        for flag in ['-d', '--dev']:
            for mode, key in [([], 'stable'), (['--wip-included'], 'pure-wip-included'),
                              (['--ffi'], 'ffi-stable'), (['--fficc'], 'fficc-stable'),
                              (['--x'], 'x'), (['--test', 'Test.Fib'], 'test-Fib')]:
                with self.subTest(flag=flag, mode=mode):
                    argv = ['driver.py', 'go', flag, *mode, '--build-only']
                    directory = self.root / 'run/bak/go/modes' / (key + '-dev')
                    with patch.object(sys, 'argv', argv), patch.object(driver, 'expected_cases'), \
                         patch.object(driver, 'inputs', return_value={'source': 'abc'}), \
                         patch.object(driver, 'logged', side_effect=tools), \
                         patch.object(driver.subprocess, 'check_output', return_value='go test'), \
                         patch.object(driver, 'execute') as execute:
                        driver.main()
                        execute.assert_not_called()
                        manifest = json.loads((directory / 'manifest.json').read_text())
                        if key in ('stable', 'pure-wip-included'):
                            self.assertEqual(manifest['selection'], 'wip-included' if '--wip-included' in mode else 'stable')
                            self.assertEqual(manifest['entry'], 'AppWip' if '--wip-included' in mode else 'AppStable')
                        self.assertEqual(manifest['profile']['backend_profile'], 'dev')
                        self.assertEqual(manifest['profile']['go_build_flags'],
                                         ['-gcflags=gopurs/output/...=-N -l'])
                        argv[argv.index('--build-only')] = '--run-only'
                        driver.main()
                        execute.assert_called_once()
                        del manifest['profile']['go_build_flags']
                        (directory / 'manifest.json').write_text(json.dumps(manifest))
                        with self.assertRaisesRegex(ValueError, 'profile'):
                            driver.main()
                        execute.assert_called_once()
                        argv.remove(flag)
                        argv.extend(['--build-dir', str(directory)])
                        with self.assertRaisesRegex(ValueError, 'profile'):
                            driver.main()
                        execute.assert_called_once()

    def test_dev_pgo_training_and_final_share_go_flags(self):
        for supplied_profile in [False, True]:
            with self.subTest(supplied_profile=supplied_profile):
                directory = self.root / ('pgo-profile' if supplied_profile else 'pgo-training')
                commands = []

                def tools(command, working_directory, log, env):
                    command = list(map(str, command))
                    commands.append(command)
                    self.assertEqual(env['GOFLAGS'], '-trimpath')
                    if Path(command[0]).name == 'gopurs':
                        target = directory / 'output/main/main.go'
                        target.parent.mkdir(parents=True)
                        target.write_text('generated')
                    if command[:2] == ['go', 'build']:
                        Path(command[command.index('-o') + 1]).write_text('compiled')
                    return command

                def execute(binary, working_directory, env, args, name='results', selected_cases=None):
                    if name == 'training-results':
                        self.assertEqual(env['PPROF'], '1')
                        (directory / 'cpu.prof').write_text('trained profile')

                argv = ['driver.py', 'go', '--dev', '--pgo', '--build-dir', str(directory)]
                if supplied_profile:
                    source_profile = self.root / 'existing.prof'
                    source_profile.write_text('existing profile')
                    argv.extend(['--pgo-profile', str(source_profile), '--build-only'])
                with patch.object(sys, 'argv', argv), patch.dict(os.environ, {'GOFLAGS': '-trimpath'}), \
                     patch.object(driver, 'expected_cases'), \
                     patch.object(driver, 'inputs', return_value={'source': 'abc'}), \
                     patch.object(driver, 'logged', side_effect=tools), \
                     patch.object(driver.subprocess, 'check_output', return_value='go test'), \
                     patch.object(driver, 'execute', side_effect=execute) as run:
                    driver.main()
                    self.assertEqual(run.call_count, 0 if supplied_profile else 2)
                builds = [command for command in commands if command[:2] == ['go', 'build']]
                self.assertEqual(len(builds), 1 if supplied_profile else 2)
                for command in builds:
                    self.assertIn('-gcflags=gopurs/output/...=-N -l', command)
                if not supplied_profile:
                    self.assertIn('-pgo=off', builds[0])
                profile_path = source_profile if supplied_profile else directory / 'cpu.prof'
                self.assertIn('-pgo=' + str(profile_path.resolve()), builds[-1])
                manifest = json.loads((directory / 'manifest.json').read_text())
                self.assertEqual(manifest['pgo_profile_sha256'], driver.digest(profile_path))

    def test_failed_compiler_rebuild_stops_before_frontend_and_manifest(self):
        for language in ['go', 'rust']:
            with self.subTest(language=language):
                directory = self.root / f'failed-{language}'
                driver.prepare(directory, language, self.args())
                (directory / 'manifest.json').write_text('previous build')
                commands = []

                def tools(command, *unused):
                    commands.append(list(map(str, command)))
                    raise RuntimeError('compiler failed')

                argv = ['driver.py', language, '--clean', '--build-only', '--build-dir', str(directory)]
                with patch.dict(os.environ, {'GOPURS_JS': '0', 'GOPURS_LEGACY_BOOTSTRAP': '1',
                                             'PURUST_JS': '1'}), \
                     patch.object(sys, 'argv', argv), patch.object(driver, 'expected_cases'), \
                     patch.object(driver, 'logged', side_effect=tools), \
                     patch.object(driver, 'inputs', return_value={}) as inputs, \
                     patch.object(driver, 'execute') as execute:
                    with self.assertRaisesRegex(RuntimeError, 'compiler failed'):
                        driver.main()
                    script = 'build:native' if language == 'go' else 'build'
                    self.assertEqual(commands, [['npm', 'run', script, '--silent']])
                    inputs.assert_not_called()
                    execute.assert_not_called()
                self.assertFalse((directory / 'manifest.json').exists())


if __name__ == '__main__':
    unittest.main()
