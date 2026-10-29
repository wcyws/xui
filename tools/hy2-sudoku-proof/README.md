# Sudoku native normal product proof

Run from the assigned product worktree with the caller's independently sealed
complete INPUT and EXPECTED JSON. Each attempt requires a new run directory;
failed runs and original inputs, expectations and seals remain untouched.

This adapts the tracked `tools/hy2-gecko-proof/{prepare.go,run.mjs}` normal
Controller/browser/SSH/SFTP/CLI/Agent/Core chain and its original
`tools/static-links-proof/` transport and service bridge. Only the Sudoku
settings, original FinalMask control interaction, native-only reason path and
this task's private paths differ. No historical private fixture is read.

Requirements: Linux amd64, Go at `/usr/local/go/bin/go`, Node/npm, Python 3,
curl, unzip, proot and `/usr/bin/google-chrome`.

```sh
node tools/hy2-sudoku-proof/run.mjs deps
/usr/local/go/bin/go test ./internal/controller/export ./internal/controller/httpapi/export
node tools/hy2-sudoku-proof/run.mjs test-ui
node tools/hy2-sudoku-proof/run.mjs run INPUT.json EXPECTED.json .local/hy2-sudoku-native/r1
```

`deps` installs locked Web dependencies and Playwright 1.64.0, obtains official
Xray 26.7.28, checks ZIP SHA256
`8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`, and
records version/proot evidence. `install-core` verifies/unpacks an already
provided ZIP at `.local/hy2-sudoku-native/deps/xray.zip`.

The input has `fixture_id`, `node_id`, `node_alias`, complete snake_case
`client`, `secret_key_base64`, `ports.{ssh,controller,api,hy2,socks,marker}`,
complete typed Draft `sources.{x,y}`, explicit `manual_endpoint`,
`runtime_rule` and `payloads.{first,restore}`. EXPECTED contains matching
`fixture_id` and independent complete `configs.{applied_x,saved_y}`.
PM's sealed Willow uses 33521..33526, Worker's Acer uses 33421..33426.
The runner checks those declared ports and creates only its own processes.

Only declared certificate/key-path and leaf-pin tokens are resolved before
export. The loopback Freedom allow rule comes from the input. A distinct ZIP
Client UUID/auth/stat is generated and sealed before DB creation, then uses
normal Client/Binding/policy interfaces. `document-wire` only makes existing
typed zero fields explicit; it supplies no version, tag, source or identity.

The normal embedded SPA first saves the existing complete HY2 Document with
a single Sudoku mask and empty settings, verifies that this independent runtime
copy differs from the sealed target, then selects its original FinalMask editor and
sets its opaque settings, submits locally and explicitly saves X. Reopening
the same DB/key with new Controller/browser processes reads the complete
Document and opens the original FinalMask controls before compiling. Save Y
also starts from a runtime copy with empty Sudoku settings and edits them through
that same control and saves the independently authored Y metadata/settings.

`product-proof.json`, original requests/responses/Blob/ZIP, control screenshots,
Core config-tests/logs, uploads/full replies, marker events and `cleanup.json`
prove:

- Normal Save, same DB/key reopen, original controls, Compile and explicit
  successful Deployment Push through real SSH/SFTP/CLI/socket Agent/Core.
- Clients hostname-binding response, full preview and original UTF8/LF native
  Blob match each other and the complete independent expectation; URI is null.
- Official Core directly runs the unchanged Blob for upload and full reply.
  A changed-only client mask password fails with no new marker; restoring the
  original file succeeds with its original hash.
- Push X then Save-only Y retains applied X and separately exports unapplied Y;
  explicit manual endpoints and current Binding disabled/null remain accurate.
- Sudoku raw/Base64 are unsupported/null. Two normal Clients' same-response
  ZIP preserves inner original native bytes; mixed unsupported makes ZIP null.

The local proot/service-command bridge isolates config and process control.
It proves this product chain, not host systemd or Bootstrap installation.
It does not change the final Docker/LAN/public Controller deployment goal.

The bounded running-process diagnostic is a separate entry:

```sh
node tools/hy2-sudoku-proof/runtime.mjs .local/hy2-sudoku-native/runtime-new
```

