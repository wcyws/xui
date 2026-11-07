# Saved Draft JSON/YAML normal materials (#2244)

These six files run the real embedded Controller SPA in Chrome. The public input and complete expected Document were independently authored from the static typed declarations before the product run. They are separate from all PM private fixtures. A successful Worker run is a delivery; PM independent acceptance remains separate.

The one chain uses a new full-schema SQLite DB and persistent key with a legitimate saved Node and a synthetic encrypted unusable private-key credential required by its FK. Final rich configuration is written only by the normal four textareas and one real Save/PATCH. It then edits all four texts, including invalid raw_patch, opens the actual Basic dialog and changes the tag without Submit. Real JSON and YAML buttons download fixed attachments; each download preserves the exact four texts and dialog and the complete schema/table/row/BLOB snapshot. Controller/Chrome exit and reopen with the same DB/key, different PIDs and profile, without another Save, and download both formats again.

`input.json` uses `node_id`, `node_alias`, `initial_draft_version` (decimal string), `initial_created_at`, `initial_updated_at`, `initial_last_applied_revision`, complete `document`, four string `unsaved_texts`, and `unsaved_form={inbound_id,tag}`. `expected.json` requires exactly `node_id`, `expected_saved_version` (decimal string), `created_at`, `initial_updated_at`, `last_applied_revision`, complete typed `document`, `unsaved_texts`, `unsaved_form`, and `rules`. Metadata is UTC RFC3339Nano. The fixture applied marker is an opaque saved value and does not claim application.

`rules` is a JSON object whose values may include structured JSON values; it does not require all values to be strings.

The complete static Document contains default/null/empty/inactive/nested arms, embedded outbound fields, custom XHTTP number/string ranges, WireGuard base64, int64/uint64, raw integers beyond 64 bits, long decimals and exponents beyond float64, quoted-looking strings, and repeated ordered elements. The verifier compares all six fields and the full tree using Python int/Decimal. ruamel pure YAML1.2 compose preserves scalar text and never constructs float values. The existing earlier JSON decoder/omitempty/default behavior remains the baseline; export does not recover unknown authored fields or earlier `TCPFastOpen any` rounding.

