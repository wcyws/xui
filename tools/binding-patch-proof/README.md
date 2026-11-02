# Existing Binding presence PATCH normal proof

The current interval prepares material only. The original 154 source expired
at `2026-11-01T16:00Z`; these scripts grant no resource or normal-run authority.
Keep the fixed endpoint/cutoff and all old roots until the PM explicitly defines
the next interval and verifies each Node's real management/F11/F12 provider.

Run the original Controller/embedded production SPA and normal background,
authenticated SSH/CLI/UDS/RunAgent, real systemd and official Xray 26.7.28.
The second Core consumes the other Node's complete original Compile as a
native control. One canonical Agent cannot prove a second Node's management,
traffic target or eligibility execution. Report an actual target mismatch to
the PM for resource coordination; do not claim that control as another Agent.

Each owner chooses/seals their input, expectations and persistent strict-base64 encoding of a 32-byte
codec key before running, with their own DB and absent remote child root.
Keep every old successful/failed root, input, expected, seal, key and before
image. The runner snapshots an already prepared Controller DB; it does not
seed that DB. Declared Node-local preparation follows the normal CLI init.
The PM uses its existing prepared DB/key/input/expectations without preparing
it again. The Worker consumes only its own same-Role sources.

`input.json` has exactly two `nodes` and two `clients`. Index zero is the
Binding being edited; index one is the independent control. Supply:

- `controller_port`, `remote_root`, `core_version` (`26.7.28`), `inbounds`
  (the two saved inbound IDs), `legacy` (ordered HY2/retired/RAW/RAW),
  `tls_server_name`, `tls_certificate_file`, `tls_key_file` beneath the new root.
- Each Node: `id`, `alias`, `host`, the actually present `raw_port`/`hy2_port`, `api_port`,
  `quota_bytes`, `usage_mode`; `bindings` holds explicit `client_id`, ordered
  `inbound_ids`, `enabled`. Supply `history` with `uplink_total`,
  `downlink_total`, `cycle_usage` for the canonical Node's explicit seed.
- Each Node's full typed `draft`: `schema_version:"xui-draft/v1"`,
  `core:{core_type,target_version,api_address}`, full `inbounds`, `outbounds`,
  `raw_patch:{present,value}`. Each inbound includes stable `id/tag/protocol`,
  `listen/port/default_outbound_id`, `protocol_config`, typed `transport`,
  `security`, `sockopt`, `final_mask`, `xmux`. RAW uses VLESS
  `protocol_config:{decryption:"none"}`, `transport:{Kind:"raw",Raw:{}}`,
  `security:{Kind:"none"}`. HY2 uses `protocol_config:{version:2}`,
  `transport:{Kind:"hysteria",Hysteria:{Version:2,UDPIdleTimeout:0}}`,
  `security:{Kind:"tls",TLS:{ALPN:["h3"],Certificates:[{certificateFile,keyFile}]}}`.
  The typed freedom outbound includes `id/tag/protocol:"freedom"`,
  `freedom:{domain_strategy:"UseIPv4"}`, `sockopt`, `xmux`, `mux`.
  Preserve the owner's complete typed values; zero-valued unused arms follow
  the existing Go types, not a different draft or server-JSON generator.
- Each Client: `id/name/email/vless_uuid/hy2_auth/xray_user_stat_identity`,
  `quota_bytes`, `policy_enabled`, `expires_at` (explicit null when absent),
  `history:{node_id,source,uplink_total,downlink_total,cycle_uplink,cycle_downlink,updated_at}`.
  `history_setup` describes the explicit prior Node/client history source.
  Seeded values are fixture setup, never observed traffic. Global B eligibility
  comes from B policy/ledger, independently of `Binding.enabled`.
- `proof:{owner,control_unit,marker_port,marker_body,socks_port,raw_forward_ports,
  b_buffer_quota,identity_buffer_name}`. `owner` is `worker` or `pm`,
  `control_unit` is `xui-binding-patch-OWNER-control.service`, and the two
  `raw_forward_ports` are unused local authenticated SSH loopback forwards.

