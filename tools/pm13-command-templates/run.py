#!/usr/bin/env python3
"""One externally sealed input/expected bundle; production build and one normal.

Preparation never reads VM authentication or stops services. All source copies
are build-only. Normal preserves current stopped canonical state, then returns
it before starting the original services. No second normal is admitted.
"""
import argparse
import base64
import hashlib
import inspect
import json
import mmap
import os
from pathlib import Path
import re
import shlex
import shutil
import signal
import socket
import sqlite3
import subprocess
import time
import urllib.parse
import urllib.request
import zipfile
from contextlib import closing
from datetime import datetime, timedelta
from html.parser import HTMLParser

REPO = Path(__file__).resolve().parents[2]
REMOTE = '/opt/xui-pm13-2250-normal/w-normal-04-juniper'
UNIT = 'xui-pm13-2250-w-journal.service'
CA = '/usr/local/share/ca-certificates/xui-pm13-2250-w.crt'
RESOURCE = '/work/xui/.local/user-resources/node-test-vm-23-20261105.json'
WRITER = Path('/work/xui/.worktrees/pm13-command-templates-2250/.local/command-templates/interval-02-20261115/resource-writer.json')
ACTUAL = '01a1df4f-a0a3-7ff2-8fb1-43aab839d86e'
GIT = ['git', '-c', 'gc.auto=0', '-c', 'maintenance.auto=false']
TASK_CONTRACT = '1d01b5ac0aa4a4a520a343fa2a0cb988db14bfde'
PREPARE_SOURCE = '4031186369ac44ab817a70fdb72eecf70fb2e0b7'
PREPARE_CONTRACT = 'b39b6ccafe38f228e45cc22eb29f267db6eb91e2'
MATERIALS = 'tools/pm13-command-templates'
BUILD_INPUTS = (
    '.gitignore', '.gitattributes', '.npmrc', 'go.mod', 'go.sum', 'go.work', 'go.work.sum',
    'cmd', 'internal', 'migrations', 'web',
    MATERIALS + '/https-fixture.go', MATERIALS + '/browser.mjs', MATERIALS + '/example-input.json',
)
PROGRAMS = {
    'xpanel-controller': './cmd/xpanel-controller',
    'xnode': './cmd/xnode',
    'xnode-agent': './cmd/xnode-agent',
    'https-fixture': './' + MATERIALS,
}
SEEDS = {'controller-seed.test': './internal/controller/app', 'node-seed.test': './internal/node/agent'}
CONTROLLER_SEED_SOURCE = 'internal/controller/app/command_templates_production_test.go'
GUEST_SEED_BLOB = 'f68fd3177ada6874c191b87551b7157d55eaa99b'
GUEST_STANDARD_PATHS = {
    '/usr/local/bin/xnode', '/usr/local/bin/xnode-agent',
    '/etc/xui/agent/config.json', '/etc/xui/core/config.json',
    '/etc/systemd/system/xnode-agent.service', '/etc/systemd/system/xray.service',
}
PREPARATION_FILES = ('source.json', 'seal.json', 'secret-key', 'controller.json', 'chromium-launch.log')
CHROMIUM_ARCHIVE_SHA256 = '5ad70cf662e7090354edbe84e1a01ac531fd217f37f5001f0d2efbe0d152b396'
GO = '/usr/local/go/bin/go'
INTERRUPTED_TASK_STATES = {'held': 'running', 'queued': 'queued'}
TASK_PUBLIC_FIELDS = ('node_id', 'template_id', 'template_version', 'params',
                      'display_command', 'display_stdin', 'effect', 'output_policy')
# These classifications come from the Task contract and CommandTemplateService.
# The sealed outcome, exit code and output completeness still come from the case.
TASK_RESULT_CLASSES = {
    'journal': ('completed', ''),
    'https-success': ('completed', ''),
    'https-wrong': ('completed', ''),
    'https-refused': ('failed', 'command.nonzero_exit'),
    'held': ('unknown', 'command.process_interrupted'),
    'queued': ('unknown', 'command.process_interrupted'),
}
LATEST_ENTRY = datetime.fromisoformat('2026-11-16T04:35:00+00:00').timestamp()
PREPARATION_STOP = datetime.fromisoformat('2026-11-16T04:30:00+00:00').timestamp()
PRODUCT_STOP = datetime.fromisoformat('2026-11-16T05:05:00+00:00').timestamp()


def digest(data):
    return hashlib.sha256(data).hexdigest()


