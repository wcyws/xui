"""Real Git worktree, ignored bytes, links and recoverable HEAD history."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tarfile
import tempfile
import unittest
from unittest.mock import patch

import preservation


class PreservationTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name) / 'repo'; self.root.mkdir()
        self.git('init', '-q', str(self.root))
        self.git('-C', str(self.root), 'config', 'user.name', 'test')
        self.git('-C', str(self.root), 'config', 'user.email', 'test@example.invalid')
        (self.root / '.gitignore').write_text('.local/\n.worktrees/\n')
        (self.root / 'source').write_text('original source\n')
        self.git('-C', str(self.root), 'add', '.')
        self.git('-C', str(self.root), 'commit', '-qm', 'initial')
        self.tree = self.root / '.worktrees/worker'
        self.git('-C', str(self.root), 'worktree', 'add', '--detach', str(self.tree), 'HEAD')
        data = self.tree / '.local'; data.mkdir()
        (data / 'empty').mkdir()
        (data / 'private').write_bytes(b'\x00ignored data\xff')
        (data / 'private').chmod(0o600)
        os.link(data / 'private', data / 'hardlink')
        (data / 'broken-link').symlink_to('../missing')
        self.dest = self.root / '.local/preserved/worker'
        self.script = Path(__file__).with_name('preservation.py')

    def tearDown(self):
        self.temp.cleanup()

    def git(self, *args):
        return subprocess.check_output(['git', *args], stderr=subprocess.STDOUT, text=True).strip()

    def command(self, *args):
        return subprocess.run([sys.executable, str(self.script), *map(str, args)], text=True, capture_output=True)

    def preserve(self):
        result = self.command('save', '--worktree', self.tree, '--destination', self.dest)
        self.assertEqual(result.returncode, 0, result.stderr)
        return json.loads(result.stdout)

    def test_complete_package_verifies_and_restores_after_source_removal(self):
        receipt = self.preserve()
        self.assertEqual(receipt['head'], self.git('-C', str(self.tree), 'rev-parse', 'HEAD'))
        with tarfile.open(self.dest / 'tree.tar') as archive:
            self.assertEqual(archive.extractfile('./.local/private').read(), b'\x00ignored data\xff')
            self.assertTrue(archive.getmember('./.local/empty').isdir())
            self.assertEqual(archive.getmember('./.local/broken-link').linkname, '../missing')
        self.git('-C', str(self.root), 'worktree', 'remove', str(self.tree))
        result = self.command('verify', '--receipt', self.dest / 'receipt.json')
        self.assertEqual(result.returncode, 0, result.stderr)
        clone = self.root.parent / 'restored'
        self.git('clone', str(self.dest / 'history.bundle'), str(clone))
        with tarfile.open(self.dest / 'tree.tar') as archive:
            for member in archive:
                if str(Path(member.name)) != '.git':
                    archive.extract(member, clone, filter='data')
        self.assertEqual(self.git('-C', str(clone), 'rev-parse', 'HEAD'), receipt['head'])
        self.assertEqual((clone / 'source').read_text(), 'original source\n')
        self.assertEqual((clone / '.local/private').read_bytes(), b'\x00ignored data\xff')
        self.assertEqual(os.readlink(clone / '.local/broken-link'), '../missing')
        self.assertEqual((clone / '.local/private').stat().st_mode & 0o777, 0o600)
        self.assertEqual(self.git('-C', str(clone), 'status', '--porcelain'), '')

    def test_destination_is_exclusive_external_and_no_source_is_deleted(self):
        self.preserve()
        before = (self.dest / 'receipt.json').read_bytes()
        result = self.command('save', '--worktree', self.tree, '--destination', self.dest)
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual((self.dest / 'receipt.json').read_bytes(), before)
        result = self.command('save', '--worktree', self.tree, '--destination', self.tree / '.local/archive')
        self.assertNotEqual(result.returncode, 0)
        self.assertFalse((self.tree / '.local/archive').exists())
        self.assertTrue((self.tree / '.local/private').exists())

    def test_corrupt_archive_or_manifest_is_not_verified(self):
        self.preserve()
        manifest = self.dest / 'tree.json'
        original = manifest.read_bytes(); manifest.write_bytes(b'{}')
        self.assertNotEqual(self.command('verify', '--receipt', self.dest / 'receipt.json').returncode, 0)
        manifest.write_bytes(original)
        with (self.dest / 'tree.tar').open('ab') as archive: archive.write(b'corruption')
        self.assertNotEqual(self.command('verify', '--receipt', self.dest / 'receipt.json').returncode, 0)

    def test_source_change_during_packaging_keeps_source_without_completion_receipt(self):
        original = preservation.git
        def change_after_bundle(root, *args):
            result = original(root, *args)
            if args[:2] == ('bundle', 'verify'):
                (self.tree / '.local/private').write_bytes(b'late owner write')
            return result
        with patch('preservation.git', side_effect=change_after_bundle):
            with self.assertRaisesRegex(ValueError, 'Source changed'):
                preservation.save(self.tree, self.dest)
        self.assertFalse((self.dest / 'receipt.json').exists())
        self.assertEqual((self.tree / '.local/private').read_bytes(), b'late owner write')

    def test_dirty_or_live_special_files_never_produce_a_completion_receipt(self):
        (self.tree / 'source').write_text('unfinished change')
        self.assertNotEqual(self.command('save', '--worktree', self.tree, '--destination', self.dest).returncode, 0)
        self.assertFalse((self.dest / 'receipt.json').exists())
        (self.tree / 'source').write_text('original source\n')
        os.mkfifo(self.tree / '.local/live-pipe')
        self.assertNotEqual(self.command('save', '--worktree', self.tree, '--destination', self.dest).returncode, 0)
        self.assertFalse((self.dest / 'receipt.json').exists())


if __name__ == '__main__':
    unittest.main()
