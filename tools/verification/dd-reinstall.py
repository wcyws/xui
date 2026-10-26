#!/usr/bin/env python3
"""DD's real package seams on the assigned host; external inputs are read-only.

Uses the original Controller proof's HTTP, Task and process helpers and the
production Bootstrap/Node recovery providers. No service shim, second VM,
private binary upload, installer or DD UI is introduced by this first stage.
"""
import argparse
import base64
import csv
import difflib
import gzip
import hashlib
import importlib.util
import io
import json
import os
import pathlib
import shlex
import socket
import signal
import sqlite3
import stat
import subprocess
import sys
import tarfile
import threading
import time
import traceback
import urllib.request
import uuid


def artifact_newc(raw):
    """Read the retained newc bytes without extracting or executing members."""
    members, offset = {}, 0
    while True:
        header = raw[offset:offset + 110]
        if len(header) != 110 or header[:6] != b'070701':
            raise ValueError('retained initrd is not complete newc')
        mode = int(header[14:22], 16)
        size, namesize = int(header[54:62], 16), int(header[94:102], 16)
        start = offset + 110
        name = raw[start:start + namesize - 1].decode()
        start = (start + namesize + 3) & ~3
        if name == 'TRAILER!!!':
            return members
        data = raw[start:start + size]
        if len(data) != size:
            raise ValueError('retained initrd member is truncated')
        members[name] = {'mode': mode, 'data': data}
        offset = (start + size + 3) & ~3


def artifacts_main():
    """Local material read only; never imports the original VM proof providers."""
    parser = argparse.ArgumentParser(description='Read one same-prepare private archive; no Node calls')
    parser.add_argument('--archive', required=True)
    parser.add_argument('--record', help='optional original private node-dd-plans/<root>/plan.json')
    args = parser.parse_args(sys.argv[2:])
    path = pathlib.Path(args.archive)
    archive = path.read_bytes()
    digest = hashlib.sha256(archive).hexdigest()
    if stat.S_IMODE(path.stat().st_mode) != 0o600:
        raise ValueError('private archive mode differs from 0600')
    if stat.S_IMODE(path.parent.stat().st_mode) != 0o700:
        raise ValueError('private archive directory mode differs from 0700')
    files = {}
    with tarfile.open(fileobj=io.BytesIO(archive), mode='r:') as retained:
        for member in retained:
            if member.isdir() and member.mode == 0o700:
                continue
            if not member.isfile() or member.mode != 0o600:
                raise ValueError('retained archive member type/private mode differs')
            files[member.name] = retained.extractfile(member).read()
    association = json.loads(files['artifacts/association.json'])
    manifest = list(csv.DictReader(io.StringIO(files['artifacts/manifest.tsv'].decode()), delimiter='\t'))
    for item in manifest:
        data = files['artifacts/' + item['path']]
        if hashlib.sha256(data).hexdigest() != item['sha256'] or len(data) != int(item['size']) or item['private_mode'] != '600':
            raise ValueError('retained manifest digest/size/private mode differs')
    if set(files) != {'artifacts/association.json', 'artifacts/manifest.tsv'} | {'artifacts/' + x['path'] for x in manifest}:
        raise ValueError('archive contains unlisted files')
    if args.record:
        record = json.loads(pathlib.Path(args.record).read_bytes())
        receipt = record['installer_artifacts']
        if association != receipt['association'] or digest != receipt['sha256'] or len(archive) != receipt['size']:
            raise ValueError('original private receipt/archive association differs')
        prepared = record['result']['preparation']
        for name, field in [('inputs/kernel', 'kernel_sha256'), ('outputs/initrd.modified.gz', 'initrd_sha256')]:
            if hashlib.sha256(files['artifacts/' + name]).hexdigest() != prepared[field]:
                raise ValueError('retained bytes differ from original prepared installer')
    raw = artifact_newc(gzip.decompress(files['artifacts/inputs/initrd.raw.gz']))
    modified = artifact_newc(gzip.decompress(files['artifacts/outputs/initrd.modified.gz']))
    if list(modified) != files['artifacts/outputs/initrd-members.txt'].decode().splitlines():
        raise ValueError('retained member table differs from modified CPIO')
    assets = pathlib.Path(__file__).resolve().parents[2] / 'internal/controller/dd/assets'
    bundle = hashlib.sha256()
    for asset in sorted(assets.iterdir()):
        bundle.update(asset.name.encode() + b'\0' + hashlib.sha256(asset.read_bytes()).hexdigest().encode() + b'\0')
    if bundle.hexdigest() != association['source_bundle_sha256']:
        raise ValueError('use the original associated source checkout for helper comparison')
    helpers = {}
    for name in ['initrd-network.sh', 'get-xda.sh', 'fix-eth-name.sh', 'fix-eth-name.service', 'ttys.sh', 'preseed.cfg']:
        expected = (assets / ('debian.cfg' if name == 'preseed.cfg' else name)).read_bytes()
        actual = modified[name]
        if actual['data'] != expected:
            raise ValueError('retained helper/preseed differs: ' + name)
        helpers[name] = {'sha256': hashlib.sha256(actual['data']).hexdigest(), 'mode': oct(stat.S_IMODE(actual['mode']))}
    marker = json.loads(modified['configs/xui-dd-installation.json']['data'])
    if marker != {k: v for k, v in association.items() if k not in ('root_task_id', 'source_bundle_sha256')}:
        raise ValueError('retained installation marker differs')
    trans = modified['trans.sh']['data']
    trans_diff = ''.join(difflib.unified_diff((assets / 'trans.sh').read_text().splitlines(True), trans.decode().splitlines(True), 'adopted/trans.sh', 'modified-initrd/trans.sh'))
    modules = {name: {'sha256': hashlib.sha256(value['data']).hexdigest(), 'mode': oct(stat.S_IMODE(value['mode']))} for name, value in modified.items() if name.startswith('lib/modules/') and stat.S_ISREG(value['mode'])}
    elf = [name for name, value in modified.items() if value['data'].startswith(b'\x7fELF')]
    rdisc = [name for name in modified if name.endswith('/rdisc6') or name == 'rdisc6']
    report = {'archive': {'path': str(path.resolve()), 'sha256': digest, 'size': len(archive), 'mode': '0600'}, 'association': association, 'manifest': manifest, 'archive_integrity': 'matched', 'raw_members': len(raw), 'modified_members': len(modified), 'helpers': helpers, 'trans_sha256': hashlib.sha256(trans).hexdigest(), 'trans_adopted_transform_diff': trans_diff, 'installation_marker': marker, 'elf_members': elf, 'rdisc6_members': rdisc, 'module_material': modules, 'proof_boundary': 'read-only same-prepare bytes and helper comparison; ELF interpreter/DT_NEEDED closure, selected NIC/disk driver/kernel ABI and network/boot execution require their actual material and independent examination'}
    print(json.dumps(report, indent=2, sort_keys=True))


# Keep the original granted VM entry byte-for-byte below this branch. The local
# reader needs no input/oracle/key/DB/browser, SSH dependency or resource grant.
if len(sys.argv) > 1 and sys.argv[1] == 'artifacts':
    artifacts_main()
    raise SystemExit(0)

import paramiko

REPO = pathlib.Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location('dd_original_controller_proof', REPO / 'tools/verification/controller-recovery.py')
original = importlib.util.module_from_spec(spec)
spec.loader.exec_module(original)
node_spec = importlib.util.spec_from_file_location('dd_original_node_proof', REPO / 'tools/verification/node-recovery.py')
node_original = importlib.util.module_from_spec(node_spec)
node_spec.loader.exec_module(node_original)

