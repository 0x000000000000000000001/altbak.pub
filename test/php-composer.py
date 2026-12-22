#!/usr/bin/env python3
"""Exercise locked preparation with the real pinned Composer, entirely offline."""
import contextlib
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / 'bin/php'))
import driver


class ComposerPreparation(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory(prefix='polypurs-composer-')
        self.addCleanup(self.temporary.cleanup)
        self.directory = Path(self.temporary.name).resolve()
        self.php = shutil.which(os.environ.get('PHP', 'php'))
        self.env = dict(os.environ, COMPOSER_DISABLE_NETWORK='1',
                        COMPOSER_HOME=str(self.directory / 'home'),
                        COMPOSER_CACHE_DIR=str(self.directory / 'cache'))
        (self.directory / 'output').mkdir()
        # Use a minimal empty-packages manifest so Composer installs completely offline.
        manifest = {'require': {'php': '>=8.1'}}
        driver.write_json(self.directory / 'composer.json', manifest)
        lock = json.loads((ROOT / 'run/bak/php/composer.lock').read_text())
        probe = ROOT / 'bin/php/composer-state.php'
        phar = ROOT / 'bin/php/composer.phar'
        context = json.loads(subprocess.check_output(
            [self.php, '-d', 'xdebug.mode=off', str(probe), str(phar), str(self.directory / 'composer.json')],
            cwd=self.directory, env=self.env, text=True))
        lock['content-hash'] = context['content-hash']
        lock['packages'] = []
        driver.write_json(self.directory / 'composer.lock', lock)
        self.lock_bytes = (self.directory / 'composer.lock').read_bytes()

    def prepare(self):
        with contextlib.redirect_stdout(io.StringIO()):
            return driver.prepare_composer(self.directory, self.php, self.env,
                                           self.directory / 'composer.log')

    def state(self):
        return {str(p.relative_to(self.directory)): (p.read_bytes(), p.stat().st_mtime_ns)
                for p in (self.directory / 'vendor').rglob('*') if p.is_file()}

    def execute(self):
        return subprocess.check_output([self.php, '-r',
            'require "vendor/autoload.php"; echo "ok";'],
            cwd=self.directory, text=True)

    def test_fresh_then_reuse_preserves_vendor_across_output_rebuild(self):
        self.assertEqual(self.prepare()['status'], 'installed')
        before = self.state()
        stamp = (self.directory / '.composer-prepared.json').stat().st_mtime_ns
        self.assertEqual(self.execute(), 'ok')
        shutil.rmtree(self.directory / 'output')
        (self.directory / 'output').mkdir()
        with patch.object(driver, 'logged', side_effect=AssertionError('unexpected Composer install')):
            self.assertEqual(self.prepare(), {'status': 'reused', 'commands': []})
        self.assertEqual(self.state(), before)
        self.assertEqual((self.directory / '.composer-prepared.json').stat().st_mtime_ns, stamp)
        self.assertEqual(self.execute(), 'ok')
        self.assertEqual((self.directory / 'composer.lock').read_bytes(), self.lock_bytes)

    def test_missing_edited_extra_files_and_broken_links_are_repaired(self):
        self.prepare()
        original = driver.vendor_artifacts(self.directory)
        target = self.directory / 'vendor/autoload.php'
        for damage in ['missing', 'edited', 'extra', 'link']:
            with self.subTest(damage=damage):
                if damage == 'missing':
                    target.unlink()
                elif damage == 'edited':
                    target.write_text('<?php throw new Exception("edited");')
                elif damage == 'extra':
                    (self.directory / 'vendor/extra.php').write_text('extra')
                else:
                    (self.directory / 'vendor/broken-link').symlink_to(self.directory / 'absent')
                self.assertEqual(self.prepare()['status'], 'installed')
                self.assertEqual(driver.vendor_artifacts(self.directory), original)
                self.assertEqual(self.execute(), 'ok')

    def test_lock_is_required_and_stale_lock_is_rejected_before_install(self):
        self.prepare()
        lock = self.directory / 'composer.lock'
        lock.unlink()
        with patch.object(driver, 'logged', side_effect=AssertionError('unexpected install')):
            with self.assertRaisesRegex(ValueError, 'Missing composer.lock'):
                self.prepare()
            lock.write_bytes(self.lock_bytes)
            root = self.directory / 'composer.json'
            data = json.loads(root.read_text())
            data['require']['ext-json'] = '*'
            driver.write_json(root, data)
            with self.assertRaisesRegex(ValueError, 'composer.lock is stale'):
                self.prepare()

    def test_corrupt_state_and_configuration_change_invalidate_reuse(self):
        self.prepare()
        (self.directory / '.composer-prepared.json').write_text('{broken')
        self.assertEqual(self.prepare()['status'], 'installed')
        # Global Composer configuration affects installation/autoloading too.
        config = self.directory / 'home/config.json'
        driver.write_json(config, {'config': {'optimize-autoloader': True}})
        self.assertEqual(self.prepare()['status'], 'installed')
        self.assertEqual(self.prepare()['status'], 'reused')

    def test_failed_install_cannot_authorize_reuse(self):
        self.prepare()
        (self.directory / 'vendor/autoload.php').unlink()
        with patch.object(driver, 'logged', side_effect=RuntimeError('interrupted install')):
            with self.assertRaisesRegex(RuntimeError, 'interrupted install'):
                self.prepare()
        self.assertFalse((self.directory / '.composer-prepared.json').exists())
        self.assertEqual(self.prepare()['status'], 'installed')


if __name__ == '__main__':
    unittest.main()
