# Existing Binding presence PATCH proof material

PM3585 authorizes local material plus one separate read-only credential grant.
It does not authorize seed, Controller, Compile, Push, P0 or the normal runner.
The original154 source expired at `2026-11-01T16:00Z`; its refusal remains in
`run.mjs`. The old provider/setup/clone implementation and all original
receipts remain at Git `3c33f583` and their original private roots. New
canonical inputs are a distinct declared fixture, not an expiry extension or
an in-place conversion of old W211/212 or PM Cobalt history.

Only `README.md`, `prepare.go`, `run.mjs` are tracked changes. Each Worker uses
its own new input, complete expectations, codec/TLS and protected credential
references. Do not read PM input/expected/oracle/setup/DB-key/SSH private keys,
copy another Role's fixture, or generate expected by calling a Compiler.
Keep all original keys, refs, seals, roots, failures and successes in place.

## This Task's existing canonical resources

Public metadata declares A/B at Host `10.1.2.3`, Root SSH `43121/43122`, API
`127.0.0.1:43123/43124`, NodeID `pm04-2218-qual-a/b`. Each has its own server
pin, owner, FHS/DB/UDS/Agent/Core and namespace. Both owner records already
have `state_initialized/start_attempted=true`. Use their real CLI/UDS/Agent
and snapshot; never init/bootstrap again, copy A's DB/hostkeys/history, create
an A-side B-control clone, rebind or stop/rebuild canonical Agent/Core.

The existing marker belongs to PM's A namespace. Consume exactly
`http://[240e:39a:38b:9a0:7d4f:b3b9:d78f:bb87]:43125/qualification-3564`
and `pm04-2218-qualification-marker-3564`. The URI is independent of management
Node.Host and SSHPort. Do not build an IPv4 `/worker-proof` target or create,
restart or stop the marker. PM's A/B direct200 results prove network source
only; real official-client HTTP status/full body, P0 and traffic remain separate.
Normal proxy curl uses `--noproxy ''`; direct uses `--noproxy '*'`.

SSH consumes the owner's explicit Task key reference, each Node's declared
SSHPort, and the two original strict server pins. Disable default identity,
agent and ambient SSH configuration. `run.mjs` uses explicit `-F /dev/null`,
`-i`, `-p`, `IdentitiesOnly`, `IdentityAgent=none`, strict known_hosts and
public-key authentication. No old154 sudo/private-key/ECDSA/SSH22 dependency
is used on this path. Controller Nodes independently receive declared
`ssh_port` and `credential_ref`; credentials contain only protected local refs.

Before the one read-only grant, check only your Task's original key requests
and results. Generate once only if absent, recording start/result/count and
metadata. Unknown is not permission for another generation or authentication.
Give PM only your public key/fingerprint and protected private-file metadata.
After PM separately grants the installed key, each target gets one Root SSH
connection, with `xnode agent health --json` and `xnode snapshot --json` each
once; no extra remote command, SFTP, GET, mutation or service control. Retain
raw stdout/stderr/status, actual server pin, target relationships and closure.
Healthy management plus empty `running_config`, `source_unavailable` and
`no_live_window` is not F11/F12 or Binding success. Public-key installation is
not proof that the Worker consumed the credential. Hand back the connections
before continuing local material; do not infer normal-run authority.

## Independent input and static full14

Supply two Nodes and two Clients. Index0 is the edited Binding; index1 is the
independent canonical control. Include `resource_kind`, protected `ssh` refs,
`credentials[{id,username,private_key_file}]`, `controller_port`, fixed
`core_version:26.7.28`, and each Node's canonical metadata, `id/alias/host`,
`ssh_port/credential_ref`, typed Draft, business-port candidates, independent
quota/mode, existing ordered bindings, new artificial history and source refs.
Alias/management Host/SSHPort do not automatically change Compile14 or static
export Advertised/SNI. Native test transport addresses and ports must have
explicit fixture provenance; a candidate port is not an observed listener.

Typed P0 Draft keeps `schema_version:xui-draft/v1`, core/API, complete
inbounds/outbounds, RawPatch presence and all zero/null unused arms. RAW is
VLESS/None with typed/client `raw`; server Compile emits `tcp/tcpSettings`.
HY2 is version2/Hysteria/TLS with the real server-side TLS field projection.
Opaque `xray_user_stat_identity` differs from display email. Preserve complete
sockopt/final_mask/xmux/mux, model IDs/tags, identities and routing sources.
The sole original Compiler generates actual config; explicit Push is separate.

`expected.json` retains `initial/legacy/disable/repair/reenable/raw_only/empty`.
Every successful stage declares exact enabled/ordered `inbound_ids`,
`compiled[NODE_ID]`, `members[NODE_ID][INBOUND_ID]` and
`availability[NODE_ID][CLIENT_ID]`. Each complete compiled object contains:
`service_identities`, `relay_outbounds`, `node_id`, `core_type`,
`target_version`, `api_address`, `config`, `json`, `client_identities`,
`inbound_bindings`, `outbound_identities`, `warnings`, `validation`, `trace`.
Both config/json are full JSON objects; retain every nested value, map,
metadata, trace key/pointer, array order and null/empty distinction. A nil
slice/null, `findings:[]`, server/client wire spelling and selected membership
are independent provider expectations, not an observed PASS. SQL Frozen
serialization/Task phase are separate real store projections.