# This short executable calls actual internal providers. Its source/binary are
# retained with each run; it is proof material, not another product command.
MANAGEMENT_SOURCE = r'''package main
import (
 "context"; "crypto/sha256"; "encoding/json"; "fmt"; "os"; "path/filepath"; "time"; "errors"
 "github.com/wcyws/xui/internal/controller/app"
 "github.com/wcyws/xui/internal/controller/backup"
 "github.com/wcyws/xui/internal/controller/bootstrap"
 "github.com/wcyws/xui/internal/controller/credentials"
 "github.com/wcyws/xui/internal/controller/dd"
 "github.com/wcyws/xui/internal/controller/nodes"
 "github.com/wcyws/xui/internal/controller/sshtransport"
 storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
 storecore "github.com/wcyws/xui/internal/controller/store/core"
 storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
 storeclients "github.com/wcyws/xui/internal/controller/store/clients"
 storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
 storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
 "github.com/wcyws/xui/internal/controller/tasks"
 "github.com/wcyws/xui/internal/controller/telemetry"
 "github.com/wcyws/xui/internal/controller/traffic"
)
// Preserve the real SSH result privately before ExecutePlan consumes its safe
// receipt. This wrapper never retries and returns the original result/error.
type privateSSHRunner struct {
 bootstrap.CommandRunner
 directory string
 identity map[string]any
 saveErr error
}
func (r *privateSSHRunner) Run(ctx context.Context,nodeID,command string,stdin []byte) (sshtransport.CommandResult,error) {
 started:=time.Now().UTC()
 result,err:=r.CommandRunner.Run(ctx,nodeID,command,stdin)
 record:=map[string]any{"identity":r.identity,"node_id":nodeID,"started_at":started,"finished_at":time.Now().UTC(),"command_sha256":fmt.Sprintf("%x",sha256.Sum256([]byte(command))),"stdin_sha256":fmt.Sprintf("%x",sha256.Sum256(stdin)),"stdout_base64":result.Stdout,"stderr_base64":result.Stderr,"exit_code":result.ExitCode}
 if err!=nil {record["transport_error"]=err.Error()}
 raw,e:=json.Marshal(record)
 if e==nil {e=os.WriteFile(filepath.Join(r.directory,"result.json"),raw,0600)}
 r.saveErr=e
 return result,err
}
func main() {
 if err:=run(); err!=nil { os.Stderr.WriteString(err.Error()+"\n");os.Exit(1) }
}
func run() error {
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 var in struct { Database,KeyFile,NodeID,OperationID,PackagePath,ExpectedPlanID,ReleaseBinding,Mode string; CheckOnly bool; Options bootstrap.Options }
 raw,err:=os.ReadFile(os.Args[1]);if err!=nil{return err};if err=json.Unmarshal(raw,&in);err!=nil{return err}
 if in.Mode=="read" { result,e:=dd.ReadFinalCapture(filepath.Dir(in.Database),in.OperationID);if e!=nil{return e};return json.NewEncoder(os.Stdout).Encode(result) }
 cfg:=app.ControllerConfig{DatabasePath:in.Database,DatabaseBusyTimeout:time.Second,SecretKeyFile:in.KeyFile}
 codec,err:=app.LoadControllerSecretCodec(cfg);if err!=nil{return err}
 db,err:=app.OpenControllerDB(ctx,cfg);if err!=nil{return err};defer db.Close()
 tx:=storecore.NewTransactor(db);nr:=storenodes.NewRepository(db,tx)
 auth:=credentials.NewAuthResolver(storecredentials.NewRepository(db,tx),codec)
 manager:=sshtransport.NewConnectionManager(nr,auth,nodes.NewHostKeyProvider(nr),10*time.Second);defer manager.Close()
 resolver:=bootstrap.NewGitHubResolver()
 if in.Mode=="capture" || in.Mode=="retrieve" {
  clients:=storeclients.NewRepository(db,tx);tr:=storetraffic.NewRepository(db);ledger:=storetraffic.NewContributionRepository(db)
  eligibility:=traffic.NewClientEligibilityService(tr,ledger)
  syncer:=traffic.NewRecordedEligibilitySynchronizer(eligibility,traffic.NewClientNodeReader(clients,ledger),manager,tr)
  poller:=telemetry.NewNodeSnapshotPoller(manager,telemetry.NewNodeSnapshotStore(traffic.NewContributionCoordinator(ledger,syncer)))
  taskStore:=storetasks.NewRepository(db,tx);dispatcher:=tasks.NewDispatcher(tasks.NewTaskRunner(taskStore,tasks.NewHandlerRegistry()))
  recovery:=backup.NewNodeRecoveryService(db,nr,clients,manager,poller,eligibility,tasks.NewTaskCreator(taskStore),taskStore,dispatcher)
  var result dd.FinalCapture
  if in.Mode=="capture" { result,err=dd.CaptureFinalPackage(ctx,in.NodeID,in.OperationID,in.PackagePath,filepath.Dir(in.Database),in.Options,resolver,recovery) } else { result,err=dd.RetrieveFinalPackage(ctx,filepath.Dir(in.Database),in.OperationID,resolver,recovery) }
  if e:=json.NewEncoder(os.Stdout).Encode(result);e!=nil{return e};return err
 }
 var plan bootstrap.Plan
 var packageSHA string
 if in.PackagePath!="" {
  matched,e:=dd.BuildManagementPlan(ctx,in.NodeID,in.Options,in.PackagePath,filepath.Dir(os.Args[2]),resolver);if e!=nil{return e}
  plan=matched.Bootstrap;packageSHA=matched.PackageSHA256
 } else { plan,err=bootstrap.BuildReinstallPlan(ctx,in.NodeID,in.Options,resolver);if err!=nil{return err} }
 if in.ExpectedPlanID!="" && plan.ID!=in.ExpectedPlanID {return errors.New("frozen management plan changed")}
 frozen,err:=json.Marshal(plan);if err!=nil{return err};if err=os.WriteFile(os.Args[2]+".plan.json",frozen,0600);err!=nil{return err}
 var published struct { Tag string `json:"tag"`; SourceCommit string `json:"source_commit"`; MetadataCommit string `json:"metadata_commit"`; ReleaseID int64 `json:"release_id"`; Assets map[string]bootstrap.Asset `json:"assets"` }
 binding,err:=os.ReadFile(in.ReleaseBinding);if err!=nil{return err};if err=json.Unmarshal(binding,&published);err!=nil{return err}
 if plan.Release.Tag!=published.Tag || plan.Release.Commit!=published.SourceCommit || plan.Release.MetadataCommit!=published.MetadataCommit || plan.Release.ID!=published.ReleaseID {return errors.New("resolved release differs from the sealed PM publication")}
 for _,assets:=range []map[string]bootstrap.Asset{plan.Release.CLI,plan.Release.Agent} {
  for _,actual:=range assets {expected,ok:=published.Assets[actual.Name];if !ok || actual!=expected {return errors.New("resolved asset differs from the sealed PM publication")}}
 }
 if in.CheckOnly {return json.NewEncoder(os.Stdout).Encode(map[string]any{"outcome":"planned","plan_id":plan.ID,"package_sha256":packageSHA,"source_commit":plan.Release.Commit,"metadata_commit":plan.Release.MetadataCommit})}
 // Only a newly admitted execution reaches here. A check-only plan creates no
 // raw-output directory; an existing directory is never overwritten/reused.
 privateDirectory:=os.Args[2]+".ssh"
 if err=os.Mkdir(privateDirectory,0700);err!=nil{return err}
 runner:=&privateSSHRunner{CommandRunner:manager,directory:privateDirectory,identity:map[string]any{"operation_id":in.OperationID,"node_id":plan.NodeID,"plan_id":plan.ID,"source_commit":plan.Release.Commit,"metadata_commit":plan.Release.MetadataCommit,"node_release":plan.Release.Tag,"release_id":plan.Release.ID,"package_sha256":packageSHA}}
 service:=bootstrap.NewService(nr,resolver,runner,nil,nil,nil)
 result,err:=service.ExecutePlan(ctx,in.OperationID,plan,func(r bootstrap.Result,_ int) error {
  data,e:=json.Marshal(r);if e!=nil{return e};return os.WriteFile(os.Args[2],data,0600)
 })
 if e:=json.NewEncoder(os.Stdout).Encode(result);e!=nil{return errors.Join(err,runner.saveErr,e)};return errors.Join(err,runner.saveErr)
}
'''


