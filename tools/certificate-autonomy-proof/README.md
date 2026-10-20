# Certificate autonomy: executable evidence

The 2026-10-19 material below records local self-signed PEM/owner, saved-page, CLI receipt, daily startup check, and known policy-failure Task evidence. After authorization arrived, the Worker completed the real Issue/DNS-01, original TLS Save/Compile/explicit Push, center-offline shared renewal, Agent restart, and center readback on 2026-10-20 for `frt.cc.cd`, using the explicit standard staging directory and omitting optional email. The Worker originals are `RESULT.json`, `RUN.md`, and `resource-current.json` under `.local/certificate-autonomy-2127/frt-20261020/` in the original Worker assigned worktree; the repository entry is the [unique task contract and execution material](../../docs/pm/PM12/workers/node-certificate-autonomy.md). These Worker results do not claim PM acceptance or merge.

At the Worker's recorded 2026-10-20 handoff, both VMs and this task's DNS execution were held by PM12-2127. The historical `worker-result.json` and mailbox report1894 returned `10.1.2.22`; that resource table does not describe the new host. The 2026-10-20 RESULT and mailbox report1919 explicitly returned `154.36.144.141` and this task's `frt.cc.cd` DNS-01 TXT execution, with no work in flight. Preserve the originals and Node-local private state/backups described in resource-current.json. Subsequent exact control and closeout follow the original mailbox and Issue #2127; Worker requires an explicit handback before further operations. PM's independent external verification used the same `frt.cc.cd` hostname with independent Node/state/profile, identities, and ports. Historical Pine inputs remain sealed.

## Build normal artifacts

Run from the assigned checkout; put generated output in its own `.local`:

```sh
proof_root="$PWD/.local/certificate-autonomy-2127"
mkdir -p "$proof_root"
npm --prefix web ci
npm --prefix web run build
cp -a web/dist/. internal/controller/app/spa/dist/
go build -ldflags='-s -w' -o "$proof_root/xpanel-controller" ./cmd/xpanel-controller
go build -ldflags='-s -w' -o "$proof_root/xnode" ./cmd/xnode
go build -ldflags='-s -w' -o "$proof_root/xnode-agent" ./cmd/xnode-agent
go test -c -ldflags='-s -w' -o "$proof_root/agent-proof.test" ./internal/node/agent
git rev-parse HEAD
sha256sum "$proof_root/xpanel-controller" "$proof_root/xnode" "$proof_root/xnode-agent" "$proof_root/agent-proof.test"
```

Use a new Controller DB and one persistent 32-byte base64 SecretCodec key file, mode0600. Preserve that same key when reopening the DB. Configure the ordinary binary with `XUI_CONTROLLER_DB_PATH`, `XUI_CONTROLLER_SECRET_KEY_FILE`, `XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1`, and an explicit unused `XUI_CONTROLLER_HTTP_PORT`. Use normal Nodes/Credentials preparation. In the 2026-10-19 original-VM material, the Worker retained its existing Node ID by a recorded fixture SQL insert; that is preparation, not new Node onboarding evidence. The 2026-10-20 run used normal Credential/Node HTTP, existing CLI init and the existing initial-Core/unit provider, as recorded in RUN.md; it does not claim new Bootstrap capability.

Before replacing VM binaries, retain the exact installed binaries, canonical AgentConfig, actual managed Core config/unit and SQLite backup. Stop its original Agent, install these normal binaries at the actual existing service/CLI paths, and restart it. Preserve canonical `/etc/xui/agent/config.json`. Read the installed binary hashes and official Core's `version`; a dev version marker does not identify source. For the 2026-10-19 original-VM run, the Worker kept original binaries locally in `vm-original/` and DB/config/unit on the VM under its task root `original/`. The 2026-10-20 new-host preparation and preservation of its existing user x-ui service/config are recorded separately in RUN.md and resource-current.json.

## Normal Certificates Save and reopen

Open `/certificates`. Select an actual saved Node. Enter provider name, explicit zone/token, explicit hostname, explicit CA directory URL, fixed distinct absolute certificate/key paths, and optional email. The page provides no default domain, wildcard, zone or CA. Save creates only local center configuration. Issue and Force renew are separate explicit actions. Open the existing Node TLS editor to use the same fixed paths, Save, Compile, and explicitly Push.

`browser.mjs` uses real Chrome/Playwright and real REST. Install Playwright under the caller's own `.local` if needed. Its JSON input is mode0600 and contains:

```json
{"name":"your display name","node_id":"actual Node ID","zone_id":"explicit zone","token":"from the allowed restricted input","hostname":"explicit allowed hostname","ca_directory":"https://acme-staging-v02.api.letsencrypt.org/directory","certificate_path":"/your/fixed/fullchain.pem","private_key_path":"/your/fixed/key.pem"}
```

