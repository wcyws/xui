# Normal Draft JSON import material (#2240)

This runs the standard embedded SPA and `cmd/xpanel-controller` with real Chrome. It prepares one new local Controller database and persistent random SecretCodec key, uploads caller-owned original JSON files through the normal Xray confirmation, restarts the Controller and browser on the same DB/key, edits through the original Basic form/JSON texts, Saves and Compiles, then imports nullable lists and opens the existing read-only consumers. It does not run a Node, Core, Agent, SSH command or remote service.

The normal workflow and focused component/REST tests prove different things. Conditional Templates selectors, required references, explicit `__none__`, source/target resets and late-result/ABA/form invalidation are covered by the new focused component test using the real components. The browser workflow uses the actual embedded product/API/database. PM acceptance remains independent.

## Build and run

From the assigned repository root, with the existing Node/Chrome and Go1.27.1:

```sh
PATH=/home/capi/.local/go1.27.1/bin:$PATH web/build-production.sh
/home/capi/.local/go1.27.1/bin/go build -o .local/draft-json-import/setup docs/pm/PM14/workers/draft-json-import-materials/setup.go
task_uid=$(id -u)
task_gid=$(id -g)
task_node=$(command -v node)
task_parent_netns=$(readlink /proc/self/ns/net)
sudo -n --preserve-env=HOME,CODEX_HOME unshare --net -- \
  sh -eu -c '
    task_parent_netns=$1
    task_uid=$2
    task_gid=$3
    task_node=$4
    shift 4
    ip link set dev lo up
    export XUI_DRAFT_IMPORT_PARENT_NETNS="$task_parent_netns"
    exec setpriv --reuid="$task_uid" --regid="$task_gid" --init-groups \
      "$task_node" "$@"
  ' sh "$task_parent_netns" "$task_uid" "$task_gid" "$task_node" \
  "$PWD/docs/pm/PM14/workers/draft-json-import-materials/run.mjs" \
  --input /absolute/path/input.json \
  --expected /absolute/path/expected.json \
  --primary /absolute/path/primary.original.json \
  --nullable /absolute/path/nullable.original.json \
  --edits /absolute/path/edits.json \
  --root /absolute/path/new-independent-run-root \
  --setup /absolute/path/setup \
  --binary /absolute/path/web/xpanel-controller
```

`root` must not exist. Run the command as capi with its own HOME/CODEX_HOME. Root only creates the fresh Linux network namespace and enables loopback; `setpriv` returns the runner and its normal children to capi. No external interface, route or host SSH service is available. Before any setup mode or DB creation, the runner checks that the network namespace differs from the supplied parent identity, only loopback is present/up with loopback addresses/routes, and there are no TCP listeners. A failed check stops before fixture preparation. This uses the existing `sudo`, `unshare`, `ip` and `setpriv`; it does not change Controller configuration contracts, polling, credentials, SSH transport or product responses.

`--port` optionally chooses the loopback Controller port and must differ from both fixture SSHPorts. Otherwise HTTP and CDP use distinct candidates from 18080–18084 excluding those SSHPorts. These ports start free in the checked empty namespace. Chrome uses its own new profile for each process and its explicit CDP port; the original bounded readiness wait reads the actual `/json/list` endpoint. The runner records kernel network/interface/route/listener identity and selected ports in `network-isolation.json`, and verifies each Controller/Chrome PID has the runner's namespace and capi UID. Original shutdown and same-DB/key restart remain unchanged.

The runner removes inherited secret-key and HTTP/HTTPS enable/bind/port environment overrides in its own environment, then starts the unmodified Controller with the explicit generated key file and loopback transport in its canonical config. Polling still uses the real resolver/dialer; legitimate passwords and valid keys can attempt local TCP, but neither fixture SSHPort has an SSH listener and neither equals HTTP/CDP. This proves preparation for a central-only run, not Node/SSH authentication. It starts no custom HTTP application, SSH mock or alternate product route.

The runner does not create, overwrite or repair expected. It reads caller-supplied original bytes, stores copies/hashes inside the new private root and checks source hashes after the run. `setup --mode expected --expected ...` reads Document values through the existing Go types and keeps the remaining raw members. The runner reads all other constraints directly and losslessly from the original expected bytes; it does not consult product results or write an expected file. Both input and expected are prepared before execution. The public examples are Worker's own synthetic literals, separate from PM/provider/accepted inputs.

For the public example, prepare the three external upload/edit files once before running. This reads only public input, not expected or any result:

