"""Preserve one closed linked worktree outside temporary trees; never remove sources."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import tarfile


def digest(path):
    with Path(path).open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def git(root, *args):
    return subprocess.check_output(['git', '-C', str(root), *args], text=True, stderr=subprocess.PIPE,
                                   env={**os.environ, 'GIT_OPTIONAL_LOCKS': '0'}).strip()


def inventory(root):
    rows = {}
    def visit(path):
        meta = path.lstat()
        row = {'mode': stat.S_IMODE(meta.st_mode)}
        if stat.S_ISLNK(meta.st_mode):
            row.update(type='symlink', target=os.readlink(path))
        elif stat.S_ISREG(meta.st_mode):
            row.update(type='file', size=meta.st_size, sha256=digest(path))
        elif stat.S_ISDIR(meta.st_mode):
            row.update(type='directory')
        else:
            raise ValueError('Live or unsupported filesystem entry: ' + str(path))
        rows[str(path.relative_to(root))] = row
        if row['type'] == 'directory':
            for child in sorted(path.iterdir()):
                visit(child)
    visit(root)
    return rows


def verify_tree(archive, rows):
    seen = set()
    with tarfile.open(archive) as stream:
        for member in stream:
            name = str(Path(member.name))
            if name in seen or name not in rows:
                raise ValueError('Archive path set differs: ' + name)
            seen.add(name)
            row = rows[name]
            if member.mode != row['mode']:
                raise ValueError('Archive mode differs: ' + name)
            if row['type'] == 'directory':
                matches = member.isdir()
            elif row['type'] == 'symlink':
                matches = member.issym() and member.linkname == row['target']
            else:
                matches = member.isfile() or member.islnk()
                if matches:
                    with stream.extractfile(member) as source:
                        matches = hashlib.file_digest(source, 'sha256').hexdigest() == row['sha256']
                    if member.isfile():
                        matches = matches and member.size == row['size']
            if not matches:
                raise ValueError('Archive entry differs: ' + name)
    if seen != set(rows):
        raise ValueError('Archive omitted source paths')


def write_json(path, value):
    with Path(path).open('x') as stream:
        json.dump(value, stream, ensure_ascii=True, indent=2)
        stream.write('\n')
    Path(path).chmod(0o600)


def save(worktree, destination):
    root, dest = Path(worktree).resolve(), Path(destination).resolve()
    common = Path(git(root, 'rev-parse', '--path-format=absolute', '--git-common-dir'))
    admin = Path(git(root, 'rev-parse', '--absolute-git-dir'))
    if admin.parent != common / 'worktrees' or Path(git(root, 'rev-parse', '--show-toplevel')).resolve() != root:
        raise ValueError('Preserve an exact linked worktree, not the shared checkout or a subdirectory')
    if (not dest.is_relative_to(common.parent / '.local') or dest.is_relative_to(root)
            or dest.is_relative_to(admin)):
        raise ValueError('Destination must be in the shared .local directory outside the source worktree/admin')
    if git(root, 'status', '--porcelain'):
        raise ValueError('Worktree is not clean; preserve ownership and resolve before closeout')
    head = git(root, 'rev-parse', 'HEAD')
    # Before creating outputs, reject live entries and capture all ignored bytes too.
    trees = {'tree': (root, inventory(root)), 'git-admin': (admin, inventory(admin))}
    dest.mkdir(mode=0o700, parents=True, exist_ok=False)
    artifacts = {}
    for name, (source, rows) in trees.items():
        manifest, archive = dest / (name + '.json'), dest / (name + '.tar')
        write_json(manifest, rows)
        with tarfile.open(archive, 'x', dereference=False) as stream:
            stream.add(source, arcname='.')
        archive.chmod(0o600)
        verify_tree(archive, rows)
        artifacts[archive.name] = {'size': archive.stat().st_size, 'sha256': digest(archive)}
        artifacts[manifest.name] = {'size': manifest.stat().st_size, 'sha256': digest(manifest)}
    bundle = dest / 'history.bundle'
    git(root, 'bundle', 'create', str(bundle), 'HEAD')
    git(root, 'bundle', 'verify', str(bundle))
    bundle.chmod(0o600)
    artifacts[bundle.name] = {'size': bundle.stat().st_size, 'sha256': digest(bundle)}
    if git(root, 'rev-parse', 'HEAD') != head or git(root, 'status', '--porcelain'):
        raise ValueError('Git state changed; no receipt published')
    # Recheck after Git operations, before publishing the only completion receipt.
    if any(inventory(source) != rows for source, rows in trees.values()):
        raise ValueError('Source changed before completion; no receipt published')
    receipt = {'format': 1, 'source': str(root), 'git_admin': str(admin), 'head': head,
               'tree_entries': len(trees['tree'][1]), 'artifacts': artifacts,
               'history_scope': 'complete HEAD ancestry including merge parents', 'removed': False}
    write_json(dest / 'receipt.json', receipt)
    return {**receipt, 'receipt': str(dest / 'receipt.json'), 'receipt_sha256': digest(dest / 'receipt.json')}


def verify(receipt_path):
    path = Path(receipt_path).resolve()
    receipt = json.loads(path.read_text())
    expected = {'tree.tar', 'tree.json', 'git-admin.tar', 'git-admin.json', 'history.bundle'}
    if receipt.get('format') != 1 or set(receipt['artifacts']) != expected:
        raise ValueError('Not a complete preservation receipt')
    for name, recorded in receipt['artifacts'].items():
        artifact = path.parent / name
        if artifact.stat().st_size != recorded['size'] or digest(artifact) != recorded['sha256']:
            raise ValueError('Preserved artifact differs: ' + name)
    return {'verified': True, 'receipt': str(path), 'receipt_sha256': digest(path),
            'source': receipt['source'], 'head': receipt['head']}


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest='command', required=True)
    create = sub.add_parser('save')
    create.add_argument('--worktree', required=True)
    create.add_argument('--destination', required=True)
    check = sub.add_parser('verify')
    check.add_argument('--receipt', required=True)
    args = parser.parse_args()
    print(json.dumps(save(args.worktree, args.destination) if args.command == 'save' else verify(args.receipt)))