Freeze a new private input/full14/source/key-reference seal before CLI or
business output. Use your own different identities, UUID/auth/stat tokens,
quotas, histories, TLS paths and codec, with all changes explicitly sourced.
Reuse only your already-understood static carrier/provider shape; do not
mechanically copy PM values or regenerate a full historical index. The PM
owns its separate static envelope and independent expected values.

## Two artificial mapped prestates and four contributions

Each Node declares `mapped_history_source`, `mapped_scope_history` and
`original_state_ref`. Every mapped row explicitly has all nine fields:
`scope_type`, `scope_id`, `uplink_total`, `downlink_total`, `cycle_usage`,
`last_raw_uplink`, `last_raw_downlink`, `xray_boot_id`, `updated_at`.
Client IDs and inbound/outbound object IDs are original literals of this new
fixture; tags are not substitutes for IDs. Each field has independent manual
provenance. The Node aggregate is not reversible history. Cover the declared
Node inbound/outbound lanes while never zeroing/reducing existing Node state.
The existing Node's raw/boot/time remain untouched, not guessed or replaced
with the artificial mapped token/time. DB inode/owner stay original.

Declare `contributions` as two typed Node snapshots with two directional
Client observations each. All four Node-client baseline/source/time records
agree with their own mapped rows. Global Client lifetime is the sum of its two
explicit Node contributions, then the global cycle is independently declared.
`prepare` creates Client policies first, ingests all four contributions, and
only then sets global cycles in an explicitly authorized future Controller
preparation. Binding.enabled never supplies global B eligibility.

Material-only command, in a new private directory:

```sh
PRIVATE_PREPARER -mode node-history-material -root NEW_PRIVATE_MATERIAL -input DECLARED_INPUT
```

It reads no key, opens no DB, invokes no Compiler/Controller/Node/Core or SSH.
It writes each `NODE_ID-node-history-material.json` and corresponding future
seed script, plus `controller-history-material.json`. The scripts use only the
existing exact Node row and insert new mappings without overwriting rows;
record full before/after rows and retain original Node raw/boot/time. This
interval never executes those scripts or the Controller seed mode. Actual
mapped/TLS/Controller preparation still needs a later explicit owner interval.

## Future normal consumption and safe handback

Build current production binaries and this preparer in the owner's private
binary directory with the existing Go/Node toolchain; keep verified embedded
SPA and official26.7.28 source/digest. Local syntax/material compile/static
validation is not a normal run. Chrome/private Playwright/curl remain the
normal local consumers; no mock/no-op/cleared guard establishes qualification.

The normal runner consumes an already prepared Controller DB and existing
canonical endpoints. Before normal Controller immediate polling, both Node
mapped prestates/TLS and corresponding source/owner preparation must be
explicitly ready. It saves each real health/snapshot/owner before-image,
performs normal explicit trust and Draft Save/Compile, and performs an actual
B Push/Task/full applied receipt/central revision/native snapshot before its
independent positive control. A gets its own Push and canonical result. No
alternate Core unit or duplicated A Agent is used. RAW forwards are separate
real SSH connections to each target, with own local close receipts.

Each target's first explicit Push/P0 window has its own journal cursor and
complete first collector error record. Do not defer a native collection error
to the late B assertion. Preserve request/response/full HTTP body, local
client PID/healthy listener and source window. Independent management,
running revision, compiled membership and F11/F12 require their real proofs.

UI association stages remove only explicit unwanted entries from the current
ordered list. Repair removes only legacy; RAW-only removes HY2 while retaining
ordered RAW duplicates; empty removes all entries. Do not clear the list and
repeatedly checkbox.check, which loses duplicate entries. Each Save sends only
its PATCH field, preserves the other field/CreatedAt and independent identity/B
buffers, and adds no SSH/F12/Task/Compile/Push. Preserve same DB/key new PID and
browser six-field readback, explicit later Compile/Push, true SQL500 retained
input/no data/full rollback and remaining invalid/missing/other-final chain.

Whole-DB schema/table/column/value/per-cell typeof/BLOB snapshots stay complete.
`prepare -mode snapshot -root EXISTING_ROOT -output CAPTURE.json` opens only
`EXISTING_ROOT/controller.db` with SQLite `mode=ro` and uses the existing
consistent read transaction. It reads committed state, including the live WAL,
without production startup health writes, migrations or retries. Missing or
unreadable databases and actual read failures remain errors; the command does
not create a missing database. Other preparation modes keep their original
database-opening path. A later capture cannot replace an earlier missing window.
Every changed background row needs its actual Node/source/revision/window,
F11 directional watermark/delta/history/usage and F12 eligibility/receipt;
`exit0`, `workflow_complete` or a candidate difference does not establish
acceptance. Seed history remains separately labeled artificial.

Finally close only this run's local Controller/browser/clients/forwards, keep
all receipts/roots, and check each original canonical owner/DB inode/binaries/
Agent config. Preserve explicit Push's actual Core/current applied state for
PM handback; do not raw-rollback config, zero history, stop canonical services
or marker. The PM controls both owners and the authorized subsequent normal
restoration; the proof records actual retained product changes and closure.

Historical normal6 remains 24 cycles (1 unavailable+23 reconcile), with a
separate warning giving25 traffic log events. Its 39 DB snapshots/actual27
tables/per-cell types/BLOB, old25 report and failed/successful roots stay
unaltered. Neither old stages nor these materials complete the original
normal chain, independent Review, PM merge or Worker acceptance.