class Proof(original.Proof):
    # The already-reviewed complete-package helper observes one request for
    # up to 3600s and never retries it. Long uploads do not become a new import.
    http = node_original.Proof.http

    def __init__(self, args):
        self.args = args
        self.input_path = pathlib.Path(args.input).resolve()
        self.oracle_path = pathlib.Path(args.oracle).resolve()
        self.f = json.loads(self.input_path.read_text())
        self.oracle = json.loads(self.oracle_path.read_text())
        assert self.f['scenario'] == self.oracle['scenario']
        for field in ['a_quota_bytes', 'b_quota_bytes', 'request_bytes', 'response_bytes']:
            assert self.f[field] == self.oracle[field]
        assert self.f['host'] == '10.1.2.22' and self.f['ssh_port'] == 22
        if args.stage == 'source-ready':
            assert args.resource_grant, 'source-ready requires the current explicit --resource-grant'
        else:
            assert self.f['resource_grant'] == 'dd2185-vm22-writer-grant-v1'
        self.out = pathlib.Path(args.out).resolve()
        self.out.mkdir(mode=0o700, parents=True, exist_ok=False)
        self.executions, self.processes = [], []
        self.record_lock = threading.Lock()
        self.admin = None
        self.remote = self.f['remote_root']
        assert self.remote.startswith('/var/tmp/xui-dd-reinstall/') and '..' not in pathlib.PurePosixPath(self.remote).parts
        self.binary = pathlib.Path(args.binary).resolve()
        self.database = pathlib.Path(args.database).resolve() if args.stage == 'source-ready' and args.database else self.out / 'controller.db'
        if args.stage == 'source-ready':
            assert not self.database.exists(), 'source-ready requires a new database path, never an existing Source'
            self.database.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        self.key = pathlib.Path(self.f['codec_key_file']).resolve()
        self.base = 'http://127.0.0.1:' + str(self.f['http_port'])
        self.save('input.json', self.f)
        self.save('oracle.json', self.oracle)
        self.save('sealed-inputs.json', {'input_sha256': original.sha(self.input_path), 'oracle_sha256': original.sha(self.oracle_path)})
        self.release_path = self.out / 'pm-release-binding.json'
        self.release_path.write_bytes(pathlib.Path(args.release_binding).read_bytes())
        self.release_path.chmod(0o600)
        self.published = json.loads(self.release_path.read_text())
        if args.stage in ('final-freeze', 'source-ready'):
            if args.stage == 'final-freeze':
                assert args.resource_grant == 'dd2185-v13-single-writer-f7912b96'
            # The original literal input/oracle remain sealed. Only the new
            # actual release and this run's operation/location are bound here.
            self.f['bootstrap']['node_release'] = self.published['tag']
            self.remote += '/' + args.stage + '-' + uuid.uuid4().hex
            self.save('actual-run-binding.json', {'resource_grant': args.resource_grant, 'bootstrap': self.f['bootstrap'], 'remote_root': self.remote, 'base_input_sha256': original.sha(self.input_path), 'base_oracle_sha256': original.sha(self.oracle_path)})
        self.known_hosts = self.out / 'admin-known-hosts'
        self.known_hosts.write_bytes(pathlib.Path(args.known_hosts).read_bytes())
        self.known_hosts.chmod(0o600)
        trusted = paramiko.HostKeys(str(self.known_hosts)).lookup(self.f['host'])
        assert trusted, 'the pinned known_hosts does not cover this exact host'
        self.save('runtime-binding-seal.json', {'pm_release_binding_sha256': original.sha(self.release_path), 'known_hosts_sha256': original.sha(self.known_hosts), 'known_hosts_source': str(pathlib.Path(args.known_hosts).resolve()), 'host': self.f['host'], 'trusted_fingerprints': {kind: 'SHA256:' + base64.b64encode(hashlib.sha256(key.asbytes()).digest()).decode().rstrip('=') for kind, key in trusted.items()}})
        self.verify_publication()
        for name in ['dd-reinstall.py', 'controller-recovery.py', 'node-recovery.py']:
            target = self.out / name
            target.write_bytes((REPO / 'tools/verification' / name).read_bytes())
        self.save('source-binding.json', {name: original.sha(self.out / name) for name in ['dd-reinstall.py', 'controller-recovery.py', 'node-recovery.py']})
        self.command(['git', 'rev-parse', 'HEAD', 'HEAD^{tree}'], 'actual-source')
        self.command(['go', 'version', '-m', str(self.binary)], 'actual-controller-build')
        metadata = (self.out / 'actual-controller-build.stdout').read_text()
        controller_commit = next(line.split('vcs.revision=', 1)[1] for line in metadata.splitlines() if '\tvcs.revision=' in line)
        assert '\tvcs.modified=false\n' in metadata
        # This first seam uses the unchanged Controller product tree. Preserve
        # its real build H, including the equivalent pre-merge history.
        diff = ['git', 'diff', '--exit-code', self.published['source_commit'], controller_commit]
        if args.stage == 'final-freeze':
            diff += ['--', 'cmd/xnode', 'cmd/xnode-agent', 'internal/node', 'internal/contracts', 'migrations/node']
        self.command(diff, 'controller-release-source-difference')
        self.command(['git', 'diff', '--name-only', self.published['source_commit'], controller_commit], 'controller-release-all-changed-paths')
        self.save('actual-controller-binding.json', {'binary_sha256': original.sha(self.binary), 'controller_source_commit': controller_commit, 'public_node_source_commit': self.published['source_commit'], 'node_product_tree_difference': 'empty', 'all_changed_paths': (self.out / 'controller-release-all-changed-paths.stdout').read_text().splitlines(), 'modified': False})
        self.node_host = self.f['host']
        self.client_id = uuid.uuid4().hex
        self.client_uuid = str(uuid.uuid4())
        self.inbound_port = self.f['business_port']
        self.client_port = self.f['client_port']
        self.traffic_host, self.marker_port = '127.0.0.1', self.f['marker_port']

    def verify_release(self, release):
        assert release['tag'] == self.published['tag']
        assert release['commit'] == self.published['source_commit']
        assert release['metadata_commit'] == self.published['metadata_commit']
        assert release['id'] == self.published['release_id']
        for architecture in ['amd64', 'arm64']:
            for kind in ['cli', 'agent']:
                actual = release[kind][architecture]
                assert actual == self.published['assets'][actual['name']]

    def verify_publication(self):
        # This is independent, anonymous evidence, before any host operation.
        tag = self.f['bootstrap']['node_release']
        assert self.published['tag'] == tag
        prefix = 'https://github.com/wcyws/xui-releases/releases/download/' + tag + '/'
        request = urllib.request.Request('https://api.github.com/repos/wcyws/xui-releases/releases/tags/' + tag, headers={'Accept': 'application/vnd.github+json', 'X-GitHub-Api-Version': '2022-11-28'})
        with urllib.request.urlopen(request, timeout=30) as response:
            raw = response.read()
        (self.out / 'anonymous-release.json').write_bytes(raw)
        release = json.loads(raw)
        assert not release['draft'] and release['tag_name'] == tag and release['id'] == self.published['release_id']
        assets = {asset['name']: asset for asset in release['assets']}
        assert assets.keys() == self.published['assets'].keys()
        for name, expected in self.published['assets'].items():
            actual = assets[name]
            assert expected == {'id': actual['id'], 'name': name, 'url': actual['browser_download_url'], 'sha256': actual['digest'].removeprefix('sha256:'), 'size': actual['size']}
            assert expected['url'] == prefix + name
        for name in ['manifest.json', 'SHA256SUMS']:
            with urllib.request.urlopen(prefix + name, timeout=30) as response:
                raw = response.read()
            (self.out / ('anonymous-' + name)).write_bytes(raw)
            assert hashlib.sha256(raw).hexdigest() == self.published['assets'][name]['sha256']
            assert len(raw) == self.published['assets'][name]['size']
        manifest = json.loads((self.out / 'anonymous-manifest.json').read_text())
        assert manifest['version'] == tag and manifest['source_commit'] == self.published['source_commit']
        binaries = {asset['name']: asset['sha256'] for asset in manifest['assets']}
        assert len(binaries) == 4
        assert {line.split()[1]: line.split()[0] for line in (self.out / 'anonymous-SHA256SUMS').read_text().splitlines()} == binaries
        for name, digest in binaries.items():
            assert self.published['assets'][name]['sha256'] == digest
        self.save('anonymous-publication-binding.json', {'tag': tag, 'source_commit': self.published['source_commit'], 'metadata_commit': self.published['metadata_commit'], 'release_id': release['id'], 'manifest_sha256': self.published['assets']['manifest.json']['sha256'], 'anonymous': True})

    def connect(self):
        profile = json.loads(pathlib.Path(self.args.node_profile).read_text())
        assert profile['host'] == self.f['host']
        self.admin = paramiko.SSHClient()
        self.admin.load_host_keys(str(self.known_hosts))
        self.admin.set_missing_host_key_policy(paramiko.RejectPolicy())
        self.admin.connect(profile['host'], port=self.f['ssh_port'], username=profile['username'], password=profile['password'], look_for_keys=False, allow_agent=False, timeout=15)
        self.admin.get_transport().set_keepalive(15)
        return profile

    def remote_command(self, command, name, namespace=False, check=True):
        assert not namespace, 'this proof uses host systemd'
        return original.Proof.remote_command(self, command, name, check=check)

    def retire_management(self, name):
        # Every original is moved, never destroyed. The PM's initial root
        # archive precedes the first call; our own complete package and static
        # archive precede the second call. Nothing is stored only on this disk.
        roots = ['/usr/local/bin/xnode', '/usr/local/bin/xnode-agent', '/etc/xui', '/var/lib/xui', '/opt/xui']
        for unit in ['xray.service', 'xnode-agent.service']:
            roots += ['/etc/systemd/system/' + unit, '/etc/systemd/system/' + unit + '.d', '/etc/systemd/system/multi-user.target.wants/' + unit]
        retained = self.remote + '/' + name
        script = 'set -eu\numask 077\nsystemctl stop xnode-agent.service xray.service\n'
        script += "test \"$(systemctl show xnode-agent.service --property=MainPID --value)\" = 0\n"
        script += "test \"$(systemctl show xray.service --property=MainPID --value)\" = 0\n"
        script += 'mkdir -p ' + shlex.quote(retained) + '\n'
        for path in roots:
            destination = retained + path
            script += 'if [ -e ' + shlex.quote(path) + ' ] || [ -L ' + shlex.quote(path) + ' ]; then mkdir -p ' + shlex.quote(str(pathlib.PurePosixPath(destination).parent)) + '; mv -- ' + shlex.quote(path) + ' ' + shlex.quote(destination) + '; fi\n'
        script += 'systemctl daemon-reload\n'
        self.remote_command(script, name + '-retire')
        _, stream, error = self.admin.exec_command('tar -C ' + shlex.quote(retained) + ' -czf - .', timeout=120)
        archive = self.out / (name + '-originals.tar.gz')
        with archive.open('wb') as output:
            while chunk := stream.read(1024 * 1024):
                output.write(chunk)
        archive.chmod(0o600)
        (self.out / (name + '-archive.stderr')).write_bytes(error.read())
        assert stream.channel.recv_exit_status() == 0
        self.save(name + '-originals.json', {'archive': str(archive), 'sha256': original.sha(archive), 'remote_retained': retained, 'old_instances_stopped': True})

    def management(self, name, package=None, check_only=False, expected_plan_id=None):
        operation = uuid.uuid4().hex
        request = self.out / (name + '-input.json')
        self.save(request.name, {'Database': str(self.database), 'KeyFile': str(self.key), 'NodeID': self.node_id, 'OperationID': operation, 'Options': self.f['bootstrap'], 'PackagePath': str(package) if package else '', 'CheckOnly': check_only, 'ExpectedPlanID': expected_plan_id or '', 'ReleaseBinding': str(self.release_path)})
        self.command([str(self.management_binary), str(request), str(self.out / (name + '-receipt.json'))], name)
        result = json.loads((self.out / (name + '.stdout')).read_text())
        plan = json.loads((self.out / (name + '-receipt.json.plan.json')).read_text())
        self.verify_release(plan['Release'])
        assert result['source_commit'] == self.published['source_commit']
        assert result['metadata_commit'] == self.published['metadata_commit']
        assert result['plan_id'] == plan['ID']
        if check_only:
            assert result['outcome'] == 'planned' and result['package_sha256'] == original.sha(package)
            return result
        assert result['outcome'] == self.oracle['management_outcome']
        assert result['node_release'] == self.f['bootstrap']['node_release']
        assert result['release_id'] == self.published['release_id']
        architecture = result['receipt']['arch']
        actual_binaries = {}
        for binary in ['xnode', 'xnode-agent']:
            asset_name = binary + '-' + self.published['tag'] + '-linux-' + architecture
            expected = self.published['assets'][asset_name]
            receipt_asset = result['assets'][binary]
            assert receipt_asset == expected
            local = self.out / (name + '-' + binary)
            with self.admin.open_sftp() as sftp:
                sftp.get('/usr/local/bin/' + binary, str(local))
            local.chmod(0o600)
            assert original.sha(local) == expected['sha256'] and local.stat().st_size == expected['size']
            self.command(['go', 'version', '-m', str(local)], name + '-' + binary + '-metadata')
            metadata = (self.out / (name + '-' + binary + '-metadata.stdout')).read_text()
            assert '\tvcs.revision=' + self.published['source_commit'] + '\n' in metadata
            assert '\tvcs.modified=false\n' in metadata and '\tGOARCH=' + architecture + '\n' in metadata
            actual_binaries[binary] = {'sha256': original.sha(local), 'source_commit': self.published['source_commit'], 'architecture': architecture, 'modified': False}
        self.save(name + '-installed-binding.json', actual_binaries)
        self.save(name + '-safe-binding.json', {'operation_id': operation, 'source_H': result['source_commit'], 'metadata_R': result['metadata_commit'], 'receipt': result})
        if self.args.stage == 'source-ready':
            paths = ['/etc/systemd/system/xnode-agent.service', '/etc/systemd/system/xray.service']
            raw = self.remote_command("stat -c '%a' " + ' '.join(paths), name + '-unit-modes')
            values = raw.splitlines()
            assert len(values) == len(paths)
            modes = dict(zip(paths, [int(value, 8) for value in values]))
        else:
            raw = self.remote_command("python3 - <<'UNIT_READ'\nimport os,json\nprint(json.dumps({p:os.stat(p).st_mode & 0o777 for p in ['/etc/systemd/system/xnode-agent.service','/etc/systemd/system/xray.service']}))\nUNIT_READ", name + '-unit-modes')
            modes = json.loads(raw)
        assert all(mode == self.oracle['unit_mode'] for mode in modes.values())
        self.save(name + '-unit-modes.json', modes)

    def snapshot(self, name):
        raw = self.remote_command('xnode snapshot --json', name)
        return json.loads(raw)['data']

    def marker_request(self, name, allowed=True):
        body = self.out / (name + '.body')
        body.write_bytes(b'Q' * self.f['request_bytes'])
        target = self.out / (name + '.response')
        command = ['curl', '--silent', '--show-error', '--max-time', '5', '--noproxy', '', '--socks5-hostname', '127.0.0.1:' + str(self.client_port), '--data-binary', '@' + str(body), 'http://127.0.0.1:' + str(self.marker_port) + '/' + name, '--output', str(target)]
        result = subprocess.run(command, stdout=open(self.out / (name + '.stdout'), 'wb'), stderr=open(self.out / (name + '.stderr'), 'wb'))
        assert (result.returncode == 0) == allowed
        if allowed:
            assert target.read_bytes() == b'R' * self.f['response_bytes']
        self.record({'name': name, 'curl_exit': result.returncode, 'allowed': allowed})

    def create_business(self, start_traffic=True):
        self.http('POST', '/api/v1/clients', 'create-client', value={'id': self.client_id, 'name': self.f['client_name'], 'email': self.client_id + '@dd.test', 'vless_uuid': self.client_uuid, 'hy2_auth': uuid.uuid4().hex, 'xray_user_stat_identity': self.client_id + '@stats.test'})
        self.http('PATCH', '/api/v1/nodes/' + self.node_id + '/traffic-policy', 'set-A', value={'quota_bytes': self.f['a_quota_bytes'], 'node_usage_mode': 'sum_in_out'})
        self.http('PATCH', '/api/v1/clients/' + self.client_id + '/traffic-policy', 'set-B', value={'quota_bytes': self.f['b_quota_bytes'], 'enabled': True})
        self.http('POST', '/api/v1/clients/' + self.client_id + '/assign', 'assign-client', value={'node_id': self.node_id, 'inbound_ids': ['dd-in'], 'enabled': True})
        draft = {'core': {'core_type': 'xray', 'target_version': self.f['bootstrap']['core']['version'], 'api_address': self.f['bootstrap']['core']['api_address']}, 'inbounds': [{'id': 'dd-in', 'tag': self.f['inbound_tag'], 'protocol': 'vless', 'listen': '0.0.0.0', 'port': self.inbound_port, 'default_outbound_id': 'dd-direct', 'protocol_config': {'decryption': 'none'}, 'transport': {'Kind': 'raw', 'Raw': {}}, 'security': {'Kind': 'none'}}], 'outbounds': [{'id': 'dd-direct', 'tag': self.f['outbound_tag'], 'protocol': 'freedom', 'freedom': {'domain_strategy': 'UseIPv4'}}]}
        draft['outbounds'][0]['freedom']['final_rules'] = [{'action': 'allow', 'network': ['tcp'], 'ip': ['127.0.0.1/32'], 'port': [{'from': self.marker_port, 'to': self.marker_port}]}]
        self.http('PATCH', '/api/v1/nodes/' + self.node_id + '/draft', 'save-Draft', value=draft)
        self.http('POST', '/api/v1/nodes/' + self.node_id + '/draft/compile', 'compile-Draft', value={})
        task = self.http('POST', '/api/v1/nodes/' + self.node_id + '/push', 'Push', value={}, expected=202)
        assert self.task(task, 'Push-result')['status'] == 'succeeded'
        if start_traffic:
            marker = 'from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer\nclass H(BaseHTTPRequestHandler):\n def do_POST(self):\n  self.rfile.read(int(self.headers["Content-Length"]));b=b"R"*' + str(self.f['response_bytes']) + '\n  self.send_response(200);self.send_header("Content-Length",str(len(b)));self.end_headers();self.wfile.write(b)\n def log_message(self,*args):pass\nThreadingHTTPServer(("127.0.0.1",' + str(self.marker_port) + '),H).serve_forever()\n'
            with self.admin.open_sftp() as sftp:
                with sftp.file(self.remote + '/marker.py', 'w') as file:
                    file.write(marker)
            self.remote_command('nohup python3 ' + self.remote + '/marker.py > ' + self.remote + '/marker.stdout 2> ' + self.remote + '/marker.stderr < /dev/null & echo $! > ' + self.remote + '/marker.pid', 'start-marker')
        config = {'log': {'loglevel': 'warning'}, 'inbounds': [{'listen': '127.0.0.1', 'port': self.client_port, 'protocol': 'socks', 'settings': {'auth': 'noauth', 'udp': False}}], 'outbounds': [{'protocol': 'vless', 'settings': {'vnext': [{'address': self.node_host, 'port': self.inbound_port, 'users': [{'id': self.client_uuid, 'encryption': 'none'}]}]}, 'streamSettings': {'network': 'raw', 'security': 'none'}}]}
        self.save('official-client.json', config)
        if start_traffic:
            self.client = self.command([str(pathlib.Path(self.args.core).resolve()), 'run', '-config', str(self.out / 'official-client.json')], 'official-client', background=True)
            original.wait_for(lambda: port_ready(self.client_port), 10, 'official client')

    def prepare_source(self, start_traffic=True):
        profile = self.connect()
        self.remote_command('set -eu\nid\ncat /etc/os-release\nuname -m\ncat /proc/sys/kernel/random/boot_id\nlsblk -b -J\nsystemctl show xnode-agent.service xray.service --property=MainPID --property=ActiveState\n', 'host-before')
        self.controller = self.start_controller('controller-before')
        credential = self.http('POST', '/api/v1/credentials', 'create-credential', value={'name': self.f['credential_name'], 'type': 'password', 'username': profile['username'], 'secret': profile['password']})
        node = self.http('POST', '/api/v1/nodes', 'create-node', value={'alias': self.f['node_alias'], 'host': self.node_host, 'port': self.f['ssh_port'], 'credential': credential['id']})
        self.node_id = node['ID']
        self.save('materialized-input.json', {'node_id': self.node_id, 'client_id': self.client_id, 'client_uuid': self.client_uuid, 'credential_id': credential['id']})
        self.http('POST', '/api/v1/nodes/' + self.node_id + '/test-ssh', 'fresh-SSH')
        self.remote_command('install -d -m 0700 ' + shlex.quote(self.remote), 'own-root')
        self.retire_management('pre-public-management')
        self.management('source-public-management')
        self.create_business(start_traffic=start_traffic)

    def source_ready(self):
        self.prepare_source(start_traffic=False)
        self.stop_controller(self.controller, 'source-ready-controller-drained')
        self.save('controller.config.json', {'database': {'path': str(self.database)}, 'secret_codec': {'key_file': str(self.key)}, 'http': {'enabled': True, 'bind_address': '127.0.0.1', 'port': self.f['http_port']}, 'https': {'enabled': False}})
        self.save('source-ready.json', {
            'passed': True, 'stage': 'source-ready', 'resource_grant': self.args.resource_grant,
            'grant_authority': 'explicit current --resource-grant; input resource_grant is historical provenance only',
            'source': {'database': str(self.database), 'key_file': str(self.key), 'config': str(self.out / 'controller.config.json'), 'base': self.base, 'binary': str(self.binary)},
            'identity': json.loads((self.out / 'materialized-input.json').read_text()),
            'bootstrap': self.f['bootstrap'], 'release_binding': str(self.release_path),
            'Controller_binding': json.loads((self.out / 'actual-controller-binding.json').read_text()),
            'management': json.loads((self.out / 'source-public-management-receipt.json').read_text()),
            'management_plan': str(self.out / 'source-public-management-receipt.json.plan.json'),
            'retained_management': str(self.out / 'pre-public-management-originals.json'),
            'preservation_precondition': 'PM must review and retain the old Source/management originals off-host before invoking the existing retirement; this receipt does not certify that prior archive',
            'official_client_config': str(self.out / 'official-client.json'),
            'marker': {'started': False, 'host': '127.0.0.1', 'port': self.marker_port, 'backend': 'PM may reuse the proven busybox httpd CGI at /cgi-bin/marker; no remote python3 is required by source-ready'},
            'not_performed': ['business marker', 'backup', 'dd-freeze', 'prepare/reboot', 'target retirement', 'Restore'],
            'control': 'normal Controller and SSH close in finally; inspect cleanup.json before starting the next normal Controller/browser',
        })

    def first_seam(self):
        self.prepare_source()
        self.marker_request(self.f['before_marker'])
        time.sleep(1.2)
        probe = self.http('POST', '/api/v1/nodes/' + self.node_id + '/probe', 'book-source', expected=202)
        assert self.task(probe, 'book-source-result')['status'] == 'succeeded'
        request = urllib.request.Request(self.base + '/api/v1/nodes/' + self.node_id + '/backup', data=b'', method='POST')
        with urllib.request.urlopen(request, timeout=3600) as response:
            package = self.out / 'source-package.tar.gz'
            package.write_bytes(response.read())
        package.chmod(0o600)
        with tarfile.open(package) as archive:
            manifest = json.load(archive.extractfile('manifest.json'))
        self.save('source-package.json', {'sha256': original.sha(package), 'manifest': manifest})
        matching = self.management('package-management-plan', package=package, check_only=True)
        if self.args.stage == 'final-freeze':
            self.marker_request(self.f['before_marker'] + '-after-early')
            time.sleep(1.2)
            probe = self.http('POST', '/api/v1/nodes/' + self.node_id + '/probe', 'book-after-early', expected=202)
            assert self.task(probe, 'book-after-early-result')['status'] == 'succeeded'
            self.snapshot('last-readable-before-freeze')
        self.http('PATCH', '/api/v1/clients/' + self.client_id + '/traffic-policy', 'current-B0', value={'quota_bytes': 0, 'enabled': True})
        self.marker_request('denied-before-retirement', allowed=False)
        self.stop_controller(self.controller, 'stop-before-target')
        if self.args.stage == 'final-freeze':
            package = self.final_capture(package)
            matching = self.management('final-package-management-plan', package=package, check_only=True)
        self.retire_management('own-source-retired')
        self.management('target-public-management', package=package, expected_plan_id=matching['plan_id'])
        self.snapshot('clean-target-snapshot')
        self.controller = self.start_controller('controller-target')
        boundary = 'dd-first-seam-' + uuid.uuid4().hex
        prefix = ('--' + boundary + '\r\nContent-Disposition: form-data; name="file"; filename="source.tar.gz"\r\nContent-Type: application/gzip\r\n\r\n').encode() + package.read_bytes() + b'\r\n'
        headers = {'Content-Type': 'multipart/form-data; boundary=' + boundary}
        preview = self.http('POST', '/api/v1/nodes/' + self.node_id + '/restore/preview', 'same-package-preview', data=prefix + ('--' + boundary + '--\r\n').encode(), headers=headers)
        assert preview['compatible'] and preview['package_sha256'] == original.sha(package)
        confirm = ('--' + boundary + '\r\nContent-Disposition: form-data; name="previous_instance_stopped"\r\n\r\ntrue\r\n--' + boundary + '--\r\n').encode()
        accepted = self.http('POST', '/api/v1/nodes/' + self.node_id + '/restore', 'same-package-restore', data=prefix + confirm, headers=headers, expected=202)
        restored = self.task(accepted, 'same-package-restore-result', seconds=180)
        assert restored['status'] == 'succeeded' and restored['payload']['outcome'] == self.oracle['restore_outcome']
        receipt = restored['payload']['installed']
        assert receipt['database_installed'] and receipt['alignment_installed'] and receipt['enforcement_complete']
        self.marker_request('denied-first-business', allowed=False)
        effective = json.loads(self.remote_command('python3 - <<\'NODE_READ\'\nimport json,pathlib,hashlib\np=pathlib.Path("/etc/xui/core/config.json");r=json.loads(p.read_bytes());print(json.dumps({"sha256":hashlib.sha256(p.read_bytes()).hexdigest(),"business_clients":sum(len(i.get("settings",{}).get("clients",[])) for i in r.get("inbounds",[]) if i.get("tag")!="xui-api")}))\nNODE_READ', 'first-business-config'))
        assert effective['business_clients'] == self.oracle['b0_business_clients']
        self.save('first-seam-result.json', {'passed': True, 'node_id': self.node_id, 'source_package_sha256': original.sha(package), 'source_H': json.loads((self.out / 'source-public-management-receipt.json').read_text())['source_commit'], 'target_preview': preview, 'restore_task': restored, 'effective': effective, 'boundary': 'real host systemd/official Core/original providers; no reinstall has run; first-business B0 also depends on reviewed prefilter-before-start production chain'})

    def final_capture(self, early):
        operation = uuid.uuid4().hex
        request = {'Database': str(self.database), 'KeyFile': str(self.key), 'NodeID': self.node_id, 'OperationID': operation, 'Options': self.f['bootstrap'], 'PackagePath': str(early), 'ReleaseBinding': str(self.release_path), 'Mode': 'capture'}
        self.save('final-capture-input.json', request)
        capture_file = self.out / 'node-dd' / operation / 'capture.json'
        process = self.command([str(self.management_binary), str(self.out / 'final-capture-input.json'), str(self.out / 'final-capture-receipt.json')], 'final-capture', background=True)
        # Interrupt the actual Controller-side provider after the real Node has
        # completed freeze, before retrieval settles. There is no mock receipt
        # or extra freeze request. A missed observation never retries capture.
        interrupted = False
        deadline = time.monotonic() + 180
        while process.poll() is None and time.monotonic() < deadline:
            if capture_file.exists():
                state = json.loads(capture_file.read_text())
                if state['receipt'].get('outcome') == 'frozen':
                    process.send_signal(signal.SIGKILL)
                    interrupted = process.wait(timeout=10) == -signal.SIGKILL
                    break
            time.sleep(.001)
        if process.poll() is None:
            raise RuntimeError('original final capture not settled; do not replay')
        assert interrupted, 'original capture retained; no capture retry if interruption was missed'
        self.save('final-capture-interruption.json', {'operation_id': operation, 'pid': process.pid, 'exit': process.returncode, 'signal': 'SIGKILL', 'scope': 'real Controller-side provider process; full normal DD Task interruption still requires production wiring', 'freeze_replayed': False, 'boot_started': False})
        request['Mode'] = 'read'
        self.save('final-capture-read-input.json', request)
        before = original.sha(capture_file)
        for i in range(2):
            self.command([str(self.management_binary), str(self.out / 'final-capture-read-input.json'), str(self.out / 'unused')], 'final-capture-read-' + str(i))
            assert original.sha(capture_file) == before
        request['Mode'] = 'retrieve'
        self.save('final-capture-retrieve-input.json', request)
        self.command([str(self.management_binary), str(self.out / 'final-capture-retrieve-input.json'), str(self.out / 'unused')], 'final-capture-retrieve')
        state = json.loads(capture_file.read_text())
        assert state['operation_id'] == operation and state['node_id'] == self.node_id and state['freeze_attempted']
        receipt = state['receipt']
        assert receipt['operation_id'] == operation and receipt['node_id'] == self.node_id and receipt['source_package_sha256'] == original.sha(early)
        assert receipt['outcome'] == 'frozen' and receipt['phase'] == 'complete'
        assert all(receipt[k] for k in ['certificate_jobs_drained', 'agent_stopped', 'handlers_drained', 'owner_drained', 'database_closed'])
        package = pathlib.Path(state['package_path'])
        assert original.sha(package) == receipt['package_sha256'] == state['management']['package_sha256']
        assert package.stat().st_mode & 0o777 == 0o600
        assert capture_file.parent.stat().st_mode & 0o777 == 0o700
        self.verify_release(state['management']['bootstrap']['Release'])
        summaries = {}
        for name, path in [('early', early), ('final', package)]:
            with tarfile.open(path) as archive:
                manifest = json.load(archive.extractfile('manifest.json'))
                for entry in manifest['entries']:
                    data = archive.extractfile(entry['name']).read()
                    assert hashlib.sha256(data).hexdigest() == entry['sha256'] and len(data) == entry['size']
                dbpath = self.out / (name + '-frozen-node.db')
                dbpath.write_bytes(archive.extractfile('node.db').read())
                dbpath.chmod(0o600)
            connection = sqlite3.connect('file:' + str(dbpath) + '?mode=ro', uri=True)
            try:
                summaries[name] = {'manifest': manifest, 'counters': connection.execute('SELECT * FROM traffic_counters ORDER BY scope_type,scope_id').fetchall(), 'node_a': connection.execute("SELECT key,value FROM node_meta WHERE key IN ('traffic.node_quota','traffic.node_a_cycle') ORDER BY key").fetchall()}
            finally:
                connection.close()
        assert summaries['early']['manifest']['cut_at'] < summaries['final']['manifest']['cut_at']
        early_client = next(row for row in summaries['early']['counters'] if row[:2] == ('client', self.client_id))
        final_client = next(row for row in summaries['final']['counters'] if row[:2] == ('client', self.client_id))
        assert final_client[2] > early_client[2] and final_client[3] > early_client[3]
        assert summaries['early']['node_a'] == summaries['final']['node_a']
        self.save('final-frozen-package.json', {'operation_id': operation, 'early_package_sha256': original.sha(early), 'final_package_sha256': original.sha(package), 'receipt': receipt, 'management_plan_id': state['management']['bootstrap']['ID'], 'actual_facts': summaries, 'os_reinstall_executed': False, 'boundary': 'real final capture/Agent stop/Controller retrieval and same final package; no complete DD claim'})
        return package

    def close(self):
        errors = []
        ssh_closed = self.admin is None
        for name, process, out, err in reversed(self.processes):
            if process.poll() is None:
                try:
                    process.terminate()
                    process.wait(timeout=30)
                except Exception as error:
                    errors.append(str(error))
            if self.args.stage == 'source-ready' and process.poll() != 0:
                errors.append(name + ': exit ' + str(process.poll()))
            out.close()
            err.close()
        if self.admin is not None:
            try:
                if self.args.stage != 'source-ready':
                    self.remote_command('if [ -f ' + self.remote + '/marker.pid ]; then kill "$(cat ' + self.remote + '/marker.pid)"; fi', 'stop-own-marker', check=False)
                self.admin.close()
                ssh_closed = True
            except Exception as error:
                errors.append(str(error))
        assert original.sha(self.input_path) == json.loads((self.out / 'sealed-inputs.json').read_text())['input_sha256']
        assert original.sha(self.oracle_path) == json.loads((self.out / 'sealed-inputs.json').read_text())['oracle_sha256']
        assert original.sha(self.release_path) == json.loads((self.out / 'runtime-binding-seal.json').read_text())['pm_release_binding_sha256']
        assert original.sha(self.known_hosts) == json.loads((self.out / 'runtime-binding-seal.json').read_text())['known_hosts_sha256']
        cleanup = {'errors': errors, 'remote_management': 'left in its actual recorded state; no replay or guessed rollback', 'execution_rights': self.f['owner'] + ' until explicit return to PM'}
        if self.args.stage == 'source-ready':
            cleanup.update({'resource_grant': self.args.resource_grant, 'process_exits': {name: process.poll() for name, process, _, _ in self.processes}, 'SSH_closed': ssh_closed, 'marker_started': False, 'client_started': False, 'execution_rights': 'returned to invoking PM; Node management/business left running' if not errors else 'inspect retained controls/errors before continuing'})
        self.save('cleanup.json', cleanup)
        if errors:
            raise RuntimeError('proof cleanup did not finish; retained original output')