```sh
XUI_PLAYWRIGHT_MODULE="$proof_root/browser/node_modules/playwright/index.mjs" \
XUI_CHROME_PATH=/usr/bin/google-chrome \
node tools/certificate-autonomy-proof/browser.mjs http://127.0.0.1:PORT INPUT_JSON OUTPUT_DIRECTORY
```

The driver saves three safe responses, observed POST paths, and screenshots. It verifies the token is absent from responses and is cleared after Save. It opens another fresh browser and reads the saved profile. Stop/reopen the ordinary Controller with the same DB/key; add `profile_id` to the input and run the same driver to perform a read-only fresh-browser check (`writes: []`). Inspect real DB encrypted-token bytes through the original codec, original Task count, and safe logs independently. Do not copy plaintext token or business private keys into evidence.

2026-10-19 Worker files: `browser-evidence/save-reopen.json`, `browser-evidence-second-controller/save-reopen.json`, and `browser-after-controller-restart/save-reopen.json` in its task `.local`. The first two are two independent Save runs; the last reads the first profile after a Controller restart with zero writes. The existing Task count before certificate actions remained the two earlier TLS Push Tasks. `TestCertificatesNormalSaveReadAndInterruptedTask` also checks normal HTTP saving, codec roundtrip, filters, null/unknown handling, same-DB composition, zero Save Tasks, Node deletion conflict and old certificate Task unknown classification without replay. The separate 2026-10-20 real-provider Save/reopen and same-DB/key restart evidence is indexed in RUN.md.

## 2026-10-19 local PEM through the real owner and original TLS consumer

Generate the local candidate on the original VM, keeping its key there:

```sh
install -d -m 0700 /YOUR/TASK /YOUR/FIXED
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes \
  -days 14 -subj /CN=YOUR-LOCAL-NAME.invalid \
  -addext subjectAltName=DNS:YOUR-LOCAL-NAME.invalid \
  -keyout /YOUR/TASK/candidate.key -out /YOUR/TASK/candidate.pem
chmod 0600 /YOUR/TASK/candidate.key
```

This is a real local certificate, explicitly trusted only by the proof client. It is not ACME or public trust. Copy `agent-proof.test` and `node-proof.sh` to the VM task directory. The proof JSON uses the actual existing F05 input fields:

```json
{"install":{"ProfileID":"your profile","ExpectedDomains":["YOUR-LOCAL-NAME.invalid"],"CertificatePath":"/YOUR/TASK/candidate.pem","PrivateKeyPath":"/YOUR/TASK/candidate.key","TargetCertificatePath":"/YOUR/FIXED/fullchain.pem","TargetPrivateKeyPath":"/YOUR/FIXED/key.pem"},"output":"/YOUR/TASK/owner.json"}
```

Run **on that same VM**, with the Agent proof compiled from this checkout:

```sh
/YOUR/TASK/node-proof.sh /YOUR/TASK/agent-proof.test /YOUR/TASK/input.json > /YOUR/TASK/owner.log 2>&1
```

On interruption, the driver cancels and collects the proof owner before restarting the normal Agent. The driver stops the normal Agent, runs the exact production owner with canonical config, original DB, actual policy/counters/runtime and official Core, then starts the normal Agent again. It prevents concurrent owners and records target hashes/modes before and after. The test is an explicit operator integration entry, not a new production CLI or ACME replacement.

First, fixed paths not consumed by a genuinely running Core may install unloaded. Use the original typed TLS editor Save→Compile→explicit Push to consume them. Then generate a new local candidate and rerun the proof. Expect a stopped installation window, actual current-restriction rebuild, complete enforcement receipt/new boot, preserved immutable source and counters. Do not Push after that update when checking its effect.

The existing VM has retained lifetime/cycle counters. Preserve their original inbound/outbound IDs in the fixture's normal saved mapping. Removing those source IDs makes the original collector truthfully reject an unmatched lifetime baseline. Do not reset or edit counters to make a proof pass. The Worker corrected its fixture through normal Save/Compile/Push by retaining local-only empty `probe-443/probe-8443` inputs and `direct` output; actual collection then resumed complete with the original totals intact.

Optional bounded operator inputs in the same JSON:

