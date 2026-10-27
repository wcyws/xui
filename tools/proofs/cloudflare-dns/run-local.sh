#!/usr/bin/env bash
set -euo pipefail
repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)
run_dir=${1:?usage: run-local.sh NEW_RUN_DIRECTORY [PORT]}
port=${2:-47812}
mkdir -p "$run_dir"
run_dir=$(cd "$run_dir" && pwd)
[[ ! -e "$run_dir/controller.db" && ! -e "$run_dir/controller-key" ]] || { echo 'Use a new run directory; preserve old evidence.' >&2; exit 1; }
python3 - "$run_dir" "$repo_root" <<'PY'
import base64,json,os,pathlib,sys
p=pathlib.Path(sys.argv[1]);q=pathlib.Path(sys.argv[2])
(p/'controller-key').write_bytes(base64.b64encode(os.urandom(32))+b'\n');(p/'controller-key').chmod(0o600)
(p/'cf-token').write_text('local-dns-fixture\n');(p/'cf-token').chmod(0o600)
source=q/'.local/cloudflare-dns/worker-input-plan.json'
# Default nonsecret Worker inputs, or use a supplied input.json for an independent run.
if not (p/'input.json').exists():
 if source.exists(): value=json.loads(source.read_text())
 else: value=json.loads((q/'tools/proofs/cloudflare-dns/worker-input.example.json').read_text())
 (p/'input.json').write_text(json.dumps(value,indent=2)+'\n')
PY
mapfile -t selected_input < <(python3 - "$run_dir/input.json" <<'PY'
import json,sys
value=json.load(open(sys.argv[1]))
for name in ['node_alias','hostname','zone_id','role']: print(value[name])
PY
)
mkdir -p "$run_dir/browser-deps"
npm --prefix "$run_dir/browser-deps" install --no-audit --no-fund --no-package-lock playwright@1.63.0 > "$run_dir/browser-install.txt" 2>&1
# Install only when the host does not already have this pinned browser.
"$run_dir/browser-deps/node_modules/.bin/playwright" install chromium > "$run_dir/browser-engine.txt" 2>&1
peer_pid=''; controller_pid=''
cleanup() { if [[ -n "$controller_pid" ]]; then kill -TERM "$controller_pid" 2>/dev/null || true; wait "$controller_pid" || true; fi; if [[ -n "$peer_pid" ]]; then kill -TERM "$peer_pid" 2>/dev/null || true; wait "$peer_pid" || true; fi; }
trap cleanup EXIT
python3 "$repo_root/tools/proofs/cloudflare-dns/local-peer.py" --run "$run_dir" --port "$((port+1))" > "$run_dir/peer-log.txt" 2>&1 &
peer_pid=$!
for attempt in {1..100}; do [[ -e "$run_dir/peer-ready.json" ]] && break; sleep 0.1; done
[[ -e "$run_dir/peer-ready.json" ]]
export HTTPS_PROXY="http://127.0.0.1:$((port+1))"
export SSL_CERT_FILE="$run_dir/peer-ca.pem"
start_controller() {
 bash "$repo_root/tools/proofs/cloudflare-dns/start.sh" "$run_dir" "$port" > "$run_dir/controller-$1.txt" 2>&1 &
 controller_pid=$!
 python3 - "$port" <<'PY'
import sys,time,urllib.request
for attempt in range(100):
 try:
  with urllib.request.urlopen('http://127.0.0.1:'+sys.argv[1]+'/api/v1/cloudflare/providers',timeout=1) as r:
   if r.status==200: break
 except OSError: time.sleep(.1)
else: raise SystemExit('Controller not ready')
PY
}
start_controller first
python3 "$repo_root/tools/proofs/cloudflare-dns/seed.py" --base "http://127.0.0.1:$port" --run "$run_dir" --alias "${selected_input[0]}"
node "$repo_root/tools/proofs/cloudflare-dns/browser.mjs" "$run_dir" "http://127.0.0.1:$port" local > "$run_dir/browser-output.txt" 2>&1
PATH=/usr/local/go/bin:$PATH go run "$repo_root/tools/proofs/cloudflare-dns/get" --token-file "$run_dir/cf-token" --hostname "${selected_input[1]}" --zone "${selected_input[2]}" --actor "${selected_input[3]}" > "$run_dir/independent-sdk-get.json"
python3 - "$run_dir" <<'PY'
import json,pathlib,sys
p=pathlib.Path(sys.argv[1]);value=json.loads((p/'input.json').read_text())
proof=json.loads((p/'browser-proof.json').read_text());read=json.loads((p/'independent-sdk-get.json').read_text())
assert json.loads((p/'seed.json').read_text())['alias']==value['node_alias']
assert read['hostname']==value['hostname'] and read['zone_id']==value['zone_id']
assert read['zone_name']==proof['before']['zone_name']
assert sorted(read['records'],key=lambda r:r['id'])==sorted(proof['final_records'],key=lambda r:r['id'])
(p/'independent-get-comparison.json').write_text(json.dumps({'actor':value['role'],'hostname':read['hostname'],'node_alias':value['node_alias'],'zone_id':read['zone_id'],'full_record_projection_equal':True,'record_count':len(read['records'])},indent=2)+'\n')
PY
kill -TERM "$controller_pid"
wait "$controller_pid"
controller_pid=''
python3 - "$run_dir" <<'PY'
import json,pathlib,sqlite3,sys
p=pathlib.Path(sys.argv[1]);proof=json.loads((p/'browser-proof.json').read_text());t=proof['tasks'][0]
# Simulate only an old unfinished DNS row while the real process is stopped;
# it has recorded mutation facts and no private admission in the next process.
payload=dict(t['payload']);payload.update(outcome='running',phase='readback')
with sqlite3.connect(p/'controller.db') as db:
 db.execute('INSERT INTO tasks(id,kind,node_id,payload,status,phase,progress,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)',('dns-proof-interrupted',t['kind'],t['node_id'],json.dumps(payload),'running','readback',0,t['created_at'],t['updated_at']))
events=[json.loads(line) for line in (p/'peer-events.jsonl').read_text().splitlines()]
(p/'writes-before-reopen.json').write_text(json.dumps(sum(e['method'] in ['POST','PATCH'] for e in events)))
PY
start_controller reopened
node "$repo_root/tools/proofs/cloudflare-dns/browser.mjs" "$run_dir" "http://127.0.0.1:$port" reopen-local > "$run_dir/reopen-output.txt" 2>&1
python3 - "$run_dir" <<'PY'
import json,pathlib,sys
p=pathlib.Path(sys.argv[1]);events=[json.loads(line) for line in (p/'peer-events.jsonl').read_text().splitlines()]
writes=sum(e['method'] in ['POST','PATCH'] for e in events)
assert writes==json.loads((p/'writes-before-reopen.json').read_text())
proof=json.loads((p/'browser-proof.json').read_text());assert writes==proof['posts']
assert all(set(e['body'])=={'proxied'} for e in events if e['method']=='PATCH' and len(e['body'])==1)
assert all(r['comment']=='peer preserved comment' and r['tags']==['proof:preserve'] for r in json.loads((p/'peer-state.json').read_text()).values())
print(json.dumps({'scope':'local protocol peer / production embedded SPA / same DB-key new process-browser; NOT Cloudflare cloud','writes':writes,'reopen_replays':0,'files':['browser-proof.json','peer-events.jsonl','reopen-proof.json','dns-page.png','tasks-page.png','reopen.png']}))
PY
