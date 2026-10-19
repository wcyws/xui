#!/bin/sh
# Run on the original authorized VM while holding its single-writer handoff.
# This runs the production traffic owner with local PEM; it makes no ACME claim.
set -eu
if [ "$#" -ne 2 ]; then echo 'usage: node-proof.sh AGENT_PROOF_BINARY INPUT_JSON' >&2; exit 2; fi
proof_binary=$1
proof_input=$2
python3 - "$proof_input" before <<'PY'
import hashlib,json,os,pathlib,stat,sys
p=json.load(open(sys.argv[1]));facts={}
for name in ['TargetCertificatePath','TargetPrivateKeyPath']:
 path=p['install'][name]
 try:
  raw=pathlib.Path(path).read_bytes();facts[name]={'sha256':hashlib.sha256(raw).hexdigest(),'mode':oct(stat.S_IMODE(os.stat(path).st_mode))}
 except FileNotFoundError:facts[name]=None
pathlib.Path(p['output']+'.'+sys.argv[2]+'-files.json').write_text(json.dumps(facts,indent=2))
PY
systemctl stop xnode-agent.service
start_agent() {
  systemctl start xnode-agent.service
  python3 - <<'WAIT'
import json,os,time
p=json.load(open('/etc/xui/agent/config.json'));path=p.get('ipc_socket_path','/run/xui/agent.sock')
for _ in range(50):
 if os.path.exists(path):break
 time.sleep(.1)
else:raise RuntimeError('Agent IPC socket did not return after proof')
WAIT
}
proof_pid=
cleanup() {
  trap - EXIT HUP INT TERM
  if [ -n "$proof_pid" ]; then
    kill -TERM "$proof_pid" 2>/dev/null || true
    wait "$proof_pid" || true
  fi
  start_agent
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' HUP TERM
XUI_CERTIFICATE_OWNER_PROOF="$proof_input" "$proof_binary" -test.run '^TestCertificateOwnerVM$' -test.v &
proof_pid=$!
set +e
wait "$proof_pid"
proof_status=$?
set -e
proof_pid=
if [ "$proof_status" -ne 0 ]; then exit "$proof_status"; fi
python3 - "$proof_input" after <<'PY'
import hashlib,json,os,pathlib,stat,sys
p=json.load(open(sys.argv[1]));facts={}
for name in ['TargetCertificatePath','TargetPrivateKeyPath']:
 path=p['install'][name]
 try:
  raw=pathlib.Path(path).read_bytes();facts[name]={'sha256':hashlib.sha256(raw).hexdigest(),'mode':oct(stat.S_IMODE(os.stat(path).st_mode))}
 except FileNotFoundError:facts[name]=None
pathlib.Path(p['output']+'.'+sys.argv[2]+'-files.json').write_text(json.dumps(facts,indent=2))
result=json.load(open(p['output']))
if result['SourceBefore'] and result['SourceBefore'] != result['SourceAfter']:raise RuntimeError('immutable source changed')
if p.get('fail_persistence'):
 before=json.load(open(p['output']+'.before-files.json'))
 if before != facts:raise RuntimeError('failed attempt did not restore original bytes/modes')
print(json.dumps({'failed':result['failed'],'source_unchanged':result['SourceBefore']==result['SourceAfter'],'files':facts}))
PY
