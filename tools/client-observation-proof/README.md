# Client B observation proof

Run from the assigned checkout. The input and derived literal oracle are saved
before any database or Node action. Change the input IDs, UUID, future UTC
nanosecond expiry and positive quota for an independent run. Historical 7/11
contributions are explicitly prepared fixtures; positive runtime confirmation
comes only from an actual successful Apply and original Node snapshot stdout.

Existing requirements: Go at `/usr/local/go/bin/go`, Node, Python SQLite,
`npm ci` from the unchanged `web/package-lock.json`, Chrome at
`/opt/google/chrome/chrome`, an existing Playwright module and the pinned official
Xray 26.7.28/5ca6f4b binary. Pass the actual Playwright module and Core paths.
`sudo -n` is needed for the private CLI chroot. No dependency manifest changes.

```sh
node tools/client-observation-proof/run.mjs \
  --input tools/client-observation-proof/input.example.json \
  --root "$PWD/.local/client-observation-worker/run-new" \
  --key "$PWD/.local/client-observation-worker/run-new/secret.key" \
  --core /work/xui/.local/pm08-n04-f07-1524/xray \
  --browser /work/xui/.local/worker-pm09-node-latest-details-2011/deps/browser/node_modules/playwright/index.mjs

PATH=/usr/local/go/bin:$PATH go test \
  ./internal/controller/traffic ./internal/controller/httpapi/traffic \
  ./internal/controller/httpapi ./internal/controller/app \
  -run 'Test(ClientObservation|ObservedClientB|BuildRouter|BuildController|GetClientEligibility)' -count=1
node tools/client-observation-proof/tests.mjs
npm --prefix web run typecheck
```

Use a fresh run root and new key path inside this checkout's `.local`.
The normal controller build and observation build both use the original
`cmd/xpanel-controller`, BuildController, StartController, embedded production
SPA and default scheduler. `observe.py` creates private overlays of Go's SQL
execution entry points and shared SSH Run, adding only append-only stack/time
logging. It does not replace a provider, change a result or disable polling.
The normal binary is also executed with HTTP and a new browser at the end.

The Node helper reuses the accepted local SSH/SFTP and isolated system-manager
helpers from `internal/controller/app/center_push_integration_test.go` at
4c30039b. Actual SSH commands execute original CLI/UDS/RunAgent/official Core.
The original unit writer needs an initially absent `/etc/systemd/system/xray.service`
under the existing test lock; an existing unit is preserved and blocks this
proof. The test-owned unit is removed before releasing the lock. The isolated
manager starts/stops only this run's Core and never contacts the host daemon.
This proves the minimal Apply/observe lineage, not host systemd, Bootstrap,
external network traffic or the old accepted recovery matrix.

After the first positive default poll, the private Node producer exits. Reads
therefore prove persisted history while the original Controller scheduler keeps
running and records genuine unreachable Node diagnostics. GET stack records
must contain SQL queries only; complete schema and all 16 tables with column
names, typed integer values and exact BLOB hex are compared before and after
reads. Default polling's SQL/SSH records and full before/after snapshots remain
separate. No table is excluded.

`db.py fail/recover` temporarily renames the real observation table and explicitly
restores it. HTTP failure has no data and the driver also records the actual
SQLite cause. The browser independently exercises failure and explicit refresh
recovery, preserving an unsaved identity edit. This happens only in the fresh
proof database. Same key/new process/browser retains original observed/received
times while read times change.

SQLite's explicit rename/recovery quotes the table name in its stored CREATE
TABLE SQL. The full snapshots retain that DDL text change; columns and values
are restored. Each individual GET before/after comparison still requires exact
schema and all-table equality.

Inspect `oracle.json`, `producer-source.json`, original `raw-*.json`,
`persisted-raw.json`, `*-proof.json`, complete database snapshots,
`browser-*.json/.txt/.png`, `actual-read-cause.log`,
`default-polling-classification.json`, `normal-read.json` and `executions.json`.
The original raw can contain private Node paths/IDs; keep these materials in
`.local` with their retained owner/mode. Summary files are not replacements for
those assertions and original outputs. Failed runs are preserved separately.