## Artificial complete scope preparation (not a normal run)

The canonical Node additionally declares `mapped_history_source` and
`mapped_scope_history`. Each row explicitly contains all nine SQLite fields:
`scope_type`, `scope_id`, `uplink_total`, `downlink_total`, `cycle_usage`,
`last_raw_uplink`, `last_raw_downlink`, `xray_boot_id`, `updated_at`.
Use the original Client IDs and typed inbound/outbound object IDs, not tags
in place of IDs. Cover every original mapping once. Declare each value's
artificial source, direction/cycle allocation, raw baselines, boot marker and
time in the owner's new material directory before any product output.

Node aggregate lifetime is not reversible history. One artificial choice may
put inbound lane `211` on the original RAW scope and outbound lane `212` on
the original freedom scope, with cycle `101` explicitly allocated; declare
the other inbound and each Client independently. Preserve the original
nonzero Node and every old input/expected/key/setup/seal. Do not call the new
allocation historical recovery or treat artificial Client baselines as traffic.

Build the preparer into a new private directory, then generate material only:

```sh
PRIVATE_PREPARER -mode node-history-material -root NEW_PRIVATE_MATERIAL -input DECLARED_INPUT
```

This mode reads no key, opens no DB and invokes no Compiler/Controller/Node/Core.
It writes `node-history-material.json` and `node-history-seed.py`. The latter
takes an already existing, isolated Node DB path; it retains the original
Node seed operation, inserts complete mapped rows without overwriting rows,
and returns a nine-field before/after preparation receipt. Local checks use
only a new artificial SQLite state with the real counter DDL. An input copied
from normal6 still has its old root/expired endpoint and is **not run-ready**.

The normal runner now opens a journal cursor before its first explicit Push,
checks the actual first `ERROR NODE_TRAFFIC_CYCLE` during existing Task polls
and before/after first target P0 requests, and saves the complete original
journal window plus the first error before later Save stages or the late B
assertion. The watcher ends after that initial target window; it adds no P0
probe, retry or production behavior. The original `finally` recovery remains.

The original normal6 journal has 24 cycle entries: one initial unavailable and
23 `node_reconcile` errors. A separate `NODE_TRAFFIC_UNAVAILABLE` warning made
25 traffic log events; preserve the old report and journal, and put the count
correction in a separate source receipt. Its 39 whole-DB snapshots each retain
the actual 27 tables, schema, declared columns, per-cell `typeof` and BLOB hex.
Index original setup seed, field Save, zero-write Compile, Push Task/applied,
normal observations and SQL-trigger fault windows separately. SQL Frozen JSON
and Task status/payload are the store providers' representations; the public
14-field Compile response is a separate projection. Preserve both original
bytes and source mappings; material checks prove neither normal traffic nor PM
acceptance.

The marker listens on `0.0.0.0:proof.marker_port` on the same authorized VM.
Its HTTP target is `http://nodes[0].host:proof.marker_port/worker-proof`
(currently `154.36.144.141`); this address must actually reach that marker.
Xray 26.7.28's default freedom rule blocks private destinations, including
loopback, for VLESS/Hysteria, so a loopback HTTP target is not a positive
control with the original Draft. Keep that Draft and its full Compile unchanged.
Before proxy requests, direct curl uses `--noproxy '*'` and must return HTTP200
with the complete declared `marker_body`. Proxy curl uses `--noproxy ''` and
the original SOCKS client, whose RAW upstream still uses authenticated SSH
loopback forwarding. Record the exact curl arguments, HTTP status and full
body. Stop on the first failed prerequisite; do not substitute another host.

