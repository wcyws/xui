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