def file_digest(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def save(root, name, value):
    (root / name).write_text(json.dumps(value, indent=2, ensure_ascii=False) + '\n')


def read_test_node_state(path, agent_pid, seeded_database):
    from contextlib import closing

    database = path.stat()
    file_id = [database.st_dev, database.st_ino]
    assert file_id == seeded_database, 'temporary Node database differs from the seeded file'
    for fd in (Path('/proc') / str(agent_pid) / 'fd').iterdir():
        try:
            opened = fd.stat()
        except FileNotFoundError:
            continue
        if os.path.samestat(database, opened):
            break
    else:
        raise AssertionError('test Agent does not have the temporary Node database open')

    with closing(sqlite3.connect(path.as_uri() + '?mode=ro', uri=True)) as db:
        db.row_factory = sqlite3.Row
        db.execute('BEGIN')
        identity = db.execute("SELECT value FROM node_meta WHERE key='node.id'").fetchone()
        node_a = [dict(row) for row in db.execute('''
            SELECT scope_id, uplink_total, downlink_total, cycle_usage,
                   last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at
            FROM traffic_counters WHERE scope_type='node' ORDER BY scope_id
        ''')]
    assert os.path.samestat(database, path.stat()), 'temporary Node database changed during read'
    return {
        'database': file_id,
        'agent_pid': agent_pid,
        'node_id': identity['value'] if identity else None,
        'node_a': node_a,
    }


def verify_test_node_state(state, node_id, *, before=None):
    assert state['node_id'] == node_id, 'temporary Node identity mismatch'
    rows = state['node_a']
    assert len(rows) == 1 and rows[0]['scope_id'] == node_id, 'temporary Node A row missing or tied to the wrong Node'
    for field in ('uplink_total', 'downlink_total', 'cycle_usage'):
        value = rows[0][field]
        assert type(value) is int and value > 0, 'missing positive temporary Node A counter: ' + field
    if before is not None:
        assert state == before, 'temporary Node identity or Node A counter changed'


def command(root, name, argv, env, cwd=REPO, stdin=None, timeout=600, *, preparation_stop=PREPARATION_STOP):
    deadline = PRODUCT_STOP if (root / 'normal-started.json').exists() else preparation_stop
    timeout = min(timeout, deadline - time.time() - 5)
    if timeout <= 0:
        raise RuntimeError('local command deadline reached; preserve logs and return safely')
    with (root / name).open('wb') as log:
        result = subprocess.Popen(argv, cwd=cwd, env=env, stdin=subprocess.PIPE if stdin is not None else subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
        try:
            result.communicate(input=stdin, timeout=timeout)
        except subprocess.TimeoutExpired:
            os.killpg(result.pid, signal.SIGTERM)
            try:
                result.wait(timeout=5)
            except subprocess.TimeoutExpired:
                os.killpg(result.pid, signal.SIGKILL)
                result.wait()
            raise
    if result.returncode:
        raise RuntimeError(name + ' failed; original log preserved')


def prepare(root, bundle, *, local_actual=None):
    local_only = local_actual is not None
    preparation_stop = time.time() + 1800 if local_only else PREPARATION_STOP
    root.mkdir(mode=0o700, parents=True, exist_ok=False)
    save(root, 'sealed.json', bundle)
    save(root, 'input.json', bundle['input'])
    save(root, 'seal.json', {'sha256': digest((root / 'sealed.json').read_bytes()), 'sealed_at': time.time(), 'normal_count': 0, 'expected_origin': 'external independent literals; never executor/output'})
    assert subprocess.check_output(GIT + ['status', '--porcelain'], cwd=REPO) == b'', 'commit actual source before building'
    head = PREPARE_SOURCE if local_only else subprocess.check_output(GIT + ['rev-parse', 'HEAD'], cwd=REPO, text=True).strip()
    source_info = {'source_commit': head, 'task_contract': TASK_CONTRACT, 'actual': ACTUAL}
    if local_only:
        source_info.update(task_contract=PREPARE_CONTRACT, actual=local_actual, prepare_only=True)
    save(root, 'source.json', source_info)
    source = root / 'build-source'
    source.mkdir()
    env = dict(os.environ, CGO_ENABLED='0', GOOS='linux', GOARCH='amd64',
               GIT_CONFIG_COUNT='2', GIT_CONFIG_KEY_0='gc.auto', GIT_CONFIG_VALUE_0='0',
               GIT_CONFIG_KEY_1='maintenance.auto', GIT_CONFIG_VALUE_1='false')
    if local_only:
        env.update(GOTOOLCHAIN='local', npm_config_prefer_offline='true',
                   npm_config_audit='false', npm_config_fund='false')
        # Give Go a real Git directory at the source it compiles.
        common_git = subprocess.check_output(
            GIT + ['rev-parse', '--path-format=absolute', '--git-common-dir'],
            cwd=REPO, text=True).strip()
        subprocess.run(GIT + ['init', '-q', '--template='], cwd=source, check=True)
        (source / '.git/objects/info/alternates').write_text(str(Path(common_git) / 'objects') + '\n')
        subprocess.run(GIT + ['update-ref', '--no-deref', 'HEAD', head], cwd=source, check=True)
        subprocess.run(GIT + ['read-tree', head], cwd=source, check=True)
        subprocess.run(GIT + ['checkout-index', '--all'], cwd=source, check=True)
        assert subprocess.check_output(GIT + ['status', '--porcelain'], cwd=source) == b'', 'build copy does not match committed files'
    else:
        for raw in subprocess.check_output(GIT + ['ls-files', '-z'], cwd=REPO).split(b'\0'):
            if raw:
                relative = Path(os.fsdecode(raw))
                target = source / relative
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copy2(REPO / relative, target)
        env.update(GOCACHE=str(root / 'go-build'), GOMODCACHE=str(root / 'go-mod'),
                   npm_config_cache=str(root / 'npm-cache'))

    def build(log, argv, timeout=600):
        command(root, log, argv, env, source, timeout=timeout, preparation_stop=preparation_stop)

    build('npm-ci.log', ['npm', 'ci', '--prefix', 'web'])
    build('spa-build.log', ['npm', 'run', 'build', '--prefix', 'web'])
    stage = source / 'internal/controller/app/spa/dist'
    shutil.copytree(source / 'web/dist', stage, dirs_exist_ok=True)
    vcs = ['-buildvcs=true'] if local_only else []
    for name, package in PROGRAMS.items():
        if not local_only and name == 'https-fixture':
            package += '/https-fixture.go'
        build(name + '-build.log', [GO, 'build', '-mod=readonly', *vcs, '-o', str(root / name), package])
    for name, package in SEEDS.items():
        build(name + '-build.log', [GO, 'test', '-mod=readonly', *vcs, '-c', '-o', str(root / name), package])
    build('playwright-install.log', ['npm', 'install', '--prefix', str(root / 'automation'), 'playwright@1.56.1'])
    env['PLAYWRIGHT_BROWSERS_PATH'] = str(root / 'browsers')
    module = root / 'automation/node_modules/playwright/index.mjs'
    revision = next(item['revision'] for item in json.loads((root / 'automation/node_modules/playwright-core/browsers.json').read_text())['browsers'] if item['name'] == 'chromium')
    assert revision == '1194', 'pinned Playwright Chromium revision changed'
    browser_path = subprocess.check_output(['node', '--input-type=module', '-e', 'import {chromium} from ' + json.dumps(module.as_uri()) + ';process.stdout.write(chromium.executablePath())'], env=env, text=True)
    archive = root / 'chromium-linux.zip'
    url = 'https://cdn.playwright.dev/dbazure/download/playwright/builds/chromium/1194/chromium-linux.zip'
    remaining = preparation_stop - time.time() - 5
    if remaining <= 0:
        raise RuntimeError('browser preparation deadline reached; no normal or VM activity')
    with urllib.request.urlopen(url, timeout=min(60, remaining)) as response, archive.open('wb') as output:
        while block := response.read(1024 * 1024):
            if time.time() >= preparation_stop - 5:
                raise RuntimeError('browser download deadline reached; preserve partial archive')
            output.write(block)
    assert file_digest(archive) == CHROMIUM_ARCHIVE_SHA256, 'official Chromium archive changed'
    destination = Path(browser_path).parent.parent
    destination.mkdir(parents=True)
    build('chromium-install.log', ['unzip', '-q', str(archive), '-d', str(destination)], timeout=120)
    save(root, 'chromium-archive.json', {'url': url, 'revision': revision, 'sha256': CHROMIUM_ARCHIVE_SHA256, 'bytes': archive.stat().st_size, 'extraction': 'system unzip; same Playwright executable launched below'})
    build('chromium-launch.log', ['node', '--input-type=module', '-e', 'import {chromium} from ' + json.dumps(module.as_uri()) + ';const browser=await chromium.launch({executablePath:' + json.dumps(browser_path) + ',headless:true,args:["--no-sandbox"]});console.log(await browser.version());await browser.close();'])
    (root / 'secret-key').write_bytes(base64.b64encode(os.urandom(32)) + b'\n')
    os.chmod(root / 'secret-key', 0o600)
    save(root, 'controller.json', {'database': {'path': str(root / 'controller.db'), 'busy_timeout': '5s'}, 'secret_codec': {'key_file': str(root / 'secret-key')}, 'http': {'enabled': True, 'bind_address': '127.0.0.1', 'port': 33551}, 'https': {'enabled': False}})
    save(root, 'build.json', {'source_commit': head, 'binaries': {name: file_digest(root / name) for name in (*PROGRAMS, *SEEDS)}, 'playwright': str(module), 'chromium': browser_path, 'browser_launch_verified': True, 'source_copy': 'build only, no implementation edits', 'preparation_hashes': {name: file_digest(root / name) for name in PREPARATION_FILES}})


def verify_prepared(root, bundle, *, local_actual=None):
    if not (root / 'build.json').is_file():
        raise RuntimeError('preparation incomplete; preserve this failed root, no normal or authentication consumption')
    build = json.loads((root / 'build.json').read_text())
    assert subprocess.check_output(GIT + ['status', '--porcelain'], cwd=REPO) == b'', 'actual source must be committed'
    source = json.loads((root / 'source.json').read_bytes())
    if local_actual is None:
        assert source.get('prepare_only') is not True, 'offline preparation grants no normal entry'
        head = subprocess.check_output(GIT + ['rev-parse', 'HEAD'], cwd=REPO, text=True).strip()
        assert build['source_commit'] == head, 'build does not match actual current source'
    else:
        expected_source = {'source_commit': PREPARE_SOURCE, 'task_contract': PREPARE_CONTRACT,
                           'actual': local_actual, 'prepare_only': True}
        assert source == expected_source and build['source_commit'] == PREPARE_SOURCE, 'offline package source or author differs'
        assert set(build['preparation_hashes']) == set(PREPARATION_FILES), 'incomplete preparation hashes'
    assert json.loads((root / 'sealed.json').read_text()) == bundle
    assert json.loads((root / 'seal.json').read_text())['sha256'] == digest((root / 'sealed.json').read_bytes())
    names = (*PROGRAMS, *SEEDS)
    assert set(build['binaries']) == set(names), 'incomplete build receipt'
    for name in names:
        path = root / name
        assert path.is_file() and os.access(path,os.X_OK) and file_digest(path) == build['binaries'][name], 'missing or changed build material: '+name
    for name in ('playwright','chromium'):
        assert Path(build[name]).is_file(), 'missing browser material'
    assert os.access(build['chromium'],os.X_OK)
    assert (root/'secret-key').is_file() and (root/'controller.json').is_file()
    assert build['browser_launch_verified'] is True
    for name, expected in build['preparation_hashes'].items():
        assert file_digest(root / name) == expected, 'preparation material changed: ' + name
    return build


def verify_local_artifacts(root, build):
    source = root / 'build-source'
    top, revision = subprocess.check_output(GIT + ['rev-parse', '--show-toplevel', 'HEAD'], cwd=source, text=True).splitlines()
    assert Path(top) == source and revision == PREPARE_SOURCE, 'offline build copy has a different commit'
    assert not subprocess.check_output(GIT + ['--no-optional-locks', 'status', '--porcelain'], cwd=source), 'offline build copy has changed'
    for name, package in (PROGRAMS | SEEDS).items():
        info = subprocess.check_output([GO, 'version', '-m', root / name], text=True).splitlines()
        package_path = 'github.com/wcyws/xui/' + package.removeprefix('./')
        if name in SEEDS:
            package_path += '.test'
        required = (f'\tpath\t{package_path}', f'\tbuild\tvcs.revision={PREPARE_SOURCE}',
                    '\tbuild\tvcs.modified=false', '\tbuild\tGOOS=linux', '\tbuild\tGOARCH=amd64', '\tbuild\tCGO_ENABLED=0')
        assert all(field in info for field in required), 'compiled version or package differs: ' + name

    dist = source / 'web/dist'
    staged = source / 'internal/controller/app/spa/dist'
    assets = {}
    with (root / 'xpanel-controller').open('rb') as stream, mmap.mmap(stream.fileno(), 0, access=mmap.ACCESS_READ) as image:
        for path in sorted(dist.rglob('*')):
            if path.is_file():
                relative = path.relative_to(dist)
                data = path.read_bytes()
                assert data and data == (staged / relative).read_bytes() and image.find(data) >= 0, 'embedded SPA asset differs: ' + str(relative)
                assets[relative.as_posix()] = digest(data)
    assert ('index.html' in assets and any(p.endswith('.js') for p in assets)
            and any(p.endswith('.css') for p in assets)), 'incomplete embedded SPA'

    playwright = root / 'automation/node_modules/playwright'
    browser = root / 'browsers/chromium-1194/chrome-linux/chrome'
    assert Path(build['playwright']) == playwright / 'index.mjs' and Path(build['chromium']) == browser, 'browser paths differ from the prepared package'
    assert json.loads((playwright / 'package.json').read_bytes())['version'] == '1.56.1', 'Playwright version changed'
    assert json.loads((playwright.with_name('playwright-core') / 'package.json').read_bytes())['version'] == '1.56.1', 'Playwright Core version changed'
    archive = root / 'chromium-linux.zip'
    assert file_digest(archive) == CHROMIUM_ARCHIVE_SHA256, 'official Chromium archive changed'
    with zipfile.ZipFile(archive) as chromium, chromium.open('chrome-linux/chrome') as executable:
        browser_sha256 = file_digest(browser)
        assert hashlib.file_digest(executable, 'sha256').hexdigest() == browser_sha256, 'prepared Chromium executable changed'
    version = (root / 'chromium-launch.log').read_text().strip()
    return assets, {'playwright': '1.56.1', 'chromium_revision': '1194', 'version_at_launch': version,
                    'executable_sha256': browser_sha256}


def verify_build_inputs():
    assert not subprocess.check_output(GIT + ['status', '--porcelain'], cwd=REPO), 'commit the entry materials before use'
    entry = subprocess.check_output(GIT + ['rev-parse', 'HEAD'], cwd=REPO, text=True).strip()
    current, pinned = (subprocess.check_output(GIT + ['ls-tree', '-z', rev, '--', *BUILD_INPUTS], cwd=REPO)
                       for rev in (entry, PREPARE_SOURCE))
    assert current and current == pinned, 'current build inputs differ from the pinned source'
    seed_blob = subprocess.check_output(GIT + ['rev-parse', f'{PREPARE_SOURCE}:{CONTROLLER_SEED_SOURCE}'],
                                        cwd=REPO, text=True).strip()
    assert seed_blob == GUEST_SEED_BLOB, 'pinned Controller seed differs from the reviewed guest source'
    return entry, pinned, seed_blob


def prepare_only(root, case_file):
    actual = os.environ.get('CODEX_THREAD_ID')
    assert actual, 'local preparation requires the current task identity'
    assert case_file.parent == root.parent, 'offline input and build must share the private directory'
    parent = root.parent.stat()
    assert parent.st_uid == os.geteuid() and parent.st_mode & 0o077 == 0, 'offline preparation requires an owned private directory'
    entry, pinned, seed_blob = verify_build_inputs()
    bundle = json.loads(case_file.read_bytes())
    assert set(bundle) == {'input', 'expected'}
    reused = root.exists()
    if reused:
        assert root.stat().st_mode & 0o077 == 0, 'offline package must be private'
        assert not (root / 'normal-started.json').exists(), 'offline package has a normal marker'
    else:
        prepare(root, bundle, local_actual=actual)
    build = verify_prepared(root, bundle, local_actual=actual)
    assets, browser = verify_local_artifacts(root, build)
    entry_blob, materials_tree = subprocess.check_output(
        GIT + ['rev-parse', f'{entry}:{MATERIALS}/run.py', f'{entry}:{MATERIALS}'], cwd=REPO, text=True).splitlines()
    print(json.dumps({'entry_commit': entry, 'entry_blob': entry_blob, 'materials_tree': materials_tree,
                      'build_inputs_sha256': digest(pinned), 'build_source': PREPARE_SOURCE,
                      'task_contract': PREPARE_CONTRACT, 'guest_seed_blob': seed_blob,
                      'reused': reused, 'binaries': build['binaries'],
                      'embedded_spa': assets, 'browser': browser}, indent=2))


# This script runs only through the current root SSH connection. Inventory
# reads regular files with O_NOATIME and retains physical metadata separately.
REMOTE_COMMON = r'''
import os,sys,json,stat,hashlib,subprocess,socket,sqlite3,time,shutil
from pathlib import Path
ROOT=Path('/opt/xui-pm13-2250-normal/w-normal-04-juniper')
TEST_NODE_DB=Path('/var/lib/xui/state.db')
CANON=['/usr/local/bin/xnode','/usr/local/bin/xnode-agent','/etc/xui','/var/lib/xui','/opt/xui/cores/xray','/etc/systemd/system/xray.service','/etc/systemd/system/xnode-agent.service','/etc/systemd/system/multi-user.target.wants/xray.service','/etc/systemd/system/multi-user.target.wants/xnode-agent.service']
MOVED=['/usr/local/bin/xnode','/usr/local/bin/xnode-agent','/etc/xui','/var/lib/xui']
UNIT='xui-pm13-2250-w-journal.service'
CA=Path('/usr/local/share/ca-certificates/xui-pm13-2250-w.crt')
FIXTURE_PORTS=(32550,32551)
ISOLATED_GUEST=False
def run(*args):return subprocess.check_output(args,stderr=subprocess.STDOUT).decode()
def boot():return Path('/proc/sys/kernel/random/boot_id').read_text().strip()
def services():
 out={}
 for unit in ('xnode-agent.service','xray.service','ssh.service'):
  out[unit]=dict(line.split('=',1) for line in run('systemctl','show',unit,'--property=MainPID,ActiveState,UnitFileState,ExecStart').splitlines())
 return out
def stable_exec_start(value):
 fields={}
 for part in value.strip().strip('{}').split(';'):
  key,separator,item=part.strip().partition('=')
  if separator and key in ('path','argv[]','ignore_errors'):
   assert key not in fields,'multiple ExecStart commands'
   fields[key]=item.strip()
 assert set(fields)=={'path','argv[]','ignore_errors'},'incomplete ExecStart identity'
 return fields
def inventory(paths):
 out={}
 for name in paths:
  p=Path(name)
  if not p.exists() and not p.is_symlink():out[name]=None;continue
  members=[p]+sorted(p.rglob('*')) if p.is_dir() and not p.is_symlink() else [p]
  rows={}
  for child in members:
   st=child.lstat();row={k:getattr(st,k) for k in ('st_mode','st_uid','st_gid','st_size','st_mtime_ns','st_ino','st_dev','st_nlink')}
   if stat.S_ISREG(st.st_mode):
    fd=os.open(child,os.O_RDONLY|os.O_NOATIME)
    with os.fdopen(fd,'rb') as f:row['sha256']=hashlib.file_digest(f,'sha256').hexdigest()
   if child.is_symlink():row['target']=os.readlink(child)
   row['xattrs']={k:os.getxattr(child,k,follow_symlinks=False).hex() for k in os.listxattr(child,follow_symlinks=False)}
   rows['.' if child==p else str(child.relative_to(p))]=row
  out[name]=rows
 return out
def identity():
 with sqlite3.connect('file:/var/lib/xui/state.db?mode=ro',uri=True) as db:return db.execute("SELECT value FROM node_meta WHERE key='node.id'").fetchone()[0]
def write(name,value): (ROOT/name).write_text(json.dumps(value,indent=2)+'\n')
def guard():
 before=json.loads((ROOT/'before.json').read_text())
 assert boot()==before['boot_id'],'window boot changed; preserve objects'
 assert services()['ssh.service']['ActiveState']=='active','SSH changed'
'''


REMOTE_GUEST_TRUST = r'''
def restore_guest_trust_links(paths, before, after, fields):
    from tempfile import TemporaryDirectory

    certs, local = map(Path, paths)
    originals, current = before[str(certs)], after[str(certs)]
    old_local, new_local = before[str(local)], after[str(local)]
    assert all(rows and stat.S_ISDIR(rows['.']['st_mode'])
               for rows in (originals, current, old_local, new_local)), 'trust directory identity conflict'

    def absent_from_inventory(path, rows):
        for parent in reversed(path.parents):
            member = rows.get(parent.as_posix())
            if member is None:
                return True
            if not stat.S_ISDIR(member['st_mode']):
                return False
        return path.as_posix() not in rows

    def missing_source(name):
        seen = set()
        while name not in seen:
            seen.add(name)
            link = originals.get(name)
            if not link or not stat.S_ISLNK(link['st_mode']):
                return None
            observed = current.get(name)
            if observed and any(observed.get(field) != link.get(field) for field in fields):
                return None
            target = Path(link['target'])
            if target.is_absolute():
                if not target.is_relative_to(local):
                    return None
                relative = target.relative_to(local)
                if not relative.parts or '..' in relative.parts:
                    return None
                # A missing entry is proof only under recorded real directories.
                if not all(absent_from_inventory(relative, rows) for rows in (old_local, new_local)):
                    return None
                try:
                    target.lstat()
                except FileNotFoundError:
                    return target
                return None
            # Generated hash links point to a peer in the same directory.
            if link['target'] != target.name or target.name in ('', '.', '..'):
                return None
            name = target.name
        return None

    missing = {}
    for name in sorted(originals.keys() - current.keys()):
        if name not in ('', '.', '..') and Path(name).name == name and (source := missing_source(name)) is not None:
            missing[name] = source
    if not missing:
        return

    # Check actual attributes on new links before publishing any missing name.
    with TemporaryDirectory(dir=certs) as directory:
        staged = Path(directory)
        for name in missing:
            expected = originals[name]
            new_link = staged / name
            new_link.symlink_to(expected['target'])
            actual = inventory([str(new_link)])[str(new_link)]['.']
            assert all(actual.get(field) == expected.get(field) for field in fields), 'trust original link attributes changed: ' + name
        for name, source in missing.items():
            assert not os.path.lexists(source), 'trust original link source now exists: ' + name
            os.link(staged / name, certs / name, follow_symlinks=False)
    assert all(not (certs / name).exists() for name in missing), 'trust original link became live'
'''


class VM:
    remote_root = REMOTE
    remote_program = REMOTE_COMMON
    machine_id = 'be4e98330343492b8d0a653f87155e4c'
    boot_id = None
    ssh_port = 22
    journal_unit = UNIT
    fixture_port = 32551

    def __init__(self, root, profile):
        import paramiko
        self.root = root
        self.profile = profile
        self.client = paramiko.SSHClient()
        known = subprocess.check_output(['sudo', '-n', 'cat', profile['known_hosts']], text=True)
        for line in known.splitlines():
            if line and not line.startswith('#'):
                entry = paramiko.hostkeys.HostKeyEntry.from_line(line)
                for host in entry.hostnames:
                    self.client.get_host_keys().add(host, entry.key.get_name(), entry.key)
        self.client.set_missing_host_key_policy(paramiko.RejectPolicy())
        self.client.connect(profile['host_current'], port=self.ssh_port, username=profile['user'], password=profile['password'], timeout=10, allow_agent=False, look_for_keys=False)

    def remote(self, argv, stdin=b''):
        pipe, out, error = self.client.exec_command(' '.join(shlex.quote(str(a)) for a in argv), timeout=60)
        pipe.write(stdin); pipe.flush(); pipe.channel.shutdown_write()
        stdout, stderr = out.read(), error.read()
        status = out.channel.recv_exit_status()
        if status:
            (self.root / ('remote-failure-' + str(time.time_ns()) + '.log')).write_bytes(stdout + stderr)
            raise RuntimeError('remote action failed with status ' + str(status) + '; original output preserved')
        return stdout

    def py(self, code):
        return self.remote(['python3', '-'], (self.remote_program + '\n' + code).encode())

    def seed_input(self):
        profile = self.profile
        data = json.dumps({'host': profile['host_current'], 'username': profile['user'],
                           'password': profile['password'], 'ssh_port': self.ssh_port}).encode()
        profile.clear()
        return data

    def reconnect(self):
        profile = json.loads(subprocess.check_output(['sudo', '-n', 'cat', RESOURCE]))
        try:
            return VM(self.root, profile), profile['user'], profile['host_current']
        finally:
            profile.clear()

    def preflight(self, installation):
        data = json.loads(self.py(r'''
assert not ROOT.exists() and not ROOT.is_symlink(),'W root already exists'
assert not Path('/etc/systemd/system/'+UNIT).exists() and not Path('/etc/systemd/system/'+UNIT).is_symlink(),'journal unit already exists'
assert not CA.exists() and not CA.is_symlink(),'CA already exists'
assert Path('/run/xui').is_dir() and not Path('/run/xui').is_symlink(),'runtime directory identity conflict'
assert not any(line.split()[4]=='/run/xui' for line in Path('/proc/self/mountinfo').read_text().splitlines()),'runtime directory already mounted'
for port in FIXTURE_PORTS:
 s=socket.socket();s.bind(('0.0.0.0',port));s.close()
state=services()
for unit in state:
 assert state[unit]['ActiveState']=='active' and state[unit]['UnitFileState']=='enabled',unit+' original service state conflict'
assert os.readlink('/proc/'+state['xnode-agent.service']['MainPID']+'/exe')=='/usr/local/bin/xnode-agent'
assert os.readlink('/proc/'+state['xray.service']['MainPID']+'/exe').startswith('/opt/xui/cores/xray/')
if ISOLATED_GUEST:
 assert Path('/opt').is_dir() and not Path('/opt').is_symlink(),'guest run parent conflict'
 assert run('systemctl','show',UNIT,'--property=LoadState','--value').strip()=='not-found','journal fixture already known to systemd'
 unit=Path('/etc/systemd/system/xnode-agent.service')
 assert not unit.is_symlink() and unit.read_text().splitlines().count('Wants=xray.service')==1,'standard guest Agent unit differs'
print(json.dumps({'executables':{unit:os.readlink('/proc/'+state[unit]['MainPID']+'/exe') for unit in ('xnode-agent.service','xray.service')},'machine_id':Path('/etc/machine-id').read_text().strip(),'boot_id':boot(),'units':state,'identity':identity(),'canonical':inventory(CANON)}))
'''))
        save(self.root, 'vm-fresh-before.json', data)
        assert data['machine_id'] == self.machine_id
        if self.boot_id is not None:
            assert data['boot_id'] == self.boot_id, 'assigned guest boot differs'
            assert installation.keys() == GUEST_STANDARD_PATHS | {data['executables']['xray.service']}, 'incomplete guest installation guard'
        for name, expected in installation.items():
            assert next(rows['.' if name == top else name[len(top)+1:]]['sha256'] for top, rows in data['canonical'].items() if name == top or name.startswith(top + '/')) == expected, 'current installation identity conflict: ' + name
        self.py('ROOT.parent.mkdir(exist_ok=True);ROOT.mkdir(mode=0o700);write("before.json", ' + repr(data) + ')')
        return data

    def protect(self):
        return json.loads(self.py(r'''
guard()
assert services()==json.loads((ROOT/'before.json').read_text())['units'],'original service owner changed before stop'
subprocess.run(['systemctl','stop','xnode-agent.service','xray.service'],check=True)
state=services()
for unit in ('xnode-agent.service','xray.service'):
 assert state[unit]['MainPID']=='0' and state[unit]['ActiveState']=='inactive' and state[unit]['UnitFileState']=='enabled'
# No remaining process may hold any actual canonical DB member open.
for process in Path('/proc').iterdir():
 if not process.name.isdigit():continue
 try:
  for fd in (process/'fd').iterdir():
   assert not os.readlink(fd).startswith('/var/lib/xui/state.db'),'DB holder remains'
 except (FileNotFoundError,PermissionError):pass
point={'boot_id':boot(),'identity':json.loads((ROOT/'before.json').read_text())['identity'],'identity_source':'running before normal stop','canonical':inventory(CANON+['/run/xui']),'db_members':[name for name in ('state.db','state.db-wal','state.db-shm') if (Path('/var/lib/xui')/name).exists()]}
write('stationary.json',point)
moved=[];write('moved.json',moved)
archive_members={name:point['canonical'][name] is not None for name in CANON+['/run/xui']}
write('archive-members.json',archive_members)
with (ROOT/'canonical-save.log').open('wb') as log:subprocess.run(['tar','--atime-preserve=system','--acls','--xattrs','--numeric-owner','-cpf',str(ROOT/'canonical-save.tar'),'-C','/']+[name.lstrip('/') for name,present in archive_members.items() if present],check=True,stdout=log,stderr=subprocess.STDOUT)
(ROOT/'originals').mkdir()
for name in MOVED:
 p=Path(name)
 if p.exists() or p.is_symlink():
  target=ROOT/'originals'/name.lstrip('/');target.parent.mkdir(parents=True,exist_ok=True);p.rename(target)
 moved.append(name);write('moved.json',moved)
# /run can be tmpfs. Retain the original directory and all its inode metadata
# underneath a bind of the new runtime directory already inside the W root.
runtime=ROOT/'new-objects/run/xui';runtime.mkdir(parents=True)
target=Path('/run/xui')
if point['canonical']['/run/xui'] is None:
 assert not target.exists() and not target.is_symlink(),'runtime endpoint appeared after stationary point'
 target.mkdir()
 created=target.stat()
 write('runtime-target-created.json',{'st_dev':created.st_dev,'st_ino':created.st_ino,'original_absent':True})
subprocess.run(['mount','--bind',str(runtime),'/run/xui'],check=True)
observed=runtime.stat()
write('runtime-mount.json',{'source':str(runtime),'st_dev':observed.st_dev,'st_ino':observed.st_ino})
# The other original groups remain untouched and are fully inventoried.
print(json.dumps(point))
'''))

    def install(self, bundle):
        sftp = self.client.open_sftp()
        with closing(sftp):
            for name in ('xnode', 'xnode-agent', 'https-fixture', 'node-seed.test'):
                sftp.put(str(self.root / name), self.remote_root + '/' + name)
                sftp.chmod(self.remote_root + '/' + name, 0o755)
        inp = bundle['input']
        code = r'''
guard()
Path('/etc/xui/agent').mkdir(parents=True)
Path('/var/lib/xui').mkdir()
for name in ('xnode','xnode-agent'):shutil.copy2(ROOT/name,'/usr/local/bin/'+name)
Path('/etc/xui/agent/config.json').write_text(json.dumps({'traffic_interval':'5s','state_db_path':str(TEST_NODE_DB),'ipc_socket_path':'/run/xui/agent.sock','core':{'type':'xray','api_address':'127.0.0.1:33711'}}))
os.chmod('/etc/xui/agent/config.json',0o600)
env=dict(os.environ,COMMAND_TEMPLATES_NODE_DB=str(TEST_NODE_DB),COMMAND_TEMPLATES_NODE_ID=NODE_ID)
with (ROOT/'node-seed.log').open('wb') as log:subprocess.run([str(ROOT/'node-seed.test'),'-test.run','^TestSystemCommandProductionSeed$','-test.v'],env=env,stdout=log,stderr=subprocess.STDOUT,check=True)
seeded=TEST_NODE_DB.stat()
write('test-node-db.json',[seeded.st_dev,seeded.st_ino])
subject='/CN=localhost' if ISOLATED_GUEST else '/CN=Juniper-2250-W'
subprocess.run(['openssl','req','-x509','-newkey','rsa:2048','-nodes','-days','2','-keyout',str(ROOT/'tls.key'),'-out',str(ROOT/'tls.crt'),'-subj',subject,'-addext','subjectAltName=IP:127.0.0.1'],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
write('trust-before.json',inventory(['/etc/ssl/certs','/usr/local/share/ca-certificates']))
shutil.copy2(ROOT/'tls.crt',CA)
with (ROOT/'trust-install.log').open('wb') as log:subprocess.run(['update-ca-certificates'],check=True,stdout=log,stderr=subprocess.STDOUT)
hold='infinity' if ISOLATED_GUEST else '300'
(ROOT/'journal.sh').write_text('#!/bin/sh\nsleep 1\nprintf %s '+shlex_quote(JOURNAL_B64)+' | base64 -d\ntouch '+str(ROOT/'journal.ready')+'\nexec sleep '+hold+'\n')
description='Command template journal fixture' if ISOLATED_GUEST else 'Juniper command template journal fixture'
Path('/etc/systemd/system/'+UNIT).write_text('[Unit]\nDescription='+description+'\n[Service]\nType=simple\nExecStart=/bin/sh '+str(ROOT/'journal.sh')+'\n')
if ISOLATED_GUEST:
 unit=Path('/etc/systemd/system/xnode-agent.service')
 original=ROOT/'originals'/str(unit).lstrip('/')
 unit.write_text(original.read_text().replace('Wants=xray.service\n',''))
 unit.chmod(0o644)
subprocess.run(['systemctl','daemon-reload'],check=True)
subprocess.run(['systemctl','start',UNIT],check=True)
subprocess.run(['systemctl','start','xnode-agent.service'],check=True)
state=services();write('temporary-services.json',state)
assert state['xnode-agent.service']['ActiveState']=='active' and state['xnode-agent.service']['UnitFileState']=='enabled'
assert identity()==NODE_ID
'''
        code = 'import shlex\nshlex_quote=shlex.quote\nNODE_ID=' + repr(inp['node_id']) + '\nJOURNAL_B64=' + repr(base64.b64encode(inp['journal_stdout'].encode()).decode()) + '\n' + code
        self.py(code)
        remote = self.remote_root
        command = (f'{remote}/https-fixture --listen 127.0.0.1:{self.fixture_port}'
                   f' --cert {remote}/tls.crt --key {remote}/tls.key --pid {remote}/fixture.pid'
                   f' >{remote}/fixture.log 2>{remote}/fixture.stderr')
        stdin, self.fixture_out, self.fixture_error = self.client.exec_command(command)
        stdin.write(json.dumps(inp['fixture'])); stdin.flush(); stdin.channel.shutdown_write()
        for _ in range(50):
            status = json.loads(self.py("print(json.dumps({'fixture':(ROOT/'fixture.pid').exists(),'socket':Path('/run/xui/agent.sock').exists(),'journal':(ROOT/'journal.ready').exists()}))"))
            if status['fixture'] and status['socket'] and status['journal']:
                break
            time.sleep(.1)
        else:
            raise RuntimeError('fixture/Agent did not become available')

    def test_node_state(self):
        # Use the same read-only capture in the normal and the local check.
        return json.loads(self.py(inspect.getsource(read_test_node_state) + r'''
guard()
state=services()
agent=state['xnode-agent.service']
started=json.loads((ROOT/'temporary-services.json').read_text())['xnode-agent.service']
assert agent['ActiveState']=='active' and agent['MainPID']==started['MainPID']!='0','temporary Agent changed'
assert state['xray.service']['ActiveState']=='inactive' and state['xray.service']['MainPID']=='0','temporary Node unexpectedly has a running Core'
seeded=json.loads((ROOT/'test-node-db.json').read_text())
print(json.dumps(read_test_node_state(TEST_NODE_DB,int(agent['MainPID']),seeded)))
'''))

    def fixture_log(self):
        return self.remote(['cat', self.remote_root + '/fixture.log']).decode()

    def command_processes(self):
        return json.loads(self.py(r'''
agent=int(services()['xnode-agent.service']['MainPID'])
rows={}
for p in Path('/proc').iterdir():
 if not p.name.isdigit():continue
 try:
  parts=(p/'stat').read_text().split(') ',1)[1].split()
  rows[int(p.name)]={'pid':int(p.name),'ppid':int(parts[1]),'state':parts[0],'start_ticks':parts[19]}
 except (FileNotFoundError,ProcessLookupError):pass
selected={agent}
for _ in range(10):
 next_set=selected|{pid for pid,row in rows.items() if row['ppid'] in selected}
 if next_set==selected:break
 selected=next_set
children=[]
for pid in sorted(selected-{agent}):
 try:
  row=rows[pid];row['exe']=os.readlink('/proc/'+str(pid)+'/exe')
  row['uid']=(Path('/proc')/str(pid)/'status').read_text().split('Uid:',1)[1].splitlines()[0].strip()
  children.append(row)
 except (FileNotFoundError,ProcessLookupError):pass
print(json.dumps(children))
'''))

    def restore(self):
        data = self.py(r'''
guard()
assert (ROOT/'stationary.json').exists(),'no consistent stationary point: preserve and hand back'
normal=json.loads((ROOT/'temporary-services.json').read_text()) if (ROOT/'temporary-services.json').exists() else None
state=services()
assert state['xray.service']['ActiveState']=='inactive','unexpected Core owner'
if state['xnode-agent.service']['ActiveState']=='active':
 assert normal and state['xnode-agent.service']['MainPID']==normal['xnode-agent.service']['MainPID'],'unexpected Agent owner'
 subprocess.run(['systemctl','stop','xnode-agent.service'],check=True)
if Path('/etc/systemd/system/'+UNIT).exists():subprocess.run(['systemctl','stop',UNIT],check=True)
if (ROOT/'fixture.pid').exists():
 pid=int((ROOT/'fixture.pid').read_text())
 if Path('/proc/'+str(pid)).exists():
  assert os.readlink('/proc/'+str(pid)+'/exe')==str(ROOT/'https-fixture')
  os.kill(pid,15)
  for _ in range(100):
   if not Path('/proc/'+str(pid)).exists():break
   time.sleep(.1)
  else:raise RuntimeError('fixture did not exit')
(ROOT/'new-objects').mkdir(exist_ok=True)
for name in ['/etc/systemd/system/'+UNIT,str(CA)]:
 p=Path(name)
 if p.exists():p.rename(ROOT/'new-objects'/p.name)
if (ROOT/'trust-before.json').exists():
 args=['update-ca-certificates','--fresh'] if ISOLATED_GUEST else ['update-ca-certificates']
 log_path=ROOT/'trust-restore.log'
 if ISOLATED_GUEST and log_path.exists():log_path=ROOT/('trust-restore-'+str(time.time_ns())+'.log')
 with log_path.open('wb') as log:subprocess.run(args,check=True,stdout=log,stderr=subprocess.STDOUT)
 # Official trust rebuilding may update directory metadata, but old member
 # contents, modes and symlink targets must return; retain complete inventories.
 paths=['/etc/ssl/certs','/usr/local/share/ca-certificates']
 fields=('st_mode','st_uid','st_gid','sha256','target','xattrs')
 before=json.loads((ROOT/'trust-before.json').read_text());after=inventory(paths)
 if ISOLATED_GUEST:
  restore_guest_trust_links(paths,before,after,fields)
  after=inventory(paths)
 for top,rows in before.items():
  assert rows.keys()==after[top].keys(),'trust member set changed'
  for key,row in rows.items():
   for field in fields:assert row.get(field)==after[top][key].get(field),'trust original member changed'
 write('trust-return.json',{'before':before,'after':after,'members_content_modes_links_equal':True})
for name in json.loads((ROOT/'moved.json').read_text()):
 p=Path(name);original=ROOT/'originals'/name.lstrip('/')
 if p.exists() or p.is_symlink():
  target=ROOT/'new-objects'/name.lstrip('/');target.parent.mkdir(parents=True,exist_ok=True);p.rename(target)
 if original.exists() or original.is_symlink():original.rename(p)
if (ROOT/'runtime-mount.json').exists():
 saved=json.loads((ROOT/'runtime-mount.json').read_text());runtime=Path('/run/xui').stat()
 assert any(line.split()[4]=='/run/xui' for line in Path('/proc/self/mountinfo').read_text().splitlines()),'runtime mount disappeared'
 assert (runtime.st_dev,runtime.st_ino)==(saved['st_dev'],saved['st_ino']),'runtime mount owner changed'
 write('temporary-runtime-final.json',inventory(['/run/xui']))
 subprocess.run(['umount','--','/run/xui'],check=True)
if (ROOT/'runtime-target-created.json').exists():
 created=json.loads((ROOT/'runtime-target-created.json').read_text());target=Path('/run/xui');observed=target.stat()
 assert (observed.st_dev,observed.st_ino)==(created['st_dev'],created['st_ino']),'temporary runtime target owner changed'
 assert not target.is_symlink() and not any(target.iterdir()),'temporary runtime target not empty'
 target.rmdir()
point=json.loads((ROOT/'stationary.json').read_text());actual=inventory(CANON+['/run/xui'])
assert actual==point['canonical'],'stationary canonical metadata/content mismatch'
# Exact complete DB/WAL/SHM bytes carry the saved identity. Do not open
# SQLite after the stationary comparison and before starting the Agent.
receipt={'canonical_equal':True,'identity_equal':True,'originals_stopped':True,'identity_comparison':'same complete stopped database collection; running identity attested before stop','db_members':point['db_members'],'canonical':actual}
write('stationary-return.json',receipt)
subprocess.run(['systemctl','daemon-reload'],check=True)
subprocess.run(['systemctl','start','xray.service','xnode-agent.service'],check=True)
for _ in range(100):
 state=services()
 if all(state[u]['ActiveState']=='active' for u in state) and Path('/run/xui/agent.sock').exists():break
 time.sleep(.1)
else:raise RuntimeError('original runtime did not recover')
before=json.loads((ROOT/'before.json').read_text())
for unit in state:
 assert state[unit]['UnitFileState']=='enabled'
 assert stable_exec_start(state[unit]['ExecStart'])==stable_exec_start(before['units'][unit]['ExecStart']),'standard ExecStart path/argv/flags changed'
for unit in ('xray.service','xnode-agent.service'):assert state[unit]['MainPID']!=before['units'][unit]['MainPID']
for unit in ('xnode-agent.service','xray.service'):
 assert os.readlink('/proc/'+state[unit]['MainPID']+'/exe')==before['executables'][unit]
assert identity()==point['identity']
# Actual UDS command/response correlation, distinct from socket-file existence.
uds=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM);uds.settimeout(5);uds.connect('/run/xui/agent.sock')
request={'schema_version':'command.xui/v1','request_id':'w13-active-return','command':'agent.health','payload':{}}
uds.sendall(json.dumps(request).encode()+b'\n');raw=b''
while not raw.endswith(b'\n'):
 part=uds.recv(65536)
 assert part,'Agent UDS closed before response'
 raw+=part
uds.close();health=json.loads(raw)
assert health['type']=='response' and health['request_id']==request['request_id'] and isinstance(health['ok'],bool) and health.get('data',{}).get('db_healthy') is True
config_binary={name:inventory([name])[name] for name in ['/usr/local/bin/xnode','/usr/local/bin/xnode-agent','/etc/xui/agent/config.json','/etc/xui/core/config.json',before['executables']['xray.service']]}
for name,rows in config_binary.items():
 original=next(group['.' if name==top else name[len(top)+1:]] for top,group in point['canonical'].items() if name==top or name.startswith(top+'/'))
 for field in ('st_mode','st_uid','st_gid','sha256','target','xattrs'):
  assert rows['.'].get(field)==original.get(field),'active standard binary/config changed: '+name+' '+field
active={'units':state,'before_units':before['units'],'stable_exec_start':{unit:stable_exec_start(state[unit]['ExecStart']) for unit in state},'original_identity':point['identity'],'boot_id':boot(),'agent_uds':{'socket_exists':Path('/run/xui/agent.sock').is_socket(),'request_response_matched':True,'health':health},'standard_config_binary':config_binary,'ssh_active':True,'running_db_bytes_not_compared':True}
write('active-return.json',active)
print(json.dumps({'stationary':receipt,'active':active}))
''')
        save(self.root, 'return-receipts.json', json.loads(data))
        # A new authenticated connection independently verifies SSH restoration.
        fresh, username, host = self.reconnect()
        try:
            fresh.remote(['true'])
            save(self.root, 'ssh-active-return.json', {'new_tcp_authenticated_connection': True, 'strict_existing_known_hosts': True, 'username': username, 'host': host})
        finally:
            fresh.client.close()


class GuestVM(VM):
    def __init__(self, root, profile, journal_unit, ports):
        import paramiko
        self.root, self.profile = root, profile
        self.ssh_port = profile['ssh_port']
        self.journal_unit = journal_unit
        self.refused_port, self.fixture_port = ports
        self.remote_root = profile['remote_root']
        self.machine_id, self.boot_id = profile['machine_id'], profile['boot_id']
        remote_settings = (
            f'\nROOT=Path({self.remote_root!r})\nUNIT={journal_unit!r}\n'
            f'CA=Path("/usr/local/share/ca-certificates")/(ROOT.name+".crt")\n'
            f'FIXTURE_PORTS={ports!r}\nISOLATED_GUEST=True\n'
            'MOVED.append("/etc/systemd/system/xnode-agent.service")\n'
            f'assert os.geteuid()==0 and Path("/etc/machine-id").read_text().strip()=={self.machine_id!r}'
            f' and boot()=={self.boot_id!r}, "assigned guest identity or boot differs"\n'
        )
        self.remote_program = REMOTE_COMMON + REMOTE_GUEST_TRUST + remote_settings
        host_key = profile['host_public_key']
        key = paramiko.Ed25519Key(data=base64.b64decode(host_key.split()[1], validate=True))
        self.client = paramiko.SSHClient()
        self.client.get_host_keys().add(f"[{profile['host']}]:{self.ssh_port}", key.get_name(), key)
        self.client.set_missing_host_key_policy(paramiko.RejectPolicy())
        try:
            self.client.connect(profile['host'], port=self.ssh_port, username=profile['username'],
                                key_filename=profile['private_key_file'], timeout=8, banner_timeout=8, auth_timeout=8,
                                allow_agent=False, look_for_keys=False)
            self.py('pass')
        except BaseException:
            self.client.close()
            raise

    def py(self, code):
        return self.remote(['python3', '-I', '-'], (self.remote_program + '\n' + code).encode())

    def seed_input(self):
        profile = self.profile
        return json.dumps({'mode': 'guest', 'host': profile['host'], 'ssh_port': self.ssh_port,
                           'username': profile['username'], 'host_key': profile['host_public_key'],
                           'private_key': Path(profile['private_key_file']).read_text()}).encode()

    def reconnect(self):
        profile = self.profile
        return (GuestVM(self.root, profile, self.journal_unit, (self.refused_port, self.fixture_port)),
                profile['username'], profile['host'])


def snapshot(root):
    with sqlite3.connect(root / 'controller.db') as db:
        schema = list(db.execute("SELECT type,name,tbl_name,sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY type,name"))
        tables = [r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
        rows = {t: list(db.execute('SELECT * FROM "' + t + '" ORDER BY rowid')) for t in tables}
        columns = {t: list(db.execute('PRAGMA table_info("' + t + '")')) for t in tables}
    return json.loads(json.dumps({'schema': schema, 'columns': columns, 'rows': rows}, default=lambda b: {'blob_hex': b.hex()}))


def read_task_logs(db, task_id):
    return [dict(row) for row in db.execute(
        'SELECT task_id, sequence, stream, source, message, created_at FROM task_logs WHERE task_id=? ORDER BY sequence',
        (task_id,))]


def read_interrupted_tasks(path, accepted_ids):
    records = {}
    with closing(sqlite3.connect(path.as_uri() + '?mode=ro', uri=True)) as db:
        db.row_factory = sqlite3.Row
        db.execute('BEGIN')
        for case, task_id in accepted_ids.items():
            row = db.execute('SELECT id, kind, status, phase FROM tasks WHERE id=?', (task_id,)).fetchone()
            records[case] = {'accepted_id': task_id, 'task': dict(row) if row is not None else None,
                             'logs': read_task_logs(db, task_id)}
    return records


def verify_interrupted_tasks(records, *, before=None):
    ids = [records[case]['accepted_id'] for case in INTERRUPTED_TASK_STATES]
    assert all(isinstance(task_id, str) and task_id for task_id in ids) and ids[0] != ids[1], (
        'two distinct accepted Task IDs required')
    for case, status in INTERRUPTED_TASK_STATES.items():
        record = records[case]
        task_id = record['accepted_id']
        row = record['task']
        assert row is not None, case + ' accepted Task missing from database'
        assert row['id'] == task_id and row['kind'] == 'node.command.template', (
            case + ' stored Task does not match accepted ID and kind')
        if before is None:
            assert row['status'] == status, case + ' unexpected stored status before reopen'
        else:
            assert task_id == before[case]['accepted_id'], case + ' accepted Task ID changed across reopen'
            assert row['status'] == 'failed' and row['phase'] == 'unknown', case + ' stored Task recovered to an unexpected state'
            # Recovery classifies the Task rows and does not append any log.
            assert record['logs'] == before[case]['logs'], case + ' committed Task logs changed across reopen'


class TaskDetailsFields(HTMLParser):
    def __init__(self):
        super().__init__()
        self.fields = {'id': [], 'status': [], 'payload': []}
        self.drawer = False
        self.details = False
        self.field = None
        self.label = ''
        self.text = []

    def handle_starttag(self, tag, attrs):
        if tag == 'aside':
            self.drawer = 'task-drawer' in (dict(attrs).get('class') or '').split()
        elif tag == 'dl' and self.drawer:
            self.details = 'task-details' in (dict(attrs).get('class') or '').split()
            self.label = ''
        elif self.details and tag in ('dt', 'dd'):
            self.field = tag
            self.text = []

    def handle_endtag(self, tag):
        if tag == 'aside':
            self.drawer = False
        elif tag == 'dl':
            self.details = False
        elif tag == self.field:
            value = ''.join(self.text).strip()
            if tag == 'dt':
                self.label = value
            else:
                if self.label in self.fields:
                    self.fields[self.label].append(value)
                self.label = ''
            self.field = None

    def handle_data(self, data):
        if self.field is not None:
            self.text.append(data)


def verify_task_payload(source, payload, expected):
    assert isinstance(payload, dict) and payload.keys() == expected.keys(), source + ' Task payload fields differ'
    for field, value in expected.items():
        actual = payload[field]
        assert type(actual) is type(value) and actual == value, source + ' Task payload differs: ' + field


def verify_task_results(root, case, stem, accepted_id, expected, details, task_events):
    # browser.mjs compared all nine preview fields before confirming once.
    preview = expected['preview']
    assert set(preview) == {*TASK_PUBLIC_FIELDS, 'ssh_username'}, 'independent preview fields differ'
    public = {field: preview[field] for field in TASK_PUBLIC_FIELDS}
    outcome, error_code = TASK_RESULT_CLASSES[case]
    assert expected['outcome'] == outcome, case + ' sealed outcome differs from the scenario'
    assert expected.get('error_code', error_code) == error_code, case + ' sealed error code differs from the scenario'
    terminal = dict(public, outcome=expected['outcome'], exit_code=expected['exit_code'],
                    output_complete=expected['output_complete'], error_code=error_code)
    waiting = dict(public, outcome='queued', exit_code=None, output_complete=False, error_code='')
    sql_status, display_status = ('success', 'succeeded') if outcome == 'completed' else ('failed', 'failed')

    accepted = json.loads((root / (case + '-accepted.json')).read_bytes())['data']
    stored = json.loads((root / (stem + '-sql-get.json')).read_bytes())
    dom = json.loads((root / (stem + '-tasks-dom.json')).read_bytes())
    assert len(details['status']) == len(details['payload']) == 1, 'Task details must show one status and payload'
    html = {'id': details['id'][0], 'status': details['status'][0], 'payload': json.loads(details['payload'][0])}
    records = [('accepted', accepted, 'queued', waiting), ('SQLite', stored['sql_task'], sql_status, terminal),
               ('GET', stored['task'], display_status, terminal), ('detail HTML', html, display_status, terminal)]
    records.extend(('task event', event, display_status, terminal) for event in task_events)
    for source, record, status, payload in records:
        assert record is not None and record.get('id') == accepted_id, source + ' Task ID differs from accepted ID'
        assert record.get('status') == status, source + ' Task status differs: expected ' + status
        verify_task_payload(source, record.get('payload'), payload)
    verify_task_payload('detail JSON', dom['payload'], terminal)


def verify_task_readback(root, stem, accepted_id, *, expected=None):
    details = TaskDetailsFields()
    details.feed((root / (stem + '-tasks-dom.html')).read_text(encoding='utf-8'))
    details.close()
    raw = (root / (stem + '-events.sse')).read_text(encoding='utf-8')
    tasks, logs = [], []
    for block in raw.split('\n\n')[:-1]:
        header, _, data = block.partition('\ndata: ')
        event = header.split('\n')[-1]
        if event == 'event: task':
            tasks.append(json.loads(data))
        elif event == 'event: log':
            logs.append(json.loads(data))
    task_ids = [record.get('id') if isinstance(record, dict) else None for record in tasks]
    save(root, stem + '-readback-ids.json',
         {'accepted_id': accepted_id, 'detail_ids': details.fields['id'], 'task_event_ids': task_ids})
    assert isinstance(accepted_id, str) and accepted_id, 'accepted Task ID missing'
    assert details.fields['id'] == [accepted_id], 'Task details must show exactly one matching ID'
    assert task_ids and all(task_id == accepted_id for task_id in task_ids), 'Task event ID missing or differs from accepted ID'
    assert all(log['task_id'] == accepted_id for log in logs), 'Task log event ID differs from accepted ID'
    if expected is not None:
        verify_task_results(root, stem.removesuffix('-reopen'), stem, accepted_id, expected, details.fields, tasks)
    return logs


def normal(root, bundle):
    import paramiko  # dependency is checked before any remote mutation
    del paramiko
    build = verify_prepared(root, bundle)
    assert time.time()<LATEST_ENTRY,'new normal entry deadline passed; preserve preparation without VM activity'
    writer = json.loads(WRITER.read_text())
    assert writer['writer_thread'] == ACTUAL and writer['writer_role'] == 'W13-command-templates-2251' and writer['remote_root'] == REMOTE and not writer['pm_concurrent_remote_writes']
    assert writer['owner_thread']=='01a1df75-8263-72e2-922f-9d24581abf85' and not writer['writer_returned'] and writer['pm_task_version']==TASK_CONTRACT
    assert writer['current_window_normal_runs_allowed']==1 and writer['current_window_normal_runs_observed']==0
    assert not (root / 'normal-started.json').exists(), 'first normal already started; preserve and report, never rerun'
    with socket.socket() as s:
        s.bind(('127.0.0.1', 33551))
    save(root, 'normal-started.json', {'time': time.time(), 'actual': ACTUAL, 'normal_count': 1})
    profile = json.loads(subprocess.check_output(['sudo', '-n', 'cat', RESOURCE]))
    assert profile['host_current'] == '10.1.2.6' and profile['user'] == bundle['expected']['ssh_username']
    run_cases(root, bundle, build, lambda: VM(root, profile), bundle['input']['original_installation'],
              profile['host_current'], 33551, PRODUCT_STOP)


def run_cases(root, bundle, build, connect, installation, node_host, controller_port, product_stop):
    env = dict(os.environ, COMMAND_TEMPLATES_PRODUCTION_ROOT=str(root), COMMAND_TEMPLATES_PLAYWRIGHT=build['playwright'], COMMAND_TEMPLATES_CHROMIUM=build['chromium'])
    vm, process, log, protected = None, None, None, False
    base = f'http://127.0.0.1:{controller_port}'
    def product_budget(reserve=0):
        if time.time()+reserve>=product_stop:
            raise RuntimeError('product time budget reached; preserve partial result and begin safe return')
    def get(path):
        product_budget(40)
        with urllib.request.urlopen(base + path, timeout=40) as r:
            return r.read()
    def start(index):
        nonlocal process, log
        log = (root / ('controller-' + str(index) + '.log')).open('wb')
        process = subprocess.Popen([str(root / 'xpanel-controller'), '-config', str(root / 'controller.json')], stdout=log, stderr=subprocess.STDOUT, env=env)
        for _ in range(100):
            if process.poll() is not None:
                raise RuntimeError('normal Controller exited; preserve first result')
            try:
                get('/api/v1/nodes'); return
            except OSError:
                time.sleep(.1)
        raise RuntimeError('normal Controller listener unavailable')
    def stop(hard=False):
        nonlocal process
        if process and process.poll() is None:
            process.send_signal(signal.SIGKILL if hard else signal.SIGTERM)
            process.wait(timeout=20)
        if log:
            log.close()
        process = None
    def browser(action, case, suffix=''):
        product_budget(65)
        browser_env = dict(env, COMMAND_TEMPLATES_NODE_HOST=node_host, COMMAND_TEMPLATES_NODE_PORT=str(vm.ssh_port))
        command(root, case + suffix + '-' + action + '-browser.log',
                ['node', str(REPO / MATERIALS / 'browser.mjs'), str(root), base, action, case, suffix],
                browser_env, timeout=60, preparation_stop=product_stop)
    def accepted_task_id(case):
        return json.loads((root / (case + '-accepted.json')).read_text())['data']['id']
    def task(task_id):
        row = json.loads(get('/api/v1/tasks/' + task_id))['data']
        assert row['id'] == task_id, 'GET returned a different Task ID'
        return row
    def wait_task(task_id, state=None):
        for _ in range(300):
            row = task(task_id)
            if row['status'] == state if state else row['status'] in ('succeeded', 'failed'):
                return row
            time.sleep(.1)
        raise RuntimeError('Task state not observed: ' + task_id)
    def evidence(case, suffix='', *, task_id=None):
        task_id = accepted_task_id(case) if task_id is None else task_id
        stem = case + suffix
        row = wait_task(task_id)
        raw = get('/api/v1/tasks/' + task_id + '/events')
        (root / (stem + '-events.sse')).write_bytes(raw)
        browser('read', case, suffix)
        with closing(sqlite3.connect((root / 'controller.db').as_uri() + '?mode=ro', uri=True)) as db:
            db.row_factory = sqlite3.Row
            db.execute('BEGIN')
            stored = db.execute('SELECT id, status, payload FROM tasks WHERE id=?', (task_id,)).fetchone()
            sql_task = dict(stored) if stored is not None else None
            stored_logs = read_task_logs(db, task_id)
        payload = json.loads(sql_task['payload']) if sql_task is not None else None
        if sql_task is not None:
            sql_task['payload'] = payload
        logs = [{field: log[field] for field in ('sequence', 'stream', 'source', 'message')} for log in stored_logs]
        save(root, stem + '-sql-get.json', {'task': row, 'logs': logs, 'payload': payload, 'sql_task': sql_task})
        outputs = {stream: ''.join(log['message'] for log in logs if log['stream'] == stream)
                   for stream in ('stdout', 'stderr')}
        for stream, actual in outputs.items():
            (root / (stem + '-' + stream + '.txt')).write_text(actual)
        expected = bundle['expected']['cases'][case]
        events = verify_task_readback(root, stem, task_id, expected=expected)
        dom = json.loads((root / (stem + '-tasks-dom.json')).read_bytes())
        normalize = lambda ls: [(str(l['sequence']), l['stream'], l['source'], l['message']) for l in ls]
        assert normalize(logs) == normalize(dom['logs']) == normalize(events)
        for stream, actual in outputs.items():
            assert actual == expected[stream], case + ' ' + stream + ' bytes mismatch'
        return row
    try:
        vm = connect()
        vm.preflight(installation)
        protected = True
        stationary = vm.protect()
        save(root, 'vm-stationary.json', stationary)
        product_budget(60)
        vm.install(bundle)
        product_budget(65)
        node_before = vm.test_node_state()
        save(root, 'node-state-before.json', node_before)
        verify_test_node_state(node_before, bundle['input']['node_id'])
        product_budget(65)
        command(root, 'seed.log', [str(root / 'controller-seed.test'), '-test.run', '^TestCommandTemplateProductionSeed$', '-test.v'], env, stdin=vm.seed_input(), timeout=60, preparation_stop=product_stop)
        before = snapshot(root); save(root, 'independent-before.json', before)
        # All declared independent rows must actually exist, including BLOBs.
        for table in bundle['expected']['nonempty_tables']:
            assert before['rows'][table], 'empty independent state: ' + table
        start(1); pid1 = process.pid
        browser('cancel', 'https-success')
        with sqlite3.connect(root / 'controller.db') as db:
            task_count = db.execute('SELECT count(*) FROM tasks').fetchone()[0]
            for action in ('edit-parameter', 'switch-node'):
                browser(action, 'https-success')
                assert db.execute('SELECT count(*) FROM tasks').fetchone()[0] == task_count, action + ' created a Task'
        rejected = []
        https_params = next(case['params'] for case in bundle['input']['cases'] if case['id'] == 'https-success')
        https_version = bundle['expected']['cases']['https-success']['preview']['template_version']
        incomplete_https = {name: https_params[name] for name in ('url', 'username')}
        invalid_requests = [
            ('journal-unit', '1', 'run', {'unit': vm.journal_unit, 'lines': '01'}),
            ('https-basic-status', https_version, 'run', incomplete_https),
        ]
        if https_version == '2':
            old_params = {**incomplete_https, 'password': 'version-check-only'}
            invalid_requests.extend([
                ('https-basic-status', '1', 'preview', old_params),
                ('https-basic-status', '1', 'run', old_params),
            ])
        for template, version, action, params in invalid_requests:
            request = urllib.request.Request(base + '/api/v1/nodes/' + bundle['input']['node_id'] + '/command-templates/' + template + '/' + action, data=json.dumps({'template_version': version, 'params': params}).encode(), headers={'Content-Type': 'application/json'})
            try:
                urllib.request.urlopen(request, timeout=10)
                raise AssertionError('invalid template request was accepted')
            except urllib.error.HTTPError as error:
                assert error.code == 400 and error.headers['Cache-Control'] == 'no-store'
                response = json.loads(error.read())
                assert response['request_id'] and 'data' not in response
                rejected.append({'template': template, 'version': version, 'action': action, 'status': error.code, 'response': response})
        save(root, 'invalid-parameters-zero-execution.json', rejected)
        with sqlite3.connect(root / 'controller.db') as db:
            assert db.execute("SELECT count(*) FROM tasks WHERE kind='node.command.template'").fetchone()[0] == 0
        assert vm.fixture_log() == ''
        for case in ('journal', 'https-success', 'https-wrong', 'https-refused'):
            browser('submit', case); evidence(case)
        held_url = next(case['params']['url'] for case in bundle['input']['cases'] if case['id'] == 'held')
        held_preview = bundle['expected']['cases']['held']['preview']
        assert held_url == held_preview['params']['url'], 'sealed held URL differs from its input'
        parts = urllib.parse.urlsplit(held_url)
        if held_preview['template_version'] == '1':
            # The historical receiver logged the decoded path; v2 logs the request target.
            held_target = urllib.parse.unquote(parts.path)
        else:
            _, separator, query = held_url.split('#', 1)[0].partition('?')
            held_target = parts.path + separator + query
        held_record = f'request {held_target} status 200'
        assert bundle['expected']['fixture_log'].splitlines().count(held_record) == 1, (
            'sealed fixture log must contain exactly one successful held record')
        log_before_held = vm.fixture_log()
        assert held_record not in log_before_held.splitlines(), 'held record was already present before its submit'
        browser('submit', 'held')
        held_id = accepted_task_id('held')
        wait_task(held_id, 'running')
        for _ in range(100):
            received = vm.fixture_log()
            if received != log_before_held:
                break
            time.sleep(.1)
        save(root, 'held-fixture-before.json', {'observed_at': time.time(), 'held_id': held_id,
             'expected_record': held_record, 'log_before_submit': log_before_held, 'log': received})
        if received == log_before_held:
            raise RuntimeError('held receiver request not observed')
        assert received == log_before_held + held_record + '\n', 'held receiver record differs from the sealed successful request'
        held_processes = vm.command_processes()
        save(root, 'held-node-processes-before.json', held_processes)
        assert any(p['exe'].endswith('/curl') and p['uid'].split()[0] == '0' for p in held_processes), 'real root child not observed'
        browser('submit', 'queued')
        interrupted_ids = {'held': held_id, 'queued': accepted_task_id('queued')}
        observed = {}
        observed_at = {}
        for case, task_id in interrupted_ids.items():
            observed[case] = task(task_id)
            observed_at[case] = time.time()
        observed['get_observed_at'] = observed_at
        save(root, 'pre-interruption.json', observed)
        assert observed['queued']['status'] == 'queued'

        old_controller = process
        stop(hard=True)
        # Capture the last committed rows after wait() and before recovery.
        old_exit_observed_at = time.time()
        interrupted_before = read_interrupted_tasks(root / 'controller.db', interrupted_ids)
        save(root, 'interrupted-tasks-before-reopen.json',
             {'pid': pid1, 'exit_code': old_controller.returncode, 'exit_observed_at': old_exit_observed_at,
              'observed_at': time.time(), 'tasks': interrupted_before})
        verify_interrupted_tasks(interrupted_before)

        start(2); pid2 = process.pid
        interrupted_after = read_interrupted_tasks(root / 'controller.db', interrupted_ids)
        save(root, 'interrupted-tasks-after-reopen.json',
             {'pid': pid2, 'observed_at': time.time(), 'tasks': interrupted_after})
        assert pid1 != pid2
        verify_interrupted_tasks(interrupted_after, before=interrupted_before)
        for case in ('journal', 'https-success', 'https-wrong', 'https-refused', 'held', 'queued'):
            evidence(case, '-reopen', task_id=interrupted_ids.get(case))
        product_budget(bundle['input']['fixture']['held_seconds']+60)
        time.sleep(bundle['input']['fixture']['held_seconds'])
        after_processes = vm.command_processes()
        save(root, 'held-node-processes-after.json', after_processes)
        assert not any((p['pid'],p['start_ticks']) in {(old['pid'],old['start_ticks']) for old in held_processes} for p in after_processes), 'held child did not exit within its bound'
        requests = vm.fixture_log()
        (root / 'fixture-requests.txt').write_text(requests)
        assert requests == bundle['expected']['fixture_log'], 'fixture request count or non-replay mismatch'
        product_budget(65)
        node_after = vm.test_node_state()
        save(root, 'node-state-after.json', node_after)
        verify_test_node_state(node_after, bundle['input']['node_id'], before=node_before)
        stop()
        after = snapshot(root); save(root, 'independent-after.json', after)
        assert before['schema'] == after['schema'] and before['columns'] == after['columns']
        # Original polling can append observation rows. All seeded independent
        # state, including old Tasks/logs, compares without projecting columns.
        for table, rows in before['rows'].items():
            if table in ('tasks', 'task_logs'):
                assert all(row in after['rows'][table] for row in rows)
            elif table in ('node_snapshots', 'node_observations', 'node_traffic_history') and not rows:
                continue
            else:
                assert rows == after['rows'][table], 'independent rows/BLOB changed: ' + table
        # Check all newly public and persisted materials, excluding private
        # input, key/config/DB files and build inputs. This supplements actual
        # receiver consumption and bytes comparison; it is not the oracle.
        for case in bundle['input']['cases']:
            private = case['params'].get('password')
            if not private: continue
            private_stdin = bundle['expected']['cases'][case['id']]['private_stdin']
            variants = [private.encode(), json.dumps(private, ensure_ascii=False).encode()[1:-1], json.dumps(private).encode()[1:-1], base64.b64encode(private.encode()), private_stdin.encode(), base64.b64encode(private_stdin.encode()), json.dumps(private_stdin, ensure_ascii=False).encode()[1:-1]]
            public = [p for p in root.iterdir() if p.is_file() and (p.suffix in ('.html', '.sse') or 'accepted' in p.name or 'http.json' in p.name or 'sql-get.json' in p.name or p.name.startswith('interrupted-tasks-') or p.name.startswith('controller-') and p.suffix == '.log')]
            for p in public:
                data = p.read_bytes(); assert not any(v in data for v in variants), 'private value leaked to ' + p.name
            encoded_config = private.replace('\\', '\\\\').replace('"', '\\"').encode()
            with sqlite3.connect(root / 'controller.db') as db:
                for table in ('tasks', 'task_logs'):
                    for row in db.execute('SELECT * FROM '+table):
                        for cell in row:
                            if not isinstance(cell,(str,bytes)):continue
                            data=cell.encode() if isinstance(cell,str) else cell
                            assert not any(v in data for v in variants + [encoded_config]), 'private value reached SQLite Task state'
        save(root, 'normal-result.json', {'complete': True, 'pid1': pid1, 'pid2': pid2, 'source_commit': build['source_commit'], 'cases': list(bundle['expected']['cases']), 'schema_columns_equal': True, 'seeded_independent_rows_blobs_equal': True, 'interrupted_task_logs_equal': True, 'temporary_node_state_equal': True, 'polling_observations_separately_retained': True, 'fixture_log_equal': True, 'normal_count': 1})
    except BaseException as failure:
        save(root, 'first-failure.json', {'type': type(failure).__name__, 'cause': str(failure), 'normal_count': 1, 'automatic_second_run': False})
        raise
    finally:
        stop()
        if vm:
            try:
                if protected:
                    try:
                        vm.restore()
                    except BaseException as failure:
                        save(root, 'restore-failure.json', {'type': type(failure).__name__, 'cause': str(failure), 'writer_returned': False})
                        raise
            finally:
                vm.client.close()


def owned_private(path):
    info = path.stat()
    assert info.st_uid == os.geteuid() and info.st_mode & 0o077 == 0, 'guest inputs and roots must be owned and private'
    return path


def guest_cases(bundle, username):
    assert set(bundle) == {'input', 'expected'}, 'sealed input and independent expected are required'
    inp, expected = bundle['input'], bundle['expected']
    cases = {case['id']: case for case in inp['cases']}
    assert len(inp['cases']) == len(cases) == len(TASK_RESULT_CLASSES)
    assert cases.keys() == expected['cases'].keys() == TASK_RESULT_CLASSES.keys(), 'six named cases required'
    assert expected['ssh_username'] == username
    assert all(inp[name] for name in ('node_id', 'node_alias', 'preserved_node_id', 'client_id', 'journal_stdout'))
    assert inp['node_id'] != inp['preserved_node_id'] and expected['nonempty_tables']
    journal = cases['journal']['params']['unit']
    assert cases['journal']['template_id'] == 'journal-unit'
    assert re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9_.-]{0,118}\.service', journal), 'guest journal fixture must be a new simple service'
    ports = {}
    for name, case in cases.items():
        if name == 'journal':
            continue
        url = urllib.parse.urlsplit(case['params']['url'])
        assert case['template_id'] == 'https-basic-status'
        assert (url.scheme, url.hostname) == ('https', '127.0.0.1'), 'guest fixture URL is not loopback: ' + name
        assert url.username is None and not url.fragment
        assert url.port is not None and 1024 <= url.port <= 65535
        path = urllib.parse.unquote(url.path)
        assert path.startswith('/') and (path == '/held') == (name == 'held'), 'guest fixture path differs: ' + name
        ports[name] = url.port
    listener, refused = ports['https-success'], ports['https-refused']
    assert refused != listener and all(port == listener for name, port in ports.items() if name != 'https-refused')
    fixture = inp['fixture']
    assert type(fixture['held_seconds']) is int and 1 <= fixture['held_seconds'] <= 25
    assert fixture['username'] and fixture['password']
    return journal, (refused, listener)


def guest_window(value):
    parsed = datetime.fromisoformat(value)
    assert parsed.utcoffset() == timedelta(0), 'assignment times must have an explicit UTC offset'
    return parsed.timestamp()


def guest_normal(root, case_file, prepared, profile_path):
    import paramiko  # check the dependency before claiming a run
    del paramiko
    os.umask(0o077)
    assert case_file.is_file() and prepared.is_dir() and profile_path.is_file()
    for path in (root.parent, case_file, prepared, profile_path):
        owned_private(path)
    assert not root.exists() and not root.is_symlink(), 'fresh guest run root required; never replay'
    profile = json.loads(profile_path.read_bytes())
    actual = os.environ.get('CODEX_THREAD_ID')
    assert actual and profile['writer_thread'] == actual and profile['assignment'].strip(), 'current guest writer assignment required'
    assert profile['host'] == '127.0.0.1' and profile['username'] == 'root', 'isolated guest requires its own loopback SSH endpoint'
    for name in ('controller_port', 'ssh_port'):
        assert type(profile[name]) is int and 1024 <= profile[name] <= 65535, 'invalid guest port: ' + name
    assert profile['controller_port'] != profile['ssh_port']
    assert re.fullmatch(r'[0-9a-f]{32}', profile['machine_id']) and profile['machine_id'] != VM.machine_id, 'assigned guest machine must differ from VM23'
    assert re.fullmatch(r'[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}', profile['boot_id'])
    assert re.fullmatch(r'/opt/xui-[a-z0-9][a-z0-9-]{0,63}', profile['remote_root']), 'isolated guest requires a fresh /opt/xui-* directory'
    for name in ('private_key_file', 'host_public_key_file'):
        path = Path(profile[name])
        assert path.is_absolute() and path.is_file(), 'missing absolute guest key file: ' + name
        owned_private(path)
    profile['host_public_key'] = Path(profile['host_public_key_file']).read_text()
    keys = profile['host_public_key'].split()
    assert len(profile['host_public_key'].splitlines()) == 1 and len(keys) >= 2 and keys[0] == 'ssh-ed25519', 'expected one approved Ed25519 host public key'
    installation = profile['original_installation']
    assert len(installation) == len(GUEST_STANDARD_PATHS) + 1 and GUEST_STANDARD_PATHS <= installation.keys()
    assert all(re.fullmatch(r'[0-9a-f]{64}', value) for value in installation.values())
    latest_entry = guest_window(profile['latest_entry_utc'])
    product_stop = guest_window(profile['product_stop_utc'])
    assert time.time() < latest_entry <= product_stop - 65, 'guest writer window closed or lacks product time'
    raw = case_file.read_bytes()
    assert digest(raw) == profile['case_sha256'], 'sealed guest cases differ from the assigned digest'
    bundle = json.loads(raw)
    journal, ports = guest_cases(bundle, profile['username'])
    with socket.socket() as listener:
        listener.bind(('127.0.0.1', profile['controller_port']))
    entry, pinned, seed_blob = verify_build_inputs()
    assert not any((prepared / name).exists() for name in ('normal-started.json', 'guest-started.json')), 'preparation was already a run root'
    prepared_bundle = json.loads((prepared / 'sealed.json').read_bytes())
    build = verify_prepared(prepared, prepared_bundle, local_actual=actual)
    assets, browser = verify_local_artifacts(prepared, build)
    assert time.time() < latest_entry, 'guest entry deadline passed before creating the run'
    root.mkdir(mode=0o700)
    (root / 'sealed.json').write_bytes(raw)
    save(root, 'input.json', bundle['input'])
    save(root, 'seal.json', {'sha256': digest(raw), 'assignment': profile['assignment'], 'prepared_separately': True})
    for name in build['binaries']:
        (root / name).symlink_to(prepared / name)
    (root / 'secret-key').write_bytes(base64.b64encode(os.urandom(32)) + b'\n')
    save(root, 'controller.json', {'database': {'path': str(root / 'controller.db'), 'busy_timeout': '5s'},
                                  'secret_codec': {'key_file': str(root / 'secret-key')},
                                  'http': {'enabled': True, 'bind_address': '127.0.0.1', 'port': profile['controller_port']},
                                  'https': {'enabled': False}})
    save(root, 'build.json', {'entry_commit': entry, 'fixed_build_inputs_sha256': digest(pinned),
                             'build_source': build['source_commit'], 'task_contract': PREPARE_CONTRACT,
                             'binaries': build['binaries'], 'guest_seed_blob': seed_blob,
                             'guest_seed_sha256': build['binaries']['controller-seed.test'],
                             'embedded_spa': assets, 'browser': browser})
    assert time.time() < latest_entry, 'guest entry deadline passed before authentication'
    save(root, 'guest-started.json', {'time': time.time(), 'actual': actual, 'assignment': profile['assignment'],
                                     'machine_id': profile['machine_id'], 'boot_id': profile['boot_id'],
                                     'remote_root': profile['remote_root'], 'normal_count': 1})
    run_cases(root, bundle, build, lambda: GuestVM(root, profile, journal, ports), installation,
              profile['host'], profile['controller_port'], product_stop)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--case-file', type=Path, required=True)
    parser.add_argument('--run', type=Path, required=True)
    parser.add_argument('--prepare-only', action='store_true')
    parser.add_argument('--guest-profile', type=Path)
    parser.add_argument('--prepared', type=Path)
    args = parser.parse_args()
    if not __debug__:
        parser.error('run with Python assertions enabled')
    if bool(args.guest_profile) != bool(args.prepared) or (args.guest_profile and args.prepare_only):
        parser.error('--guest-profile and --prepared are required together for guest normal')
    if not args.prepare_only and not args.guest_profile:
        assert os.environ.get('CODEX_THREAD_ID') == ACTUAL, 'run only as the actual bound Worker'
    root = args.run.resolve()
    assert root.is_relative_to(REPO / '.local'), 'all build/dependency/evidence files belong to this task local area'
    if args.prepare_only:
        prepare_only(root, args.case_file.resolve())
        return
    if args.guest_profile:
        assert args.run.absolute() == root, 'new guest run must not use a symlink'
        guest_normal(root, args.case_file.resolve(), args.prepared.resolve(), args.guest_profile.resolve())
        print('Guest normal and two return receipts saved:', root)
        return
    bundle = json.loads(args.case_file.read_text())
    assert set(bundle) == {'input', 'expected'}
    if not root.exists():
        prepare(root, bundle)
    else:
        assert json.loads((root / 'sealed.json').read_text()) == bundle
    verify_prepared(root, bundle)
    normal(root, bundle)
    print('First normal and two return receipts saved:', root)

if __name__ == '__main__':
    main()