`expected.json` supplies `initial/legacy/disable/repair/reenable/raw_only/empty`.
Every successful stage has `enabled`, exact ordered `inbound_ids`,
`members[NODE_ID][INBOUND_ID]` (Client IDs), `availability[NODE_ID][CLIENT_ID]`
(allowed `raw`/`hy2`), and `compiled[NODE_ID]`. Each `compiled` is the owner's
complete static HTTP data object, with all nested values in these 14 fields:
`service_identities/relay_outbounds/node_id/core_type/target_version/api_address/config/json/client_identities/inbound_bindings/outbound_identities/warnings/validation/trace`.
Both `config` and `json` are JSON objects. Preserve array order, null versus
empty values, maps, every trace pointer and metadata. Declare these objects
from the personally read provider contracts before running; do not call a
Compiler to build expected or derive it from actual output. The runner directly
compares the complete object. `legacy` instead declares the ordered retired
reference and original enabled-unknown-inbound failure.

Local requirements: existing Go/Node toolchain, Chrome, curl and the installed
private Playwright module. Build current production binaries and the preparer
into the owner's private binary directory. Reuse verified current embedded
SPA assets, or use the repository's existing SPA build/embed staging process.
Remote requirements: the supplied Debian host, original authorized root SSH,
systemd, Python3, openssl, curl. Consume the two original sup3348 provider files
and exact sudo/key/known-host/algorithm; never print or change the original key.
For a new Worker DB only, the key can be read through a restricted pipe:

```sh
set -o pipefail
/usr/local/go/bin/go build -o "$BINS/prepare" ./tools/binding-patch-proof
sudo -n -- cat "$AUTHORIZED_KEY_FILE" | "$BINS/prepare" -root "$RUN" -input "$INPUT" -key "$CODEC_KEY" -ssh-key /dev/stdin
node tools/binding-patch-proof/run.mjs "$RUN" "$INPUT" "$EXPECTED" "$BINS" "$PLAYWRIGHT_MODULE"
```

The startup order is fresh canonical seven-object/unit/inbox/port prestate;
new canonical Agent/config/NodeDB; original Core install; real preparer
`-mode bind-core -root REMOTE -core-binary INSTALLED_BINARY -core-config CANONICAL_CONFIG`
(calls `install.NewUnitInstaller().BindXrayService`, no Controller DB or
start/enable); normal Controller immediately polling; explicit observed-trust
confirmation and Draft Save/Compile; full other-Core controls; explicit Push.
Only branches actually present in each Node’s Draft are consumed; an absent
branch creates neither a client nor a negative case. Every official client
must be running/listening before positive or negative checks. Other-Core/identity controls execute before the target. Repair removes
only retired entry 2, preserving the remaining order/duplicate/false. Each
successful field Save reopens the same DB/key in a new Controller PID/profile
and compares all six Binding fields. Save does not trigger Compile/Push.

Whole schema/table/column/type/BLOB snapshots and complete differences are
retained at each operation. Each table's `storage_types[row][column]` records
actual SQLite `typeof` beside the same captured value, independently of the
declared column `types`; integer and real remain distinct when JSON renders
the same number. Differences retain both row-aligned type matrices.
Candidate background tables are recorded as
unverified; the runner's workflow index keeps `completed:false` and
`background_verified:false`. Before claiming completion, the owner must prove
**each changed row** from actual poll/raw target/management health, directional
watermarks/contribution history/usage deltas and B eligibility/F12 receipts,
with exact old-history preservation. Unknown/candidate/runner exit 0 is not
PASS. Do not use Binding.enabled as B eligibility or silently accept another
Node's canonical-Agent response. The real UI AFTER UPDATE SQL500/no data,
retained inputs/full rollback and supplementary original SQLite cause are
separate evidence.

The original Push inbox is temporarily bound to the new owner's inbox; its
underlay and existing contents remain intact. Restore touched seven bytes,
unit states and original inbox mount, close own marker/client/tunnel and return
execution ownership with fresh evidence. All roots and before-images remain
in place. A first positive control failure preserves the original error and
same-window minimal diagnostic, then returns to the PM; no automatic second
correction run. The fixed 16:00Z cutoff starts no new source/run and creates
no timer, extension, lease or expiry cleanup.