```sh
python3 - <<'PY'
from pathlib import Path
import copy, json
p = Path('docs/pm/PM14/workers/draft-json-import-materials')
f = json.loads((p / 'input.json').read_text())
r = Path('.local/draft-json-import/public-example-files')
r.mkdir(parents=True, exist_ok=False)
(r / 'primary.json').write_text(json.dumps(f['primary'], indent=2) + '\n')
(r / 'nullable.json').write_text(json.dumps(f['nullable'], indent=2) + '\n')
edited = copy.deepcopy(f['primary']['document'])
for inbound in edited['inbounds']:
    if inbound['id'] == f['edit_inbound_id']:
        inbound['tag'] = f['edit_tag']
(r / 'edits.json').write_text(json.dumps({
    'edit_inbound_id': f['edit_inbound_id'], 'edit_tag': f['edit_tag'],
    'invalid_texts': f['invalid_texts'],
    'restored_texts': {g: json.dumps(edited[g], indent=2)
                       for g in ['inbounds', 'outbounds', 'core', 'raw_patch']},
}, indent=2) + '\n')
PY
```

Pass these files to the runner and the public `input.json`/`expected.json`. PM instead supplies its own sealed literal fixture, documents, exact versions, raw files and explicit edit texts in one unique new root.

Before an authorized normal check, copy the authored input, expected, primary, nullable and edits bytes into a separate new private seal directory and record source/hash/mode (the Worker's first-interface run used mode 0400) while the chosen run root does not exist. Use those immutable external paths in the command above. The runner only copies and verifies those bytes; it never writes them. Keep the seal and every successful/failed run root at their original paths. The Worker's one first-interface check already passed with the prior material version. The SUP3980 material correction permits static/syntax/setup-build and an empty namespace preparation check only: no setup DB creation, Controller/Chrome launch or additional normal run. That prior pass does not verify this corrected startup; At this W delivery point, PM's independent normal proof was pending; the subsequent PM first complete independent passed result and its limits are recorded in the [current Task](../draft-json-import.md#首独立结果与到界接续建议sup3980).

## External input and expected interface

`input.json` uses the current Go-cased Node/Client/Binding entities and the six-field Draft JSON. It contains:

- `target`, `other`: `nodes.Node`; existing IDs/aliases/local host/SSHPort/CredentialID.
- `credential`: `ID`, `Name`, `Username`, `Kind`, `PlainSecret`. Kind accepts the existing Go `password` and `private_key` values; setup uses the normal SecretCodec encoding and repository Kind validation. The unchanged public example has a deliberately invalid synthetic private key and loopback port 1. It is an example, not a restriction on the caller's credential kind or secret. Network isolation supplies the no-SSH boundary for both kinds, without changing the caller's literal, key, endpoint or fixture.
- `initial_target`, `initial_other`, `primary`, `nullable`: complete six-field typed Draft carriers. Fixture setup explicitly initializes the first two with the existing repository, saves their Documents/versions, then fixes their provided CreatedAt/UpdatedAt/applied marker. Uploaded metadata remains source metadata and is never copied to target.
- `clients`, `bindings`: current complete Go-cased identities/relationships. Setup uses the existing Create/UpsertBinding repositories; their actual writer timestamps are captured in `before`, not substituted with guessed values.
- `a_marker`: `client_id`, `node_id`, `uplink`, `downlink`. The material writes the same nonzero totals into separate exact node/client scopes in a **new local fixture** using the existing Node `traffic_counters` schema inside this test DB. Cycle sum and last-raw totals are explicit fixture values derived from those totals; the boot string is `worker-local-fixture`. This is not real collection or Node A execution.
- `b_marker`: `client_id`, `uplink`, `downlink`, `version`. Preparation writes those totals into lifetime/cycle columns of current B usage. The watermark uses A's node/client/totals, and one immutable contribution-history fixture uses A's node and B's client/totals. All actual values are asserted in the first snapshot. `version` is preserved in the original input and the setup's `unconsumed` report; it has no current usage/history/watermark column and is explicitly **not consumed**. No business column or propagation rule is invented.
- `revision_id`: local immutable history fixture with initial Draft/identities and matching compiled Node ID. It is not a real compiled/applied Node configuration.

`edits.json` independently contains `invalid_texts` for all four groups, `edit_inbound_id`, `edit_tag`, and all four `restored_texts`. These are authored desired inputs, not values reconstructed from observed output. The runner selects that existing inbound and uses the original Basic tag input/Submit, checks the complete four local groups against the sealed edited Document before Save, then uses the original Save. No text overwrite can hide Basic Submit losing an unchanged field. After nullable import it explicitly restores array/Core/RawPatch text through the original textareas and Saves again.

For the two planned successful Compile stages, use the current compiler's inputs: `freedom` for the direct outbound, `decryption` and `flow` string fields without additional keys in every VLESS `protocol_config`, and Go-cased RAW/TLS arms. Import itself does not require Compile validity. The Worker's original extra VLESS literal was accepted by import but rejected by the existing compiler; its failed run and original sources remain in the private run root, separate from this corrected public example.

`expected.json` is read directly with lossless-json from its original bytes. `documents` contains complete typed `initial_target`, `initial_other`, `imported`, `edited`, `nullable`, `restored` values. The exact `versions` keys are `initial`, `after_primary_import`, `after_explicit_edit_save`, `after_nullable_import`, `after_restore_save`, mapped explicitly to those five target stages; missing keys never use a fallback or actual output. `metadata` uses `node_id`, `created_at`, `last_applied_revision`, `updated_at_rule`.

`compile` uses `required_fields`, `node_id`, `core_type`, `target_version`, `api_address`, `selected_client_id`, `stat_identity`, `inbound_id`, `outbound_ids`, `service_identities`, `relay_outbounds`, `nullable_before_explicit_restore_error`. The normal original fourteen fields, selected client/stat/inbound identity, outbound IDs and explicit source default route are checked. `service_identities` and `relay_outbounds` are original arrays; this fixture expects no members, and the actual null/[] provider boundaries are preserved in both full response bodies and `compileBoundaries`. `nullable_before_explicit_restore_error` is a string code. Optional nullable-before-restore failure is retained as an original expectation and reported untested when the prescribed workflow proceeds directly to explicit restoration; no additional Compile run is manufactured.

`cancel` is an object with `import_POST_count`, `DB_changes`, `local_text_changes`; `preserve` is an object with `other_draft`, `tables`, `node_A`, `applied`; `numeric_tokens` is an array. These constraints stay in the original lossless object, without projection to a string/count schema. All source bytes/hashes are preserved in the new root. The three preserve descriptions are strings and `tables` is a string array; the descriptions never weaken the fixed full-state preservation check. `cancel` values describe zero import POSTs, zero DB changes and zero changed local groups; a nonzero DB-change indicator fails this fixed contract. `numeric_tokens` is a string array of JSON number tokens. Tokens are checked in applicable original upload files and actual saved Document/version stages; a source metadata token is never required in target metadata. No PM private fixture is used to author the separate public example. Typed zero/omitempty/RawMessage semantics still use the existing encoding/json Document contract; Draft responses and exact versions are never re-encoded through JS Number.

## Evidence and limits

The private run root contains original source copies/hashes, setup/inspection argv/exit/stderr, the retained metadata/cancel/preserve constraints, applicable numeric-token evidence, unconsumed b_marker.version, whole schema/table/row/BLOB snapshots, the actual fourteen-field Compile bodies, original HTTP records, process IDs/exits, screenshots, Controller/Chrome logs and `result.json`. A failed run retains its root and source files, the failure phase, actual browser HTTP and a read-only failure-state snapshot when available, screenshot and process cleanup. Evidence or cleanup errors are recorded alongside the original error. It is never silently converted into success. Each successful confirmed Save changes only target Document/version/UpdatedAt; CreatedAt/applied, other Draft, identities/Bindings, A/B fixtures, revision/history, every other row/BLOB and complete schema are compared to `before`. Cancel compares the entire DB state and all four exact local texts.

Chrome may omit raw File POST data and evict no-store responses from its inspector cache. The material therefore also installs a passive native-fetch observer before loading the embedded page. It calls the same native fetch with the exact original arguments and returns its original Promise; it reads the original File and a clone of the actual response only for evidence. It does not replace requests, responses, controls, endpoints, product state or errors. Inspector read failures are recorded separately. This observer is not the component transport seam and cannot manufacture a passing product response.

The normal nullable step reads the actual Xray/Relay/two Copy, Certificates TLS targets and Templates source/target routes without invoking their mutations. Full conditional Templates selectors remain in `web/tests/DraftImport.component.test.mjs`. Save/Compile do not prove Node application, TLS-file existence, network effects or real traffic. Source JSON whitespace/map order/unknown untyped fields follow the existing typed persistence normalization; Sockopt's existing `any` numeric behavior is unchanged.

Focused verification commands:

```sh
/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/backup ./internal/controller/httpapi/recovery ./internal/controller/app ./internal/controller/httpapi -run '^(TestDraftImport.*|TestBuildControllerDraftImport.*|TestBuildRouter)$'
node web/tests/DraftImport.rest.test.mjs
node web/tests/DraftImport.component.test.mjs
npm --prefix web run typecheck
```

The standard production build above is also required. No whole-repository, old exporter/accepted or mask/Core network matrix is run.