class TargetPreviewProof(Proof):
    """Continue one retained final capture through the original HTTP preview."""

    def __init__(self, args):
        self.args = args
        self.input_path, self.oracle_path = pathlib.Path(args.input).resolve(), pathlib.Path(args.oracle).resolve()
        self.f, self.oracle = json.loads(self.input_path.read_text()), json.loads(self.oracle_path.read_text())
        self.previous = pathlib.Path(args.resume_run).resolve()
        sealed = json.loads((self.previous / 'sealed-inputs.json').read_text())
        assert original.sha(self.input_path) == sealed['input_sha256']
        assert original.sha(self.oracle_path) == sealed['oracle_sha256']
        checkpoint = json.loads((self.previous / 'checkpoint.json').read_text())
        capture_input = json.loads((self.previous / 'final-capture-input.json').read_text())
        self.capture_path = self.previous / 'node-dd' / capture_input['OperationID'] / 'capture.json'
        self.capture = json.loads(self.capture_path.read_text())
        self.package = pathlib.Path(self.capture['package_path'])
        self.node_id, self.client_id = checkpoint['node_id'], checkpoint['client_id']
        assert self.capture['node_id'] == capture_input['NodeID'] == self.node_id
        assert self.capture['operation_id'] == checkpoint['operation_id'] == capture_input['OperationID']
        assert self.capture['receipt']['outcome'] == 'frozen'
        self.package_sha = original.sha(self.package)
        assert self.package_sha == checkpoint['final_package_sha256'] == self.capture['management']['package_sha256'] == self.capture['receipt']['package_sha256']
        self.database, self.key = pathlib.Path(capture_input['Database']), pathlib.Path(capture_input['KeyFile'])
        assert self.database == self.previous / 'controller.db'
        assert self.key == pathlib.Path(self.f['codec_key_file']).resolve()
        self.out = pathlib.Path(args.out).resolve()
        self.out.mkdir(mode=0o700, parents=True, exist_ok=False)
        self.executions, self.processes, self.admin = [], [], None
        self.target_unchanged = None
        self.record_lock = threading.Lock()
        self.binary = pathlib.Path(args.binary).resolve()
        self.base = 'http://127.0.0.1:' + str(self.f['http_port'])
        self.known_hosts, self.release_path = self.out / 'admin-known-hosts', self.out / 'pm-release-binding.json'
        self.known_hosts.write_bytes(pathlib.Path(args.known_hosts).read_bytes())
        self.release_path.write_bytes(pathlib.Path(args.release_binding).read_bytes())
        self.known_hosts.chmod(0o600); self.release_path.chmod(0o600)
        self.published = json.loads(self.release_path.read_text())
        self.verify_release(self.capture['management']['bootstrap']['Release'])
        assert self.published['source_commit'] == checkpoint['source_H'] and self.published['metadata_commit'] == checkpoint['metadata_R']
        # Actual run options are separate from the unchanged literal inputs.
        self.f = {**self.f, 'bootstrap': capture_input['Options']}
        self.verify_publication()
        self.command(['go', 'version', '-m', str(self.binary)], 'actual-controller-build')
        metadata = (self.out / 'actual-controller-build.stdout').read_text()
        commit = next(line.split('vcs.revision=', 1)[1] for line in metadata.splitlines() if '\tvcs.revision=' in line)
        assert '\tvcs.modified=false\n' in metadata
        self.command(['git', 'diff', '--exit-code', commit, 'HEAD', '--', 'cmd', 'internal', 'migrations', 'web', 'go.mod', 'go.sum'], 'controller-current-product-difference')
        self.command(['git', 'diff', '--exit-code', self.published['source_commit'], 'HEAD', '--', 'cmd/xnode', 'cmd/xnode-agent', 'internal/node', 'internal/contracts', 'migrations/node'], 'node-release-product-difference')
        self.sealed = {str(p): original.sha(p) for p in [self.input_path, self.oracle_path, self.capture_path, self.package, self.key, self.known_hosts, self.release_path]}
        self.save('actual-run-binding.json', {'at': original.stamp(), 'resource_grant': args.resource_grant, 'original_run': str(self.previous), 'node_id': self.node_id, 'client_id': self.client_id, 'freeze_id': self.capture['operation_id'], 'package_path': str(self.package), 'package_sha256': self.package_sha, 'management_plan_id': self.capture['management']['bootstrap']['ID'], 'source_H': checkpoint['source_H'], 'metadata_R': checkpoint['metadata_R'], 'controller_source': commit, 'controller_sha256': original.sha(self.binary), 'sealed_files': self.sealed, 'proof_source_sha256': original.sha(pathlib.Path(__file__)), 'restore_admitted': False})
        for name in ['dd-reinstall.py', 'controller-recovery.py', 'node-recovery.py']:
            path = self.out / name
            path.write_bytes((REPO / 'tools/verification' / name).read_bytes())
            path.chmod(0o600)

    def central_state(self, name):
        authority = ['nodes', 'node_ssh_host_keys', 'clients', 'node_client_bindings', 'client_quota_policies', 'client_traffic_usage', 'client_contribution_watermarks', 'client_contribution_history', 'client_cycle_state', 'node_quota_policies', 'node_drafts', 'node_revisions', 'tasks']
        observation = ['node_observations', 'node_snapshots', 'node_traffic_history', 'node_proxy_probes']
        with sqlite3.connect('file:' + str(self.database) + '?mode=ro', uri=True) as db:
            db.execute('BEGIN')
            result = {'authority': {}, 'background_observation': {}}
            for category, tables in [('authority', authority), ('background_observation', observation)]:
                for table in tables:
                    rows = db.execute('SELECT * FROM "' + table + '"').fetchall()
                    encoded = sorted(json.dumps(row, default=lambda x: {'base64': base64.b64encode(x).decode()}, separators=(',', ':')) for row in rows)
                    result[category][table] = {'rows': len(rows), 'sha256': hashlib.sha256('\n'.join(encoded).encode()).hexdigest()}
            node = db.execute('SELECT host,ssh_port,credential_id FROM nodes WHERE id=?', (self.node_id,)).fetchone()
            assert node[:2] == (self.f['host'], self.f['ssh_port'])
            trust = db.execute('SELECT fingerprint,endpoint,confirmed,trust_version,algorithm FROM node_ssh_host_keys WHERE node_id=?', (self.node_id,)).fetchone()
            assert trust and trust[2] == 1
            assert node[2] == json.loads((self.previous / 'materialized-input.json').read_text())['credential_id']
            keys = paramiko.HostKeys(str(self.known_hosts)).lookup(node[0])
            # Admin SSH and the shared manager can pin different server key
            # algorithms. Each connection verifies its own original trust.
            result['admin_known_hosts'] = {algorithm: 'SHA256:' + base64.b64encode(hashlib.sha256(key.asbytes()).digest()).decode().rstrip('=') for algorithm, key in keys.items()}
            result['node'] = node
            result['trust'] = dict(zip(['fingerprint', 'endpoint', 'confirmed', 'trust_version', 'algorithm'], trust))
            result['current_B'] = db.execute('SELECT quota_bytes,enabled,expires_at FROM client_quota_policies WHERE client_id=?', (self.client_id,)).fetchone()
        self.save(name + '.json', result)
        return result

    def target_state(self, name):
        paths = [e['path'] for e in self.capture['management']['manifest']['entries']]
        paths += ['/var/lib/xui/bootstrap-input.json', '/var/lib/xui/state.db-wal', '/var/lib/xui/state.db-shm', '/var/lib/xui/state.db-journal']
        script = 'import json,pathlib,hashlib,subprocess,sqlite3\npaths=' + repr(sorted(set(paths))) + '\n'
        script += '''result={"boot":pathlib.Path("/proc/sys/kernel/random/boot_id").read_text().strip(),"files":{}}
for name in paths:
 p=pathlib.Path(name);result["files"][name]={"sha256":hashlib.sha256(p.read_bytes()).hexdigest(),"mode":p.stat().st_mode & 0o777,"size":p.stat().st_size} if p.is_file() else None
result["services"]={}
for unit in ["xray.service","xnode-agent.service"]:
 result["services"][unit]=dict(line.split("=",1) for line in subprocess.check_output(["systemctl","show",unit,"--property=MainPID,ActiveState,NRestarts,FragmentPath,DropInPaths"],text=True).splitlines())
result["request_staging"]=sorted(str(p) for pattern in [".node-upload-*",".node-preview-*"] for p in pathlib.Path("/var/lib/xui").glob(pattern))
db=sqlite3.connect("file:/var/lib/xui/state.db?mode=ro&immutable=1",uri=True)
result["management_database"]={"node_id":db.execute("SELECT value FROM node_meta WHERE key='node.id'").fetchone()[0],"rows":{table:db.execute("SELECT COUNT(*) FROM "+table).fetchone()[0] for table in ["running_config","current_traffic_policy","traffic_counters"]}}
result["management_database"]["counters"]=db.execute("SELECT scope_type,scope_id,uplink_total,downlink_total,cycle_usage,last_raw_uplink,last_raw_downlink,xray_boot_id FROM traffic_counters ORDER BY scope_type,scope_id").fetchall()
db.close()
print(json.dumps(result))
'''
        return json.loads(self.remote_command('python3 -c ' + shlex.quote(script), name))

    def target_preview(self):
        lease_path = pathlib.Path('/work/xui/.worktrees/pm14-dd-reinstall-2184/.local/dd-reinstall/resource-lease.json')
        lease = json.loads(lease_path.read_text())
        assert lease['grant_instruction'] == self.args.resource_grant == lease['preview_grant']['id']
        assert lease['writer'] == self.f['owner'] + ' thread' + os.environ['CODEX_THREAD_ID']
        assert lease['current_worker']['thread_id'] == os.environ['CODEX_THREAD_ID']
        assert lease['preview_grant']['node_id'] == self.node_id and lease['preview_grant']['package_sha256'] == self.package_sha
        self.save('grant.json', lease)
        assert not port_ready(self.f['http_port']), 'original Controller port is already owned'
        self.connect()
        self.before_target = self.target_state('target-before')
        previous = json.loads((self.previous.parent / 'worker-successor-2489' / 'isolated-probe-checkpoint.json').read_text())['original']
        assert self.before_target['boot'] == previous['boot']
        assert self.before_target['services']['xray.service']['MainPID'] == previous['core_pid']
        assert self.before_target['services']['xray.service']['NRestarts'] == previous['core_restarts']
        assert self.before_target['services']['xnode-agent.service']['MainPID'] == previous['agent_pid']
        assert self.before_target['files']['/var/lib/xui/bootstrap-input.json']['sha256'] == previous['owner_sha256']
        management = self.before_target['management_database']
        assert management['node_id'] == self.node_id
        assert management['rows']['running_config'] == management['rows']['current_traffic_policy'] == 0
        before = self.central_state('central-before-controller')
        self.controller = self.start_controller('controller-preview')
        ready = self.central_state('central-before-preview')
        boundary = 'dd-retained-preview-' + uuid.uuid4().hex
        body = ('--' + boundary + '\r\nContent-Disposition: form-data; name="file"; filename="original-final.tar.gz"\r\nContent-Type: application/gzip\r\n\r\n').encode() + self.package.read_bytes() + ('\r\n--' + boundary + '--\r\n').encode()
        self.save('preview-attempt.json', {'at': original.stamp(), 'method': 'POST', 'path': '/api/v1/nodes/' + self.node_id + '/restore/preview', 'body_sha256': hashlib.sha256(body).hexdigest(), 'body_size': len(body), 'package_sha256': self.package_sha, 'requests': 1, 'replay_permitted': False})
        preview = self.http('POST', '/api/v1/nodes/' + self.node_id + '/restore/preview', 'target-preview', data=body, headers={'Content-Type': 'multipart/form-data; boundary=' + boundary})
        after = self.central_state('central-after-preview')
        assert before['authority'] == ready['authority'] == after['authority'], 'central authority or Task changed; inspect originals'
        assert preview['compatible'] and preview['target_node_id'] == self.node_id and preview['package_sha256'] == self.package_sha
        assert preview['members_verified'] == len(self.capture['management']['manifest']['members'])
        self.save('preview-result.json', {'at': original.stamp(), 'preview': preview, 'current_B': after['current_B'], 'authority_and_tasks_unchanged': True, 'background_observation': {'startup': {k: [before['background_observation'][k], ready['background_observation'][k]] for k in before['background_observation'] if before['background_observation'][k] != ready['background_observation'][k]}, 'request_window': {k: [ready['background_observation'][k], after['background_observation'][k]] for k in ready['background_observation'] if ready['background_observation'][k] != after['background_observation'][k]}}, 'bootstrap_history': 'original core-start unknown remains', 'restore_admitted': False, 'restore_or_reinstall_executed': False})

    def close(self):
        errors = []
        for name, process, out, err in reversed(self.processes):
            try:
                if process.poll() is None:
                    self.stop_controller(process, 'stop-' + name)
            except Exception as error:
                errors.append(str(error))
            finally:
                out.close(); err.close()
        if self.processes:
            try:
                self.central_state('central-after-controller')
            except Exception as error:
                errors.append(str(error))
        if self.admin is not None:
            try:
                after = self.target_state('target-after')
                assert after == self.before_target, 'original target state or request staging changed'
                self.target_unchanged = True
            except Exception as error:
                errors.append(str(error))
            finally:
                self.admin.close()
        for name, digest in self.sealed.items():
            if original.sha(pathlib.Path(name)) != digest:
                errors.append('sealed file changed: ' + name)
        if port_ready(self.f['http_port']):
            errors.append('Controller port is still listening')
        self.save('cleanup.json', {'errors': errors, 'Controller_exits': {name: process.poll() for name, process, _, _ in self.processes}, 'SSH_closed': True, 'original_target_unchanged': self.target_unchanged, 'writer_returned_to': 'PM14-2184' if not errors else None, 'inflight_requests': [] if not errors else 'inspect original attempt', 'retained_originals': True, 'grant': self.args.resource_grant})
        if errors:
            raise RuntimeError('preview cleanup incomplete; retained original request and evidence')


