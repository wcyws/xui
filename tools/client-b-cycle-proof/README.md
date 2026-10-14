# Client B fixed-cycle normal proof

`run.py` accepts one external JSON, builds the normal Controller and embedded SPA, creates a new DB/key, then drives the normal HTTP/Clients UI, original authenticated SSH/CLI/UDS/Agent and official Xray Core. No automatic plan, progress or result is seeded. The UI explicitly saves the materialized UTC anchor; later plans also use normal PATCH. The internal cadence stays the production one second.

Use an unused root under the assigned Worker runtime and the supplied VM profile. Credentials are read only into memory. Example:

```sh
/work/xui/.local/pm10-client-b-auto-cycle-2050/worker/venv/bin/python -B tools/client-b-cycle-proof/run.py \
  --input tools/client-b-cycle-proof/input.example.json \
  --root /work/xui/.local/pm10-client-b-auto-cycle-2050/worker/run-maple71-unique \
  --core /work/xui/.local/pm16-xhttp-inbound-form-1861/core/xray \
  --browser /work/xui/.local/pm13-custom-command-2041/worker/browser-deps/node_modules/playwright/index.mjs
```

The environment needs Go, the normal web npm dependencies, Paramiko and Playwright/Chrome. Existing helpers and dependencies are read-only reused; this entry changes no old proof. Replace the JSON literals (Node/Client IDs, UUIDs, interval, quota, traffic sizes, historical/late numbers, expiry and ports). `first_reset_offset_seconds` is materialized after builds and before normal business actions; an explicit `first_reset_at` is also accepted. `input.json` and `oracle.json` are saved before those actions. The example is Maple/71 seconds, independent of PM's Heron/173 input. The controlled traffic target must reach the local traffic server from the VM.

The preparation helper creates original identities, Binding and four-column B policies; no plan is created there. A small recorded overlay adds only an `ingest` preparation command to the old helper, calling the original F11 repository with explicit historical/late snapshots. It is used to prove 23/31 before due and 17/19 after due, old source timestamps and duplicate high-watermarks. Real Core traffic separately reaches F11 through the normal default poll/SSH producer. The observer overlay records original SQL and SSH call stacks; it replaces no business provider. Same DB/key reopening also uses the normal binary without the observer.

The run verifies real depletion/new-connection denial, automatic commit and that cycle's online complete/offline failure receipts, reopened new connections, disabled denial, empty Usage null, orphan identity exclusion, close/quota/same recently closed restore/manual progress, different-plan historical association, central SQL rollback after cycle UPDATE, receipt persistence failure/unknown across ordinary F12 and restart, missed latest-only dispatch, new-delta retention, pure GET versus background loop/poll, actual parse500 and browser refresh/recovery. The sole backward-clock test is `TestClientCycleClockRollbackDoesNotReclear`; it does not mutate VM time. Actual SQLite ordering and old18 forward/reopen preservation are covered by the new cycle tests.

The proof entry only saves its checkpoint; the actual owning Role reports it through its own mailbox identity. It never writes Role state.

Every run retains entry sources/hashes, binary/Core/helper hashes, input/oracle, command argv and separate stdout/stderr/exit, HTTP envelopes, browser text/screenshots, full DB snapshots and original Node/raw materials. Failed runs retain `failure.json` and release evidence. `result.json` describes completed assertions and limits. `release.json` verifies all original file hashes and the old key, stops owned processes/Core/Agent, removes only owned previously absent integration paths, and returns the VM to PM only after success. Isolated remote evidence is archived locally as `remote-materials.tar` before its own runtime is removed; no original service or five preserved file is altered.

Focused checks:

```sh
/usr/local/go/bin/go test ./internal/controller/app ./internal/controller/traffic ./internal/controller/store/traffic ./internal/controller/httpapi/traffic ./internal/controller/httpapi ./migrations/controller/traffic -run 'TestStartControllerClientCycle|TestClientCycle|TestRepositoryClientPolicy|TestRunControllerMigrations|TestBuildRouter' -count=1
npm run typecheck --prefix web
node web/tests/PolicyEntryPage.component.test.mjs
npm run build --prefix web
/usr/local/go/bin/go build ./cmd/xpanel-controller ./cmd/xnode ./cmd/xnode-agent
```
