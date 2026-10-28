# GECKO native normal-product proof

Run from the assigned product worktree. This runner receives the caller's
independently sealed **complete** input and native expected JSON; it never
builds the native expectation from an export response. Use a new run directory
under that worktree's `.local/hy2-gecko-native/` for every attempt. Keep failed
runs and original input/expected/seals. The runner refuses an existing root.

Requirements: Linux amd64, Go at `/usr/local/go/bin/go`, Node/npm, curl, unzip,
Python 3, proot, and Google Chrome at `/usr/bin/google-chrome`. Use this task's
fresh dependencies, not historical private proof directories.

```sh
node tools/hy2-gecko-proof/run.mjs deps
/usr/local/go/bin/go test ./internal/controller/export ./internal/controller/httpapi/export
node tools/hy2-gecko-proof/run.mjs test-ui
node tools/hy2-gecko-proof/run.mjs run INPUT.json EXPECTED.json .local/hy2-gecko-native/r1
```

`deps` installs the locked Web dependencies and Playwright 1.64.0, downloads the
fixed official Xray 26.7.28 Linux amd64 release, verifies its ZIP SHA256
`8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`, and records
version/proot evidence. `install-core` verifies an already downloaded ZIP.
Neither mode consumes a previous DB, certificate or secret key.

For PM's original, different Bamboo input, after integrating the Worker commit:

```sh
node tools/hy2-gecko-proof/run.mjs deps
node tools/hy2-gecko-proof/run.mjs run \
  .local/hy2-gecko-native/pm/independent/input-v2.json \
  .local/hy2-gecko-native/pm/independent/expected.json \
  .local/hy2-gecko-native/p1
```

PM uses the original sealed 332xx ports. Worker uses 331xx. The runner checks
all declared ports before launch, starts only its new Node/Controller/Core,
and records precise PIDs and cleanup. No default port, protocol version, Tag,
identity or hostname is supplied to a missing business field.

The input contract is the two already assigned independent fixtures:
`fixture_id`, `node_id`, `node_alias`, one complete snake_case `client`,
`ports.{ssh,controller,api,hy2,socks,marker}`, complete `sources.{x,y}` typed
Draft Documents, `manual_endpoint.{host,port,server_name}`, `runtime_rule`, and
`payloads.{first,restore}`. Expected JSON supplies `fixture_id` and the two
independent complete `configs.{applied_x,saved_y}` literals. Native settings,
transport and TLS versions must be present in the source Documents before run.

Only declared runtime facts are resolved: fresh certificate/key file tokens,
leaf DER SHA256 pin token recorded **before export**, the fixture's explicit
loopback Freedom final rule allowing its TCP marker, and a 32-byte key if the
fixture declares generation instead of supplying one. A second temporary ZIP
Client is explicitly derived and sealed in `runtime-seed.json` before DB
creation; it has independent UUID/auth/stat identity and uses normal Client,
Binding and policy interfaces. Primary identity and native expected stay exact.
`document-wire` decodes/encodes through the existing `drafts.Document` before
Save, making its existing zero fields explicit for full readback comparisons;
it does not add a protocol version or Tag, or inspect exporter output.

The run uses the normal production Controller with only a local Go overlay
for the built embedded SPA, the normal DB/migrations/identity-policy providers,
normal browser Draft controls, normal explicit Deployment Push, real local
SSH/SFTP, the original CLI/Unix socket Agent, and the fixed official Core.
Only the service-command bridge/proot supplies isolated systemd-style process
control and config paths. This proves product Save/Compile/Push/Agent/Core;
it does **not** prove host systemd or Bootstrap installation. Chrome starts
inside the run root with relative `TMPDIR=t` to keep its Unix socket short.

Completion is `product-proof.json` plus original artifacts and `cleanup.json`:

- Save full X, reopen the same DB/key with new Controller/browser, Compile,
  then explicitly Push and retain the successful applied Task/revision receipt.
- Normal Clients hostname-binding native response, full preview and download
  Blob have identical bytes, including UTF8 credentials/mask and original
  integer or range string. Standard URI is null with its native-only reason.
- Official Core config-test/run consumes the **unmodified original Blob**.
  SOCKS upload reaches the loopback marker and returns its full echoed payload.
  Changed-only client PSK fails without a new marker request; original-file
  restoration succeeds and original SHA256 stays unchanged.
- Push X then Save-only Y: applied still uses X; saved_draft uses complete Y
  and reports unapplied. Manual endpoint behavior remains explicit.
- raw/base64 remain unsupported; an actual disabled current Binding remains
  blocked/null and is restored only through its normal explicit Binding action.
- Two Clients are added in the same SPA's temporary collection. The ZIP
  response/preview/download and extracted inner native bytes agree. A mixed
  native/raw request has no whole ZIP while retaining per-Client diagnostics.

Each external command preserves command/exit/stdout/stderr; browser responses
and requests, original inputs/expected, DER pin, downloaded native/ZIP bytes,
Node/Core/service logs, payloads, marker events and failure screenshots remain
in the new run root. A failed attempt is not an applied or delivered result.