class FirstRestoreProof(TargetPreviewProof):
    """One original restore admission, followed by its B0/accounting evidence."""

    def prepare_local(self):
        self.restore_id, self.marker_pid = None, None
        self.remote = self.f['remote_root'] + '/first-restore-01'
        self.client_port = self.f['client_port']
        self.marker_port = self.f['marker_port']
        self.save('official-client.json', json.loads((self.previous / 'official-client.json').read_text()))
        source = self.out / 'pure-f11.go'
        source.write_text(node_original.F11_SOURCE)
        self.command(['go', 'build', '-mod=readonly', '-o', str(self.out / 'pure-f11'), str(source)], 'build-original-pure-F11')
        self.command([str(pathlib.Path(self.args.core).resolve()), 'version'], 'official-client-version')
        center = self.central_state('central-local-preparation')
        ledger = self.ledger()
        frozen = json.loads((self.previous / 'checkpoint.json').read_text())
        self.package_totals = frozen['final_directional_totals']
        watermark = next(w for w in ledger['watermarks'] if w[0] == self.node_id)
        missing = [max(self.package_totals[i] - watermark[i + 1], 0) for i in range(2)]
        for name, script in [('b0-marker.py', self.b0_fixture_source()), ('restored-facts-template.py', self.restored_facts_source())]:
            compile(script, name, 'exec')
            (self.out / name).write_text(script)
        self.save('restore-local-plan.json', {'node_id': self.node_id, 'package_sha256': self.package_sha, 'database': str(self.database), 'original_ledger': ledger, 'package_client_totals': self.package_totals, 'proven_missing_contribution': missing, 'current_B': center['current_B'], 'request': 'one POST /api/v1/nodes/{id}/restore; multipart file and previous_instance_stopped=true; no independent preview', 'unknown': 'retain original request/Task; original state GET only, never another POST or import', 'ports': {'Controller': self.f['http_port'], 'official_client': self.client_port, 'remote_loopback_marker': self.f['marker_port']}, 'remote_fixture': self.remote, 'fixture_scope': 'one loopback HTTP control and one B0 denied request; no quota edit or allowed-business matrix', 'duplicate': 'original pure F11 consumes one real restored Node snapshot twice; second Updates must be empty', 'pure_F11_source_sha256': original.sha(source), 'pure_F11_binary_sha256': original.sha(self.out / 'pure-f11'), 'client_config_sha256': original.sha(self.out / 'official-client.json'), 'client_binary_sha256': original.sha(pathlib.Path(self.args.core).resolve()), 'VM_execution_granted': False})

    def b0_fixture_source(self):
        # Reuse the original proof's HTTP marker behavior. Bind before forking,
        # so the returned child PID already owns this exact loopback listener.
        source = 'from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer\nimport os,json,pathlib\n'
        source += 'class H(BaseHTTPRequestHandler):\n def do_POST(self):\n  self.rfile.read(int(self.headers["Content-Length"]));b=b"R"*' + str(self.f['response_bytes']) + '\n  self.send_response(200);self.send_header("Content-Length",str(len(b)));self.end_headers();self.wfile.write(b)\n def log_message(self,*args):pass\n'
        source += 'server=ThreadingHTTPServer(("127.0.0.1",' + str(self.f['marker_port']) + '),H)\npid=os.fork()\nif pid:\n pathlib.Path(' + repr(self.remote + '/marker.pid') + ').write_text(str(pid));print(json.dumps({"pid":pid}));server.server_close()\nelse:\n os.setsid()\n for fd in [0,1,2]:\n  handle=os.open(os.devnull,os.O_RDWR);os.dup2(handle,fd);os.close(handle)\n server.serve_forever()\n'
        return source

    def start_b0_fixture(self):
        source = (self.out / 'b0-marker.py').read_text()
        self.remote_command('umask 077\nmkdir -m 0700 ' + shlex.quote(self.remote), 'own-b0-fixture')
        with self.admin.open_sftp() as sftp:
            with sftp.file(self.remote + '/marker.py', 'w') as target:
                target.write(source)
            sftp.chmod(self.remote + '/marker.py', 0o600)
        self.marker_pid = json.loads(self.remote_command('python3 ' + shlex.quote(self.remote + '/marker.py'), 'start-b0-fixture'))['pid']
        control = 'import urllib.request,json\nr=urllib.request.urlopen(urllib.request.Request("http://127.0.0.1:' + str(self.f['marker_port']) + '/direct-control",data=b"Q"*' + str(self.f['request_bytes']) + '),timeout=5);b=r.read();assert r.status==200 and b==b"R"*' + str(self.f['response_bytes']) + ';print(json.dumps({"status":r.status,"response_bytes":len(b),"scope":"fixture control, outside proxy business"}))'
        self.remote_command('python3 -c ' + shlex.quote(control), 'b0-fixture-control')

    def restored_facts_source(self):
        layout = self.capture['management']['manifest']['layout']
        retained = layout['state_db_path'] + '.recovery/' + self.restore_id if self.restore_id else None
        paths = [e['path'] for e in self.capture['management']['manifest']['entries']]
        paths += ['/var/lib/xui/bootstrap-input.json']
        if retained:
            paths += [retained + '/previous.db' + suffix for suffix in ['', '-wal', '-shm']]
        script = 'import pathlib,hashlib,json,subprocess\npaths=' + repr(sorted(set(paths))) + '\n'
        script += 'r={"files":{},"services":{},"boot":pathlib.Path("/proc/sys/kernel/random/boot_id").read_text().strip(),"xnode_cli_processes":[]}\n'
        script += 'for n in paths:\n p=pathlib.Path(n);r["files"][n]={"sha256":hashlib.sha256(p.read_bytes()).hexdigest(),"size":p.stat().st_size,"mode":p.stat().st_mode&0o777} if p.is_file() else None\n'
        script += 'for u in ["xray.service","xnode-agent.service"]:\n r["services"][u]=dict(x.split("=",1) for x in subprocess.check_output(["systemctl","show",u,"--property=MainPID,ActiveState,NRestarts"],text=True).splitlines())\n'
        script += 'for p in pathlib.Path("/proc").iterdir():\n if p.name.isdigit():\n  try:\n   if (p/"comm").read_text().strip()=="xnode":r["xnode_cli_processes"].append(int(p.name))\n  except FileNotFoundError:pass\n'
        script += 'r["fixture_listener"]=subprocess.check_output(["ss","-H","-ltn","sport = :' + str(self.f['marker_port']) + '"],text=True)\n'
        script += 'p=pathlib.Path(' + repr(layout['core']['ConfigPath']) + ');c=json.loads(p.read_bytes());r["business_clients"]=sum(len(i.get("settings",{}).get("clients",[])) for i in c.get("inbounds",[]) if i.get("tag")!="xui-api")\nprint(json.dumps(r))\n'
        return script

    def restored_facts(self, name):
        script = self.restored_facts_source()
        compile(script, name + '.py', 'exec')
        (self.out / (name + '.py')).write_text(script)
        return json.loads(self.remote_command('python3 -c ' + shlex.quote(script), name))

    def first_restore(self):
        lease = json.loads(pathlib.Path('/work/xui/.worktrees/pm14-dd-reinstall-2184/.local/dd-reinstall/resource-lease.json').read_text())
        assert lease['grant_instruction'] == self.args.resource_grant
        assert lease['writer'] == self.f['owner'] + ' thread' + os.environ['CODEX_THREAD_ID']
        assert lease['current_worker']['thread_id'] == os.environ['CODEX_THREAD_ID']
        self.save('grant.json', lease)
        assert not port_ready(self.f['http_port']) and not port_ready(self.client_port)
        self.connect()
        self.before_target = self.target_state('target-before')
        before = self.central_state('central-before-restore')
        assert before['current_B'][0] == 0
        before_ledger = self.ledger()
        self.save('ledger-before-restore.json', before_ledger)
        self.controller = self.start_controller('controller-first-restore')
        boundary = 'dd-original-restore-' + uuid.uuid4().hex
        body = ('--' + boundary + '\r\nContent-Disposition: form-data; name="file"; filename="original-final.tar.gz"\r\nContent-Type: application/gzip\r\n\r\n').encode() + self.package.read_bytes()
        body += ('\r\n--' + boundary + '\r\nContent-Disposition: form-data; name="previous_instance_stopped"\r\n\r\ntrue\r\n--' + boundary + '--\r\n').encode()
        self.save('restore-attempt.json', {'at': original.stamp(), 'path': '/api/v1/nodes/' + self.node_id + '/restore', 'body_sha256': hashlib.sha256(body).hexdigest(), 'package_sha256': self.package_sha, 'POSTs': 1, 'replay_permitted': False})
        accepted = self.http('POST', '/api/v1/nodes/' + self.node_id + '/restore', 'restore-accepted', data=body, headers={'Content-Type': 'multipart/form-data; boundary=' + boundary}, expected=202)
        self.restore_id = accepted['id']
        self.save('restore-admission.json', accepted)
        result = self.task(accepted, 'original-restore-Task', seconds=180)
        self.save('original-restore-result.json', result)
        receipt = self.http('GET', '/api/v1/nodes/' + self.node_id + '/restore/' + self.restore_id + '/state', 'original-restore-state')
        assert receipt['restore_id'] == self.restore_id and receipt['node_id'] == self.node_id and receipt['package_sha256'] == self.package_sha
        if result['status'] != 'succeeded' or result['payload']['outcome'] != self.oracle['restore_outcome']:
            self.save('first-restore-result.json', {'Task': result, 'original_receipt': receipt, 'B0_and_accounting_checks': 'not run after non-complete result; no replay'})
            return
        assert all(receipt[k] for k in ['database_installed', 'alignment_installed', 'enforcement_complete', 'agent_stopped', 'handlers_drained', 'owner_drained', 'database_closed'])
        first = self.restored_facts('first-business-facts')
        assert first['boot'] == self.before_target['boot']
        assert int(first['services']['xray.service']['MainPID']) > 0
        assert first['services']['xnode-agent.service']['MainPID'] == str(receipt['agent_pid_after'])
        assert first['business_clients'] == self.oracle['b0_business_clients']
        self.start_b0_fixture()
        self.command([str(pathlib.Path(self.args.core).resolve()), 'run', '-config', str(self.out / 'official-client.json')], 'official-client-B0', background=True)
        original.wait_for(lambda: port_ready(self.client_port), 10, 'original official client')
        self.marker_request('denied-first-business', allowed=False)
        wire = self.snapshot('restored-snapshot')
        assert wire['traffic']['error'] is None and wire['traffic']['value']['node_id'] == self.node_id
        basis = wire['traffic']['value']['recovery']
        assert basis['restore_id'] == self.restore_id and basis['package_sha256'] == self.package_sha
        node_original.Proof.pure_f11(self, self.database, 'restored-snapshot', 'book-real-restored-snapshot')
        booked = self.ledger()
        duplicate = node_original.Proof.pure_f11(self, self.database, 'restored-snapshot', 'duplicate-same-real-snapshot')
        assert not duplicate['ingest']['Updates'] and self.ledger() == booked
        observed = next(c for c in wire['traffic']['value']['clients'] if c['scope_id'] == self.client_id)
        coordinate = next(c for c in basis['clients'] if c['client_id'] == self.client_id)
        watermark = next(w for w in before_ledger['watermarks'] if w[0] == self.node_id)
        effective = [observed['uplink_total'] + coordinate['booked_uplink'] - coordinate['start_uplink'], observed['downlink_total'] + coordinate['booked_downlink'] - coordinate['start_downlink']]
        expected = [max(effective[i] - watermark[i + 1], 0) for i in range(2)]
        assert [booked['usage'][i] - before_ledger['usage'][i] for i in range(2)] == expected
        assert [booked['usage'][i + 2] - before_ledger['usage'][i + 2] for i in range(2)] == expected
        with sqlite3.connect('file:' + str(self.database) + '?mode=ro', uri=True) as db:
            history = db.execute('SELECT SUM(uplink_delta),SUM(downlink_delta) FROM client_contribution_history WHERE client_id=?', (self.client_id,)).fetchone()
        assert tuple(history) == tuple(booked['usage'][:2])
        updates = [u for ingest in result['payload']['contributions'] for u in (ingest['Updates'] or []) if u['ClientID'] == self.client_id]
        missing = [max(self.package_totals[i] - watermark[i + 1], 0) for i in range(2)]
        assert [sum(u[k] for u in updates) for k in ['UplinkDelta', 'DownlinkDelta']] == missing
        after = self.central_state('central-after-restore')
        changed = {'tasks', 'client_traffic_usage', 'client_contribution_history', 'client_contribution_watermarks'}
        assert all(after['authority'][k] == v for k, v in before['authority'].items() if k not in changed)
        assert after['authority']['tasks']['rows'] == before['authority']['tasks']['rows'] + 1
        assert after['current_B'][0] == 0
        self.save('first-restore-result.json', {'Task': result, 'original_receipt': receipt, 'first_business': first, 'ledger_before': before_ledger, 'ledger_after': booked, 'package_client_totals': self.package_totals, 'proven_missing_booked': missing, 'actual_new_after_package': [observed['uplink_total'] - self.package_totals[0], observed['downlink_total'] - self.package_totals[1]], 'effective': effective, 'total_booked_delta': expected, 'history_sums': history, 'same_snapshot_duplicate_updates': [], 'central_saved_state_unchanged': True, 'bootstrap_history': 'original unknown remains; no Bootstrap replay', 'OS_reinstalled': False})

    def close(self):
        errors = []
        for name, process, out, err in reversed(self.processes):
            try:
                if process.poll() is None:
                    self.stop_controller(process, 'stop-' + name)
            except Exception as error:
                errors.append(str(error))
            finally:
                out.close(); err.close()
        if self.admin is not None:
            try:
                if self.marker_pid is not None:
                    script = 'import os,pathlib,signal,time\npid=' + str(self.marker_pid) + '\np=pathlib.Path("/proc")/str(pid)\nassert ' + repr(self.remote + '/marker.py') + ' in (p/"cmdline").read_bytes().decode()\nos.kill(pid,signal.SIGTERM)\nfor i in range(50):\n if not p.exists() or (p/"stat").read_text().split(") ",1)[1].startswith("Z"):break\n time.sleep(.02)\nelse:raise RuntimeError("own marker still active")\n'
                    self.remote_command('python3 -c ' + shlex.quote(script), 'stop-own-B0-fixture')
                after = self.restored_facts('target-after')
                if after['xnode_cli_processes'] or after['fixture_listener']:
                    errors.append('original CLI or own fixture not drained')
            except Exception as error:
                errors.append(str(error))
            finally:
                self.admin.close()
        if self.processes:
            self.central_state('central-after-controller')
        for name, digest in self.sealed.items():
            if original.sha(pathlib.Path(name)) != digest:
                errors.append('original seal changed: ' + name)
        if port_ready(self.f['http_port']) or port_ready(self.client_port):
            errors.append('own local listener remains')
        self.save('cleanup.json', {'errors': errors, 'Controller_and_client_exits': {n: p.poll() for n, p, _, _ in self.processes}, 'SSH_closed': True, 'writer_returned_to': 'PM14-2184' if not errors else None, 'inflight_requests': [] if not errors else 'inspect original restore admission', 'restore_id': self.restore_id, 'retained_originals': True, 'grant': self.args.resource_grant, 'Node_services': 'left in actual recorded restore state; no manual start/stop or guessed rollback'})
        if errors:
            raise RuntimeError('restore proof cleanup incomplete; original operation retained')