It requires the existing verified Core ZIP/binary and system `/usr/bin/proot`,
uses TCP 33423, and refuses an existing root. It builds the production
GetLoadedCore/GetXrayBootID caller, starts one real fixed Core through the
original native service bridge, and records three read pairs through PRoot
plus one direct comparison on that same Core. Original loaded/PID/boot,
argv/environ, proxy IPC stdout/stderr/status, native command PID/time/exit/signal,
Core logs and exact stop/port control stay in the new root. The diagnostic
adds only response capture before the proxy's original output/exit passthrough;
the Go caller records actual exec failures. Core receives an explicit secret-free
environment. It invokes no Agent recovery and reads no product fixture or key.

This can expose an execution or identity failure, but a green result does not
explain Willow r2's recurrent SIGSEGV or clear its recovery interference. Stop
and return that gap to PM if it remains; do not widen stress tests or replace
PRoot/dependencies. The normal runner's native command trace now also records
PID, begin/end time and signal, following the mature static-links trace. This
trace addition provides evidence and does not repair the observed crash.

The real-Agent intake has its own bounded entry (TCP 33421..33424 and UDP
33424, existing verified Core and installed Web build dependencies):

```sh
node tools/hy2-sudoku-proof/agent-runtime.mjs .local/hy2-sudoku-native/agent-new
```

It directly reuses `prepare.go` and the normal runner's service/proxy scripts,
builds the normal executables and embedded SPA, and creates independent local
inputs. Normal HTTP Save/Push establishes the Agent's real configuration;
six normal snapshot/health RPC pairs overlap the unchanged one-second traffic
owner. It records the real confirmation, Core identity, native command
PID/time/status/signal and proxy begin/response boundaries. Proxy response
records precede its output/exit; they are not OS exit/signal observations.
Missing proxy responses remain unknown, with actual caller failures in Agent
logs. It neither disables collection nor forces or fabricates recovery.

The first root migration attempt stopped before Save/Push: its Controller
was built without the normal SPA overlay and exited with a missing embedded
`index.html`. Agent ran but had no current policy, Core or confirmed window.
The narrow overlay correction from `run.mjs` was then executed once in a new
root. Normal SPA/Controller, HTTP Save and Push submission, and the original
SSH/SFTP/CLI/socket transport succeeded. The original Push Task failed at
`binding`, before a Core start, successful Apply, confirmation or the intended
snapshot/health overlap. Its safe receipt does not expose the underlying
GetLoadedCore cause; nine native/proxy response pairs do not explain it.
The second run saved its exact entry source and manifest before execution;
its outer OS exit was not independently read back because the initial tool
session ID was not retained. Preserve that gap and the first run's missing
self-source; neither is reconstructed from later source or another run.

This entry has **not** demonstrated the intended real-Agent combination,
reproduced the original SIGSEGV, or cleared Willow. Both failed roots and all
original records remain preserved. The bounded first result was returned to
PM; obtain the next interval before another execution, without replaying the
failed Task or inferring success from build/CLI/runner exit alone.

The PM3184 private Go-source observation is limited to one new attempt:

```sh
node tools/hy2-sudoku-proof/go-source.mjs .local/hy2-sudoku-native/go3180-r1
```

It derives a private `go3180-r1-source/agent-entry.mjs` from the unchanged
Agent intake. Only the Agent build uses a two-key Go overlay: full private
copies of `runtime_status.go` and `apply_handler.go`. They record the actual
`Cmd.Output` bytes (Base64), error/unwrap/ExitError stderr, child PID/process
state/context error/stack, and the original Apply request ID, failure phase
and returned wrapped error. Production files, public safe wire, original
Output returns, Apply semantics and the one-second owner remain unchanged;
the private Agent's compiled content does contain these observation changes.

Before execution, `go3180-r1-source/` saves complete original and derived
sources, diffs, exact overlay, HEAD/dirty state, versions, Core hashes and
commands in its manifest. `outer-exit.json` records the entry's actual close
status/signal/PID/times; the invoking operator also retains the tool session
and observed outer command exit. Existing source/run directories stop the
attempt. Dependencies must already exist; this entry installs nothing.