- `eligibility`: exact original `trafficpolicy.EligibilityRequest` values, applied by the same owner before waiting. Use a future explicit UTC expiry and its original content ID.
- `wait_seconds`: at most60; this is a local candidate wait while actual owner ticks continue. Record wall-clock times. It does not claim observed external DNS propagation.
- `node_quota`: exact original `trafficpolicy.NodeQuotaRequest`, applied after the wait and before file submission. A=0 proves the commit uses the latest received quota, rather than the retained Bundle quota.
- `fail_recovery:true` together with `fail_persistence:true`: rejects this recovery enforcement report, clears that task-owned fault, receives the same policy again, waits through a tick, then retries. Expect partial recovery and `BlockedRetry.failure_phase=owner_blocked` with no second installation; the normal Agent restarts after the proof.
- `fail_persistence:true`: one task-owned SQLite trigger rejects only this F05 metadata update after both real file replacements. The test records the failure, restores actual old bytes/modes, and performs the bounded current-restriction recovery. The trigger is removed on exit; recovery success still leaves the operation failed.

```sh
python3 tools/certificate-autonomy-proof/proof.py owner DOWNLOADED_OWNER_JSON > CHECKED_FACTS_JSON
```

With no concurrent business traffic this verifies source equality and exact directional lifetime/cycle preservation. Read raw last-raw/boot values as actual rebase facts, not as lifetime/cycle resets.

For this historical self-signed TLS proof, keep a local HTTP marker listening on the same VM at an explicit loopback port. The ordinary Freedom outbound needs an explicit loopback allow rule for that fixture. Supply `proof.py tls` this input:

```json
{"host":"original VM address","tls_port":24435,"hostname":"your explicit TLS name","trust_pem":"downloaded-public-installed-PEM","marker_port":18435,"marker":"your distinct marker","identities":[{"name":"allow","uuid":"your literal allowed VLESS UUID","expect_marker":true},{"name":"deny","uuid":"your literal denied UUID","expect_marker":false},{"name":"expiry","uuid":"your literal expired UUID","expect_marker":false}]}
```

```sh
python3 tools/certificate-autonomy-proof/proof.py tls INPUT_JSON OUTPUT_JSON
```

It opens new real VLESS/TLS connections, compares any served leaf to the first CERTIFICATE block of the installed public PEM, and checks the marker independently for each identity. Here `trust_pem` is the explicitly trusted local self-signed PEM and also supplies the expected leaf; this helper is not the general CA full-chain trust entry for the 2026-10-20 external run. At A=0 set all expected markers false; connection refusal is recorded distinctly and does not fabricate a TLS fingerprint. Read actual management health/API separately.

Worker actual files: `owner-blocked.json` (bounded failed recovery/retry), `owner-expiry-mapped.json`, `owner-persist-failure.json`, corresponding `*-checked.json`, before/after file hashes, `tls-marker-expiry.json`, `owner-a0.json`, `tls-a0.json`, `snapshot-a0.json`. The expiry and failure recovery preserve source revision `2e75ee9ce8a61ffdb724394e2da6065f`; Node directional totals121373/120710 and cycle242083 remain intact in those captures. These are local PEM/owner facts, not external renewal results.

## Normal Task/SSH/CLI and real external chain

The exact Node commands read JSON stdin through canonical AgentConfig and the existing UDS envelope:

```text
xnode cert policy apply --json
  {profile_id,node_id,hostname,provider_id,zone_id,token,ca_directory,account_email?,certificate_path,private_key_path}
xnode cert issue --json
  {"profile_id":"explicit profile"}
xnode cert renew --json
  {"profile_id":"explicit profile","force":true}
```

There is no center policy Task/REST action. Only Issue internally sends policy then issue. A normal manual renewal uses the policy already received on the Node. Command failure returns safe data and a nonzero process exit. The shared SSH transport also returns an error on that exit; this consumer parses a complete valid failed response before classifying it as unknown. Transport/cancellation/invalid receipts remain unknown and are not automatically replayed.

The historical 2026-10-19 VM test `TestACMEClientPrepareVM` with `XUI_ACME_CLIENT_PROOF=/YOUR/TASK/prepared.json` prepared the two fixed scripts and ran only `--version`; actual hashes/modes and v3.1.5 are recorded in `acme-client-prepared.json`. No DNS or CA endpoint was contacted by that test. The 2026-10-20 installer retains those script pins and downloads their same-pin LICENSE.md through the existing hash-checked flow; sources/hashes are in that run's `license-source-check.json`.

On 2026-10-19 the Worker executed normal policy CLI→UDS→Agent receipt/persist, restarted the normal Agent, and read its immediate daily skip from real snapshot with0600 policy. For a safe real center Task path before external authorization, the same center profile was deliberately received with different fixed held paths. Normal Issue then failed at the immutable policy association check, **before ACME**. `task-policy-failed.json` records the genuine nine-field certificate.issue Task and known failure through real authenticated SSH/CLI/UDS; `center-facts.json` reads the actual Node receipt and policy facts. This deliberate failure remains historical transport evidence, distinct from the later successful external run.