def port_ready(port):
    try:
        with socket.create_connection(('127.0.0.1', port), .1):
            return True
    except OSError:
        return False


def main():
    parser = argparse.ArgumentParser()
    for name in ['input', 'oracle', 'out', 'binary', 'node-profile']:
        parser.add_argument('--' + name, required=True)
    parser.add_argument('--core', help='official local client binary; required except for source-ready, which starts no traffic')
    parser.add_argument('--database', help='source-ready only: explicit new Source DB path; must not already exist')
    parser.add_argument('--release-binding', required=True, help='read-only actual PM publication: tag/source_commit/metadata_commit/release_id and six exact Asset records keyed by name')
    parser.add_argument('--known-hosts', default='/work/xui/.worktrees/pm14-dd-reinstall-2184/.local/dd-reinstall/vm22-known-hosts')
    parser.add_argument('--stage', choices=['first-seam', 'final-freeze', 'target-preview', 'first-restore', 'source-ready'], default='first-seam')
    parser.add_argument('--prepare-only', action='store_true', help='first-restore local binding/build/ledger only; no Controller or SSH')
    parser.add_argument('--resume-run', help='original retained final-freeze run; target-preview never creates a source')
    parser.add_argument('--resource-grant', help='actual current single-writer instruction; original sealed input is not edited')
    args = parser.parse_args()
    if args.stage != 'source-ready' and not args.core:
        parser.error('--core is required except for --stage source-ready')
    if args.database and args.stage != 'source-ready':
        parser.error('--database applies only to --stage source-ready')
    if args.stage == 'source-ready':
        if not args.resource_grant:
            parser.error('source-ready requires the current explicit --resource-grant')
        os.umask(0o077)
    if args.prepare_only and args.stage != 'first-restore':
        parser.error('--prepare-only applies only to --stage first-restore')
    if args.stage == 'first-restore':
        if not args.resume_run or (not args.prepare_only and not args.resource_grant):
            parser.error('first-restore requires --resume-run and an execution grant unless --prepare-only')
        os.umask(0o077)
        proof = FirstRestoreProof(args)
        proof.prepare_local()
        if args.prepare_only:
            return
        try:
            proof.first_restore()
        except BaseException as error:
            proof.save('failure.json', {'type': type(error).__name__, 'message': str(error), 'traceback': traceback.format_exc()})
            raise
        finally:
            proof.close()
        return
    if args.stage == 'target-preview':
        if not args.resume_run or not args.resource_grant:
            parser.error('target-preview requires --resume-run and the current --resource-grant')
        os.umask(0o077)
        proof = TargetPreviewProof(args)
        try:
            proof.target_preview()
        except BaseException as error:
            proof.save('failure.json', {'type': type(error).__name__, 'message': str(error), 'traceback': traceback.format_exc()})
            raise
        finally:
            proof.close()
        return
    proof = Proof(args)
    source = proof.out / 'management-provider.go'
    source.write_text(MANAGEMENT_SOURCE)
    proof.management_binary = proof.out / 'management-provider'
    proof.command(['go', 'build', '-o', str(proof.management_binary), str(source)], 'build-management-provider')
    try:
        if args.stage == 'source-ready':
            proof.source_ready()
        else:
            proof.first_seam()
    except BaseException as error:
        proof.save('failure.json', {'type': type(error).__name__, 'message': str(error), 'traceback': traceback.format_exc()})
        raise
    finally:
        proof.close()


if __name__ == '__main__':
    main()