Normal new DB/key, Save, one Push and real SSH/SFTP/CLI/UDS are reused. The
first terminal Task is saved in full, followed immediately by original
cleanup, including when the Task failed. There are no subsequent six RPC
rounds. Any build/start/control failure or unknown ends this attempt; do not
repair and rerun it. Preserve source/run originals, extract Go events into
`go-source-events.jsonl`, and save `first-go-result.json` and exact final
control in the run directory.

Association requires the same Agent PID, the sole Apply begin/end window,
the exact ApplyService/GetLoadedCore stack and the receipt's exact request
ID. Match Go child PID to proxy PID and the complete serial native/proxy
sequence and bytes; missing or ambiguous evidence remains unknown. These
observations describe only this new run, cannot reconstruct old causes or
clear intermittent Willow interference, and are excluded from release builds.

The PM3198 native Node entry reuses the same intake's build/SPA/prepare,
normal Save/Push and first terminal Task, with native SSH/SFTP/CLI/UDS and
systemd on the authorized server. It adds no Go overlay or production changes:

```sh
node tools/hy2-sudoku-proof/native.mjs .local/hy2-sudoku-native/native3192-r1
```

All builds and remote preparation count as this single attempt. Its source
directory saves full adopted sources, the derived entry/diff, remote control
source, versions/hashes/HEAD/dirty state and commands before execution, followed
by actual outer close/PID/times. Retain the invoking tool's session and measured
exit separately. Dependencies must already exist; this entry installs none.

Only the existing authorized profile/key is used. The key passes in memory to
the normal credential PATCH and SecretCodec; its request body is redacted in
records. The remote root is `/opt/xui-proof/pm15-2211-native3192-r1`. Original
xnode/config/xray-unit bytes and metadata stay in its `before/` on that server;
the local evidence download excludes those original contents. The entry calls
the production `RenderXrayUnit` through `native-unit.go` and first establishes
a real initial Core with the original prepared-direct configuration. That
initial service is an execution condition, with no applied/confirmed claim.

The original Node state, Agent binary/service, x-ui/Core/SSH and keys remain
protected. Only the frozen three files, transient Agent, canonical IPC and
this revision's upload are used. The same transient directly adopts the
original service's `RuntimeDirectory=xui` and `RuntimeDirectoryMode=0755`.
Before any remote writes, `/run/xui`, its socket and `agent.sock.lock` must
all be absent; existing objects stop the attempt. Systemd creates and removes
this runtime directory with the unit. Records include parent/lock identities
and verify all three paths are absent at cleanup; there is no manual removal
of an old directory or lock. This resolves decision3203 under the original
canonical IPC lifecycle, as frozen in `f885cdd8`.

Any first build/start/binding/control failure or unknown stops the attempt.
After the Task's first terminal state or original bounded timeout, perform
cleanup. Only succeeded/applied permits at most one snapshot and system
identity observation. Stop this attempt's Agent/Core, restore all three files
and original inactive/disabled states, and verify protected keys/processes and
released ports/socket. New run evidence and journals are downloaded to the
private run directory. No second build/run, Blob/traffic/negative-control or
full Willow follows; native success would not establish the old abort's cause
or complete product acceptance. Server authorization expires on 2026-11-02
Asia/Shanghai, with no specific time supplied by the user.

The single `native3192-r1` attempt has now stopped during remote root
reservation: the remote parent `/opt/xui-proof` was absent. Builds, SPA and
local init completed, but no files were uploaded/replaced and no native
Core/Agent, Save or Push ran. Its exact source/manifest, first failure,
outer/tool exit 1 and control remain in the two private directories. The
attempt is consumed; do not create the parent and rerun under this interval.


PM3219 authorizes a separate single attempt after that consumed failure:

```sh
node tools/hy2-sudoku-proof/native.mjs .local/hy2-sudoku-native/native3214-r1
```

This entry now uses only `/opt/pm15-2211-native3214-r1`, directly under the
existing `/opt`. Inventory/reserve record and check the existing parent chain,
root ownership, mode, write/execute access and writable mount without noexec.
They do not create or change `/opt` or `/opt/xui-proof`. The two new private
local directories preserve sources and results independently of native3192-r1.