For an already accepted Task, poll its original HTTP response:

```sh
python3 tools/certificate-autonomy-proof/proof.py task-wait BASE EXISTING_TASK_ID TASK_OUTPUT_JSON
```

This entry performs only GET requests and shares the Issue/renew polling function. Its terminal HTTP statuses are `succeeded` and `failed`: the original HTTP handler maps persisted `StatusSuccess="success"` to `succeeded`. The returned nine fields and opaque payload are saved unchanged. The earlier local fixture using the internal `success` spelling does not establish HTTP consumer correctness; its raw output is retained with the correction in the Worker's `.local/certificate-autonomy-2127/proof-review-be520/task-wire-correction.json`.

The authorized 2026-10-20 run completed normal Issue from the saved page profile; its accepted Task and real HTTP `succeeded` result are indexed in RUN.md. The existing command entry for an authorized profile is:

```sh
python3 tools/certificate-autonomy-proof/proof.py task BASE NODE_ID PROFILE_ID issue TASK_OUTPUT_JSON
python3 tools/certificate-autonomy-proof/proof.py status BASE NODE_ID STATUS_OUTPUT_JSON
```

Inspect the Task operation, actual F05 PEM facts, source/rebuild result and real TLS marker/fingerprint after original TLS Save/Compile/Push. The 2026-10-20 run then drained/stopped the center, performed an explicitly forced renewal through the shared real Node command, restarted the Agent with policy/account/domain state preserved, and reconnected the center for safe status/page readback. The business key/account/domain state remains Node-local. Pinned acme.sh receives only its isolated candidate workspace, explicit CA, Cloudflare token/zone and DNS-01; it receives no effective TLS paths, deploy/reload hooks, cron, or auto-upgrade authorization.

Actual external forwarding used the fixed official Xray 26.7.28 executable client with curl's explicit `--proxy socks5h://127.0.0.1:PORT --noproxy ''`, dialing `154.36.144.141` with SNI `frt.cc.cd`. The allowed identity reached the real Node-loopback marker; denied/expired identities were checked alongside live TLS/chain verification and actual owner restrictions. This is the external entry recorded in RUN.md, separate from the old self-signed `proof.py tls` helper. The full chain/hostname checks and official client explicitly trusted the staging root from the actual issuer's official staging hierarchy; they do not establish public production trust.

The first Issue recorded a real `_acme-challenge.frt.cc.cd` TXT during the actual DNS-01 wait. Forced renewal recorded real CA work while owner ticks/expiry continued and the final installation used current restrictions. Renewal may reuse a valid authorization; no per-request Cloudflare log was captured during renewal, so final empty TXT alone does not establish its DNS actions. Raw observations and exact-content cleanup facts are retained in the published run.

## Daily state, restart, cancellation and limits

`RunAgent` owns an immediate received-policy check followed by a real24-hour ticker and cancellation/drain. `RenewalDue(dir, policy, now)` reads actual `Le_CertCreateTime/Le_NextRenewTime`; missing installed targets, not-issued state, missing state and not-due are distinct. `last_attempt/current/last_check` preserve the last actual operation/recovery across skip and restart. Current interrupted work stays unknown; no previous center Task admission is rebuilt.

Focused checks used by this Worker:

```sh
go test ./internal/node/cert -run 'TestDailySkip|TestPolicyPersistence|TestRenewalDue|TestACMEProcess|TestCancellation' -count=1
go test ./internal/node/agent -run 'TestCertificateRecoveryError|TestActualTLSConsumption|TestRunAgentServesPersistentSnapshotAndStops' -count=1
go test ./internal/controller/app -run 'TestCertificatesNormal|TestRunControllerMigrations' -count=1
go test ./internal/controller/telemetry -run TestCertificateAutonomyExtension -count=1
go test ./internal/controller/store/nodes -run TestRepositoryDeleteUnused -count=1
go test ./internal/controller/httpapi -run TestBuildRouter -count=1
```

The process test kills and collects a real local shell and child through the production process-control function. The service test rejects a late local candidate after cancellation and drains accepted work. Neither test runs an ACME simulator. The explicit-now due/skip tests use clearly synthetic state. The 2026-10-20 external run adds real Issue/DNS-01 wait, forced shared renewal, staging chain verification and restart/readback evidence; forced renewal, explicit-now due/skip, and timer lifecycle evidence remain separate from production natural wall-clock due, which was not observed. Unchanged #2119/#2121/#2124 and old F05/F07/traffic matrices are not reaccepted here.
