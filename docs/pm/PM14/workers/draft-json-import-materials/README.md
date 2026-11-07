# Normal Draft JSON import material (#2240)

This runs the standard embedded SPA and `cmd/xpanel-controller` with real Chrome. It prepares one new local Controller database and persistent random SecretCodec key, uploads caller-owned original JSON files through the normal Xray confirmation, restarts the Controller and browser on the same DB/key, edits through the original Basic form/JSON texts, Saves and Compiles, then imports nullable lists and opens the existing read-only consumers. It does not run a Node, Core, Agent, SSH command or remote service.

The normal workflow and focused component/REST tests prove different things. Conditional Templates selectors, required references, explicit `__none__`, source/target resets and late-result/ABA/form invalidation are covered by the new focused component test using the real components. The browser workflow uses the actual embedded product/API/database. PM acceptance remains independent.

## Build and run

From the assigned repository root, with the existing Node/Chrome and Go1.27.1:

```sh
PATH=/home/capi/.local/go1.27.1/bin:$PATH web/build-production.sh
/home/capi/.local/go1.27.1/bin/go build -o .local/draft-json-import/setup docs/pm/PM14/workers/draft-json-import-materials/setup.go
node docs/pm/PM14/workers/draft-json-import-materials/run.mjs \
  --input /absolute/path/input.json \
  --expected /absolute/path/expected.json \
  --primary /absolute/path/primary.original.json \
  --nullable /absolute/path/nullable.original.json \
  --edits /absolute/path/edits.json \
  --root /absolute/path/new-independent-run-root \
  --setup /absolute/path/setup \
  --binary /absolute/path/web/xpanel-controller
```

`root` must not exist. `--port` optionally chooses the loopback Controller port; otherwise the material selects an available local port. Chrome uses its own new profile and debugging port for each process. The runner removes inherited secret-key environment overrides in its own environment, then starts the unmodified Controller with the explicit generated key file in its canonical config. It starts no custom HTTP application or alternate product route.

The runner does not create, overwrite or repair expected. It reads caller-supplied original bytes, stores copies/hashes inside the new private root and checks source hashes after the run. `setup --mode expected --expected ...` reads the original expected documents through the existing Go types and returns that typed value for comparison; it does not consult product results or write an expected file. Both input and expected are prepared before execution. The public examples are Worker's own synthetic literals, separate from PM/provider/accepted inputs.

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

## External input and expected interface

`input.json` uses the current Go-cased Node/Client/Binding entities and the six-field Draft JSON. It contains:

- `target`, `other`: `nodes.Node`; existing IDs/aliases/local host/SSHPort/CredentialID.
- `credential`: `ID`, `Name`, `Username`, `Kind: "private_key"`, `Secret`: a deliberately invalid synthetic key. Preparation encrypts it with the new real SecretCodec; normal polling fails parsing before dial. The example points to loopback port 1. No SSH availability, authentication or Node proof is claimed.
- `initial_target`, `initial_other`, `primary`, `nullable`: complete six-field typed Draft carriers. Fixture setup explicitly initializes the first two with the existing repository, saves their Documents/versions, then fixes their provided CreatedAt/UpdatedAt/applied marker. Uploaded metadata remains source metadata and is never copied to target.
- `clients`, `bindings`: current complete Go-cased identities/relationships. Setup uses the existing Create/UpsertBinding repositories; their actual writer timestamps are captured in `before`, not substituted with guessed values.
- `a_marker`: `UplinkTotal`, `DownlinkTotal`, `CycleUsage`, `LastRawUplink`, `LastRawDownlink`, `BootID`. This is a **new local fixture row** in the existing Node `traffic_counters` schema, placed in the test DB. It is not real collection or Node A execution.
- `b_marker`: `ClientID`, `QuotaBytes`, `LifetimeUplink`, `LifetimeDownlink`, `CycleUplink`, `CycleDownlink`. Setup writes local independent B-policy/usage/watermark fixtures.
- `revision_id`: local immutable history fixture with initial Draft/identities and matching compiled Node ID. It is not a real compiled/applied Node configuration.

`edits.json` independently contains `invalid_texts` for all four groups, `edit_inbound_id`, `edit_tag`, optional `edited_texts`, and all four `restored_texts`. These are authored desired inputs, not values reconstructed from observed output. The runner selects that existing inbound and uses the original Basic tag input/Submit, then the original Save. After nullable import it explicitly restores array/Core/RawPatch text through the original textareas and Saves again.

For the two planned successful Compile stages, use the current compiler's inputs: `freedom` for the direct outbound, `decryption` and `flow` string fields without additional keys in every VLESS `protocol_config`, and Go-cased RAW/TLS arms. Import itself does not require Compile validity. The Worker's original extra VLESS literal was accepted by import but rejected by the existing compiler; its failed run and original sources remain in the private run root, separate from this corrected public example.

`expected.json` contains complete typed `documents` for `initial_target`, `initial_other`, `imported`, `edited`, `nullable`, `restored`; exact int64 `versions` for those stages; target `metadata` (`NodeID`, `CreatedAt`, `LastAppliedRevision`, `UpdatedAtRule`); `compile` with the original fourteen fields, explicit Node/Core/version/API, expected inbound/outbound tags and Client IDs plus independent service/relay mapping counts. `cancel` and `independent` describe the fixed preservation rules. Typed zero/omitempty/RawMessage semantics use the existing encoding/json contract. No JS Number re-encoding is used for Draft responses or exact versions.

## Evidence and limits

The private run root contains original source copies/hashes, setup/inspection argv/exit/stderr, whole schema/table/row/BLOB snapshots, the actual fourteen-field Compile bodies, original HTTP records, process IDs/exits, screenshots, Controller/Chrome logs and `result.json`. A failed run retains its root and source files; it is never silently converted into success. Each successful confirmed Save changes only target Document/version/UpdatedAt; CreatedAt/applied, other Draft, identities/Bindings, A/B fixtures, revision/history, every other row/BLOB and complete schema are compared to `before`. Cancel compares the entire DB state and all four exact local texts.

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