Build from the assigned repository as capi (use an installed Go version satisfying current dependencies, without changing the module's Go directive):

```sh
mkdir -p .local/draft-yaml-export/checks
PATH=/home/capi/.local/go1.27.1/bin:$PATH GOMAXPROCS=2 bash web/build-production.sh
/home/capi/.local/go1.27.1/bin/go build -o .local/draft-yaml-export/setup docs/pm/PM14/workers/draft-yaml-export-materials/setup.go
python3 -m venv .local/draft-yaml-export/ruamel-venv
.local/draft-yaml-export/ruamel-venv/bin/pip install ruamel.yaml==0.19.1
```

`web/build-production.sh` performs npm ci/build, stages the production SPA in its normal ignored embed directory and builds `web/xpanel-controller`. Keep its stdout/stderr/exit, source commit and binary/SPA hashes. Setup `--mode setup --input ... --root ... [--node-port 1] [--key-file ...]` creates only the new DB/key/Node/credential/EmptyDocument and initial metadata; it does not generate expected output or Save the rich Document. `--mode snapshot --root ...` opens that DB read-only, sets query_only, and observes every schema object/table/row/BLOB. Only setup's ordinary credential/Node preparation is a fixture write.

Freeze input and expected bytes outside the new run root before starting. An optional caller-owned `--key-file` supplies an already fixed strict Base64 32-byte key; otherwise setup creates one new key and both Controllers consume it. `run.mjs` requires all `--input`, `--expected`, `--root`, `--setup`, `--binary`, `--python` flags. `root` must not exist. Paths are absolute. The same runner accepts independent PM fixtures with the complete schema above, without reading any PM-private directory itself.

Start in an unnamed network namespace using the directly reused accepted JSON import preparation. Root only creates isolation/enables lo; the runner and actual Controller/Chrome run as capi with capi's own environment:

```sh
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
    export XUI_DRAFT_YAML_EXPORT_PARENT_NETNS="$task_parent_netns"
    exec setpriv --reuid="$task_uid" --regid="$task_gid" --init-groups "$task_node" "$@"
  ' sh "$task_parent_netns" "$task_uid" "$task_gid" "$task_node" \
  "$PWD/docs/pm/PM14/workers/draft-yaml-export-materials/run.mjs" \
  --input /absolute/path/fixed-input.json \
  --expected /absolute/path/fixed-expected.json \
  --root /absolute/path/new-public-run-root \
  --setup "$PWD/.local/draft-yaml-export/setup" \
  --binary "$PWD/web/xpanel-controller" \
  --python "$PWD/.local/draft-yaml-export/ruamel-venv/bin/python"
```

Before the first setup/DB, the runner checks a different parent namespace, lo-only links/addresses/routes, zero original TCP listeners and capi HOME. HTTP=18080, CDP=18081 and fixture SSHPort=1 differ. Each actual Controller/Chrome PID is checked for UID and namespace. Original polling, requests, responses, resolver/dialer and product errors stay in effect. It creates no SSH listener, Node, Core/Agent, Compile, Push, VM or NAS activity. Inherited Controller secret and transport environment overrides are removed only in the runner environment so the explicit config/key are authoritative.

CDP events and raw read errors are retained. The directly reused passive native-fetch observer calls the exact original arguments and returns the exact original Promise. It only clones real responses into base64 evidence bytes; real page/REST original Blob still causes the attachment download. Actual files must equal actual HTTP bytes, and same-format files must match after restart. No response is fabricated and no API route is stubbed.

`verify.py --input ... --expected ... --root ...` can independently reread the completed raw proof. The run root preserves immutable source copies/hashes, actual setup/inspection commands/stdout/stderr/exit, production binary hash, initial/saved and every download-window full snapshot, four attachment directories, HTTP body bytes/headers and inspector errors, exact texts/form/DOM/screenshots, native requests, Controller/Chrome logs, four PID exits and cleanup. `verification.json` contains complete checks and actual hashes. Failure retains the original phase/error, originals, failure UI/HTTP/full snapshot when available and cleanup errors in `result.json`; runner exit alone is not proof.

Initial fixture setup now writes `setup-fixture.stdout.txt`/`setup-fixture.stderr.txt`; the initial snapshot keeps `setup.stdout.txt`/`setup.stderr.txt`, with command labels unchanged. In the original Worker public run, the snapshot overwrote the fixture setup logs; the original fixture stdout cannot be recovered. That run and its evidence remain unchanged, and these material corrections have only source/syntax checks, with no normal rerun.

After the wrapper exits, record its actual exit and verify every child PID is absent and the original host namespace is unchanged. The unnamed namespace is released when its last process exits; it is not registered persistently. Preserve all run roots, keys, original fixtures and failures at their original paths. This Worker interval permits one normal run; report its first failure before any second normal run/root/key is considered.

Focused checks are limited to this change:

```sh
/home/capi/.local/go1.27.1/bin/go test ./internal/controller/backup ./internal/controller/httpapi/recovery ./internal/controller/app -run DraftExport
npm --prefix web run typecheck
node web/tests/DraftExport.component.test.mjs
```

Initial Worker implementation only: production directly calls original F05 JSON/one WithTx/GetTx, fixed yaml.v3 v3.0.1 Node parse/emit with only block-style and exact numeric tag adaptation. JSON bytes and REST Blob remain original. The existing download units retain 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`/GPL source comments. Materials reuse the public JSON export setup/four-text Save/download and accepted JSON import namespace/CDP/native-fetch/full snapshot/process units. The independent parser reuses the public #2243 pure-compose unit. Complete fixed/fresh source/version selection is recorded in the parent Task and PM14 Reference notes, without changing shared Reference pins. Current repaired source and limits follow the [Task](../draft-yaml-export.md) and [Reference adoption notes](../../REFERENCE_NOTES.md).

Initial Worker public normal result (original input and product version only): the one run at assigned `.local/draft-yaml-export/public-normal-01/` passed on 2026-11-07. One Save produced exact version `9007199254741018`. Four actual downloads matched original HTTP bytes; JSON was 11747 bytes with SHA256 `55f00bde801d021021327f3a8d8e0aee4c56170226d99f94066ed3ec10580d68`, YAML 18956 bytes with SHA256 `55617b4e19aa4b4ad2ae7680e923a84da983bf3265a27a09fa915b136342e678`, identical again after restart. Independent full typed/raw/null/presence/list/metadata comparison, complete four-text/unsubmitted dialog preservation and each 63-schema-object/28-table/row/BLOB window passed. All four Controller/Chrome PIDs exited 0; host checks found no retained isolated-namespace process/listener and the original host namespace was unchanged. Immutable seal hashes remained unchanged. Exact commits, binary/source hashes and original focused failure/correction are recorded only in the parent Task's Worker delivery section and this run's receipts. This is Worker delivery; PM independent acceptance remains pending.
