# Node A fixed cycle proof

One input-driven entry runs the normal embedded Nodes UI, Controller SQLite and
secret codec, authenticated SSH, original xnode CLI/UDS/RunAgent, and official
Xray on the supplied Node VM. It does not seed A plans, progress or outcomes.
The preparation step creates only Node/client identity, bindings, B controls and
a normal Draft. The Draft's raw patch permits TCP to the controlled HTTP source
address: Xray 26.7.28 otherwise blocks private targets by default.

Run from the assigned repository (existing dependencies are reused):

```sh
/work/xui/.local/pm13-custom-command-2041/venv/bin/python \
  tools/node-a-cycle-proof/run.py \
  --input tools/node-a-cycle-proof/input.example.json \
  --root /work/xui/.local/pm10-node-a-auto-cycle-2048/worker/run-fresh \
  --core /work/xui/.local/pm16-xhttp-inbound-form-1861/core/xray \
  --browser /work/xui/.local/pm13-custom-command-2041/worker/browser-deps/node_modules/playwright/index.mjs
```

Use a new root for every run. Supply distinct Node/client IDs and UUIDs, byte
limits, inbound/API ports, traffic target and explicit UTC `first_reset_at` or
`first_reset_offset_seconds`, plus positive whole `interval_seconds`. The entry
materializes the literal UTC input and oracle before business actions. Allow
enough time for UI setup and intermediate actions; the example uses 240 seconds
to the first boundary and 149 seconds between boundaries. PM substitutes its
own frozen seed/oracle values. Credentials are read in memory from the restricted
user-resource profile and are never copied into the run command or logs.

The entry preserves all existing `/etc/xui` and `/var/lib/xui` file bytes, uses an
isolated Node DB/runtime, and mounts its Agent config only in that Agent's private
mount namespace. It requires the public xnode wrapper, xray unit and Push inbox
paths to be absent before creating this run's files. It starts the owned initial
Core so the original loaded-binding reader can resolve the real systemd unit.
It removes only its own processes, temporary unit/wrapper/inbox/runtime on exit.
The old DB/key and other `.local` resources remain preserved.

Evidence includes frozen entry source/input/oracle, command stdout/stderr/exits,
Controller stop PID/actual exit/time, browser images/readbacks, original snapshot
raw BLOB, same DB/key reopened in a new Controller/browser, SQL/SSH call stacks
classified between pure GET and default polling, Node DB and byte-preservation
hashes. The observer is the existing behavior-preserving SQL/SSH Go overlay;
normal production binaries are also built and retained.

The run asserts official-Core positive and B-disabled/expired negative controls
while Controller is stopped; same-boundary new usage survives sync and Agent
restart; manual keeps next and its own epoch; closing/resuming keeps the same
plan; missed boundaries commit only the latest; a real SQLite trigger verifies
counter update occurred before aborting progress and both roll back; missing the
run's retained source produces committed/unavailable while actual new traffic
continues, then the same boundary retains that usage and outcome after restart.
`result.json` represents the assertions; `release.json` records resource release.
Any failed run retains its original artifacts and is not a complete delivery.

Run-05 established the first real chain and failed later at manual stdin. Its
old entry did not record Controller stop PID/time; those facts are not reconstructed.
Later complete runs retain actual stop/wait facts in `executions.json`.
