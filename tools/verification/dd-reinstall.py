#!/usr/bin/env python3
"""DD's first real seam on the assigned host; external input/oracle are read-only.

Uses the original Controller proof's HTTP, Task and process helpers and the
production Bootstrap/Node recovery providers. No service shim, second VM,
private binary upload, installer or DD UI is introduced by this first stage.
"""
import argparse
import base64
import hashlib
import importlib.util
import json
import pathlib
import shlex
import socket
import subprocess
import tarfile
import threading
import time
import traceback
import urllib.request
import uuid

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
 "context"; "encoding/json"; "os"; "path/filepath"; "time"; "errors"
 "github.com/wcyws/xui/internal/controller/app"
 "github.com/wcyws/xui/internal/controller/bootstrap"
 "github.com/wcyws/xui/internal/controller/credentials"
 "github.com/wcyws/xui/internal/controller/dd"
 "github.com/wcyws/xui/internal/controller/nodes"
 "github.com/wcyws/xui/internal/controller/sshtransport"
 storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
 storecore "github.com/wcyws/xui/internal/controller/store/core"
 storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)
func main() {
 if err:=run(); err!=nil { os.Stderr.WriteString(err.Error()+"\n");os.Exit(1) }
}
func run() error {
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 var in struct { Database,KeyFile,NodeID,OperationID,PackagePath,ExpectedPlanID string; CheckOnly bool; Options bootstrap.Options }
 raw,err:=os.ReadFile(os.Args[1]);if err!=nil{return err};if err=json.Unmarshal(raw,&in);err!=nil{return err}
 cfg:=app.ControllerConfig{DatabasePath:in.Database,DatabaseBusyTimeout:time.Second,SecretKeyFile:in.KeyFile}
 codec,err:=app.LoadControllerSecretCodec(cfg);if err!=nil{return err}
 db,err:=app.OpenControllerDB(ctx,cfg);if err!=nil{return err};defer db.Close()
 tx:=storecore.NewTransactor(db);nr:=storenodes.NewRepository(db,tx)
 auth:=credentials.NewAuthResolver(storecredentials.NewRepository(db,tx),codec)
 manager:=sshtransport.NewConnectionManager(nr,auth,nodes.NewHostKeyProvider(nr),10*time.Second);defer manager.Close()
 resolver:=bootstrap.NewGitHubResolver()
 var plan bootstrap.Plan
 var packageSHA string
 if in.PackagePath!="" {
  matched,e:=dd.BuildManagementPlan(ctx,in.NodeID,in.Options,in.PackagePath,filepath.Dir(os.Args[2]),resolver);if e!=nil{return e}
  plan=matched.Bootstrap;packageSHA=matched.PackageSHA256
 } else { plan,err=bootstrap.BuildReinstallPlan(ctx,in.NodeID,in.Options,resolver);if err!=nil{return err} }
 if in.ExpectedPlanID!="" && plan.ID!=in.ExpectedPlanID {return errors.New("frozen management plan changed")}
 frozen,err:=json.Marshal(plan);if err!=nil{return err};if err=os.WriteFile(os.Args[2]+".plan.json",frozen,0600);err!=nil{return err}
 if in.CheckOnly {return json.NewEncoder(os.Stdout).Encode(map[string]any{"outcome":"planned","plan_id":plan.ID,"package_sha256":packageSHA,"source_commit":plan.Release.Commit,"metadata_commit":plan.Release.MetadataCommit})}
 service:=bootstrap.NewService(nr,resolver,manager,nil,nil,nil)
 result,err:=service.ExecutePlan(ctx,in.OperationID,plan,func(r bootstrap.Result,_ int) error {
  data,e:=json.Marshal(r);if e!=nil{return e};return os.WriteFile(os.Args[2],data,0600)
 })
 if e:=json.NewEncoder(os.Stdout).Encode(result);e!=nil{return e};return err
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
        assert self.f['resource_grant'] == 'dd2185-vm22-writer-grant-v1'
        self.out = pathlib.Path(args.out).resolve()
        self.out.mkdir(mode=0o700, parents=True, exist_ok=False)
        self.executions, self.processes = [], []
        self.record_lock = threading.Lock()
        self.admin = None
        self.remote = self.f['remote_root']
        assert self.remote.startswith('/var/tmp/xui-dd-reinstall/') and '..' not in pathlib.PurePosixPath(self.remote).parts
        self.binary = pathlib.Path(args.binary).resolve()
        self.database = self.out / 'controller.db'
        self.key = pathlib.Path(self.f['codec_key_file']).resolve()
        self.base = 'http://127.0.0.1:' + str(self.f['http_port'])
        self.save('input.json', self.f)
        self.save('oracle.json', self.oracle)
        self.save('sealed-inputs.json', {'input_sha256': original.sha(self.input_path), 'oracle_sha256': original.sha(self.oracle_path)})
        for name in ['dd-reinstall.py', 'controller-recovery.py', 'node-recovery.py']:
            target = self.out / name
            target.write_bytes((REPO / 'tools/verification' / name).read_bytes())
        self.save('source-binding.json', {name: original.sha(self.out / name) for name in ['dd-reinstall.py', 'controller-recovery.py', 'node-recovery.py']})
        self.command(['git', 'rev-parse', 'HEAD', 'HEAD^{tree}'], 'actual-source')
        self.command(['go', 'version', '-m', str(self.binary)], 'actual-controller-build')
        self.node_host = self.f['host']
        self.client_id = uuid.uuid4().hex
        self.client_uuid = str(uuid.uuid4())
        self.inbound_port = self.f['business_port']
        self.client_port = self.f['client_port']
        self.traffic_host, self.marker_port = '127.0.0.1', self.f['marker_port']

    def connect(self):
        profile = json.loads(pathlib.Path(self.args.node_profile).read_text())
        assert profile['host'] == self.f['host']
        self.admin = paramiko.SSHClient()
        self.admin.set_missing_host_key_policy(paramiko.AutoAddPolicy())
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
        self.save(request.name, {'Database': str(self.database), 'KeyFile': str(self.key), 'NodeID': self.node_id, 'OperationID': operation, 'Options': self.f['bootstrap'], 'PackagePath': str(package) if package else '', 'CheckOnly': check_only, 'ExpectedPlanID': expected_plan_id or ''})
        self.command([str(self.management_binary), str(request), str(self.out / (name + '-receipt.json'))], name)
        result = json.loads((self.out / (name + '.stdout')).read_text())
        if check_only:
            assert result['outcome'] == 'planned' and result['package_sha256'] == original.sha(package)
            return result
        assert result['outcome'] == self.oracle['management_outcome']
        assert result['node_release'] == self.f['bootstrap']['node_release']
        self.save(name + '-safe-binding.json', {'operation_id': operation, 'source_H': result['source_commit'], 'metadata_R': result['metadata_commit'], 'receipt': result})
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

    def create_business(self):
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
        marker = 'from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer\nclass H(BaseHTTPRequestHandler):\n def do_POST(self):\n  self.rfile.read(int(self.headers["Content-Length"]));b=b"R"*' + str(self.f['response_bytes']) + '\n  self.send_response(200);self.send_header("Content-Length",str(len(b)));self.end_headers();self.wfile.write(b)\n def log_message(self,*args):pass\nThreadingHTTPServer(("127.0.0.1",' + str(self.marker_port) + '),H).serve_forever()\n'
        with self.admin.open_sftp() as sftp:
            with sftp.file(self.remote + '/marker.py', 'w') as file:
                file.write(marker)
        self.remote_command('nohup python3 ' + self.remote + '/marker.py > ' + self.remote + '/marker.stdout 2> ' + self.remote + '/marker.stderr < /dev/null & echo $! > ' + self.remote + '/marker.pid', 'start-marker')
        config = {'log': {'loglevel': 'warning'}, 'inbounds': [{'listen': '127.0.0.1', 'port': self.client_port, 'protocol': 'socks', 'settings': {'auth': 'noauth', 'udp': False}}], 'outbounds': [{'protocol': 'vless', 'settings': {'vnext': [{'address': self.node_host, 'port': self.inbound_port, 'users': [{'id': self.client_uuid, 'encryption': 'none'}]}]}, 'streamSettings': {'network': 'raw', 'security': 'none'}}]}
        self.save('official-client.json', config)
        self.client = self.command([str(pathlib.Path(self.args.core).resolve()), 'run', '-config', str(self.out / 'official-client.json')], 'official-client', background=True)
        original.wait_for(lambda: port_ready(self.client_port), 10, 'official client')

    def first_seam(self):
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
        self.create_business()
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
        self.http('PATCH', '/api/v1/clients/' + self.client_id + '/traffic-policy', 'current-B0', value={'quota_bytes': 0, 'enabled': True})
        self.marker_request('denied-before-retirement', allowed=False)
        self.stop_controller(self.controller, 'stop-before-target')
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

    def close(self):
        errors = []
        for name, process, out, err in reversed(self.processes):
            if process.poll() is None:
                try:
                    process.terminate()
                    process.wait(timeout=30)
                except Exception as error:
                    errors.append(str(error))
            out.close()
            err.close()
        if self.admin is not None:
            try:
                self.remote_command('if [ -f ' + self.remote + '/marker.pid ]; then kill "$(cat ' + self.remote + '/marker.pid)"; fi', 'stop-own-marker', check=False)
                self.admin.close()
            except Exception as error:
                errors.append(str(error))
        assert original.sha(self.input_path) == json.loads((self.out / 'sealed-inputs.json').read_text())['input_sha256']
        assert original.sha(self.oracle_path) == json.loads((self.out / 'sealed-inputs.json').read_text())['oracle_sha256']
        self.save('cleanup.json', {'errors': errors, 'remote_management': 'left in its actual recorded state; no replay or guessed rollback', 'execution_rights': self.f['owner'] + ' until explicit return to PM'})
        if errors:
            raise RuntimeError('proof cleanup did not finish; retained original output')


def port_ready(port):
    try:
        with socket.create_connection(('127.0.0.1', port), .1):
            return True
    except OSError:
        return False


def main():
    parser = argparse.ArgumentParser()
    for name in ['input', 'oracle', 'out', 'binary', 'core', 'node-profile']:
        parser.add_argument('--' + name, required=True)
    args = parser.parse_args()
    proof = Proof(args)
    source = proof.out / 'management-provider.go'
    source.write_text(MANAGEMENT_SOURCE)
    proof.management_binary = proof.out / 'management-provider'
    proof.command(['go', 'build', '-o', str(proof.management_binary), str(source)], 'build-management-provider')
    try:
        proof.first_seam()
    except BaseException as error:
        proof.save('failure.json', {'type': type(error).__name__, 'message': str(error), 'traceback': traceback.format_exc()})
        raise
    finally:
        proof.close()


if __name__ == '__main__':
    main()