Before an initial request, failure only causes a read-only inventory; untouched
host files/services are not restored/stopped. After requesting initial, retain
the actual SSH command result: unknown control blocks concurrent recovery.
Once the request has ended, cleanup stops only this attempt's actual service
processes and restores only changed originals from its before copies. Original
keys, protected processes, file metadata, runtime paths and listeners are
checked separately. New remote root, before, node and evidence remain preserved.
The same one-run stopping rules and original production chain apply; native-unit
and all production sources remain unchanged. No second build/run is authorized.


The single `native3214-r1` attempt is consumed. All five Go builds, typecheck,
SPA, local/remote init, reserve/uploads and original unit rendering completed.
The fixed native Core was active with its actual GetUnit/ExecStart/process
identity, and this transient Agent was active with the canonical socket/lock.
Normal credential and Node PATCH, Save and one Push reached a new Task:
`0d37734b20b3bd0481c07e9756ea6004`, first terminal `failed/upload/0`,
`deployment.upload_failed`, transferred bytes 0. No receipt or applied/confirmed
proof was obtained; no snapshot or later observation followed. Preserve this
new result without inferring the underlying upload cause or any old abort cause.

Actual outer wrapper3651041/entry3651084 closed 0/signal null at
07:12:12.543Z–07:18:25.667Z; tool session14096 independently measured exit 0.
These exits record completion of observation/cleanup, not Task success. Cleanup
stopped the actual new Agent/Core and restored all three changed originals;
fresh readback verified original files/keys/protected processes and inactive
services, no runtime parent/socket/lock or proof listeners, and both remote
service PIDs absent. All 25 recorded local PIDs exited. New remote root/before
and both local source/run directories remain; `first-native-result.json` and
`final-control.json` hold the exact outcome. No correction or second run follows.


PM3233 authorizes one separate normal SSH prerequisite attempt:

```sh
node tools/hy2-sudoku-proof/native.mjs .local/hy2-sudoku-native/native3226-r1
```

It uses only new `native3226-r1-source/`, `native3226-r1/` and remote
`/opt/pm15-2211-native3226-r1`, preserving all consumed earlier attempts.
After normal credential/Node PATCH, call bodyless test-ssh once. HTTP 200 must
report true dns/connect/auth/command. Only the existing 409 CONFLICT with
`ssh_trust_confirmation_required` permits the normal confirmation path: this
Node, exact remote endpoint and candidate algorithm/fingerprint must match
public host keys obtained by the same reserve over the original SSH channel.
Confirm exactly expected_version/endpoint/algorithm/fingerprint once, verify
the returned version and trust, then make one fresh test requiring 200 and
all four successful stages. Any other response or unknown stops dependencies.
There is no polling change, direct trust write, general retry or second Push.

The inventory records standard ssh-keygen SHA256 fingerprints of remote public
host keys; private keys remain at their original locations. The manifest adds
the actually adopted normal upload/auth/trust/startup sources and node-recovery's
corresponding calls. The original prepare/native-unit/agent-runtime/run/go-source
and production source are read-only. All original one-run source/outer/tool,
actual-stage recovery and protected-resource checks remain in force. This
prerequisite gap does not establish the old upload Task's underlying cause.


The single `native3226-r1` attempt is consumed. Builds, reserve/uploads,
normal unit rendering, real initial Core/Agent, credential and Node PATCH
completed. The sole initial test-ssh returned HTTP 500 / INTERNAL_ERROR,
request_id `275b293911b9211a289965fc622a81d0`, at 08:34:20.186Z.
It was neither allowed 200 nor the exact normal 409 challenge, so no confirm,
fresh test, Save, Push, Task, revision, receipt or snapshot followed. The
underlying SSH cause remains unknown; no further diagnosis or retry occurred.

Actual wrapper3766924/entry3766968 ran 08:27:51.526Z–08:34:26.656Z,
closed 1/signal null; invoking tool session67499 independently measured exit 1.
Cleanup stopped the actual new Agent/Core and restored the three changed files.
Fresh readback verified original file metadata/hashes, keys and protected
process identities, inactive/disabled original services, no runtime parent,
socket, lock or proof listeners, and remote service PIDs19566/19583 absent.
All 25 recorded local PIDs exited. Source44/entry/control/diffs/manifest and
raw HTTP/stages, binary identities, journals, result and control remain in the
two new private directories; remote root/before/node remain on the server.
This first result ends the interval; no second build/run or Push is authorized.
