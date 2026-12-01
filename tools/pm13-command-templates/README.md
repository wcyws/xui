# Two command templates: normal entry

This entry builds the pinned production source, an embedded production SPA,
`xpanel-controller`, standard `xnode`/`xnode-agent`, the TLS receiver and two
explicit seed test binaries. Build copies are only for building. Dependencies,
browsers, keys, successful and failed logs stay under this task's `.local`.
The seed uses existing migrations/repositories and production credential/trust
services. Its declared offline state is preservation data, not Core readiness.
Browser preparation pins Playwright 1.56.1 and its Chromium 1194 official ZIP,
verifies the archive SHA256, and extracts it with the existing system `unzip`.
It then launches and closes the same executable returned by Playwright that
the normal browser cases use; download or extraction alone is not readiness.

Provide one external JSON file with `input` and independently written `expected`
(as illustrated by `example-input.json`). Author all public preview bytes,
separate stdout/stderr, real exit/outcome/output-completeness, receiver counts,
non-replay and nonempty-state expectations before running. Use a fresh identity
and distinct fixture inputs. Do not take expected values from the executor or
an earlier run. The public example is illustrative; it is not the Worker's
private Juniper seal or PM's Cedar oracle.

For new runs, expect `https-basic-status` version `2` and `journal-unit`
version `1`. Include the literal request target, including its query string,
in the independent receiver log expectation. The HTTPS example uses a bracketed
query value to check that the receiver sees one GET at that exact target.
Earlier HTTPS tasks keep their saved version, command and results for readback.

## PR #2334 on assigned xnode-3

Run the updated materials from your own assigned checkout.
This entry fixes the production Controller, SPA, CLI and Agent to
`57eddd99685f3286458871fb96e751421b4211c5`. The seal contains one
`journal` case with the public preview and independent output, exit and
completeness expectations. Provide a unique Node ID, alias, service name
and journal text for each operator. The historical six-case inputs and
entry points remain available below.

Use the JSON field shapes in `example-input.json`. Set `input.node_host`
to `10.1.2.7` and supply `node_id`, `node_alias`, `preserved_node_id`,
`client_id`, `journal_stdout` and the single `journal` case. Author the
`expected.cases.journal` values and preview independently. Keep
`expected.ssh_username` and the example's required `nonempty_tables`.
Use a private parent directory, a profile for the current accepted resource
assignment, and a fresh Controller port, remote root and local normal root.

```sh
python3 tools/pm13-command-templates/run.py --prepare-only --xnode3 \
  --case-file "$PWD/.local/my-2334/case.json" \
  --run "$PWD/.local/my-2334/prepared"
uv run --no-project --with 'paramiko==5.1.0' python -B \
  tools/pm13-command-templates/run.py \
  --xnode3-profile "$PWD/.local/my-2334/assignment.json" \
  --prepared "$PWD/.local/my-2334/prepared" \
  --case-file "$PWD/.local/my-2334/case.json" \
  --run "$PWD/.local/my-2334/normal"
```

Set `COMMAND_TEMPLATES_GO` to the absolute path of an available Linux Go
toolchain when `/usr/local/go/bin/go` is absent. The current real-VM profile
has `assignment` (the current accepted mailbox instruction), `writer_thread`,
`case_sha256`, `latest_entry_utc`, `product_stop_utc`, `host` (`10.1.2.7`),
`ssh_port` (22), `username` (root), the fresh `machine_id` and `boot_id`,
`remote_root` (a new `/opt/xui-pm13-2334-*` directory) and a free local
`controller_port`. Keep the profile, inputs and build/run roots under the
operator's private `.local` directory. Authentication and the first host
pin come from the assigned xnode-3 resource. The existing seed observes a
one-use loopback Ed25519 host key before authentication. The isolated
Controller then uses the real .7 endpoint. Verify its observed host key
against the active public keys read through the original pinned connection,
then confirm it through the production API and test SSH before installation.

This journal entry uses the production Agent's Xray-configured command
registry with a separate test DB and socket. The installed sing-box and
SSH stay active. Only the original Agent pauses while the three standard
CLI/Agent/config paths are bound to the test files. Restoration stops the
two new transient services, unbinds the test files, compares the original
static objects, restarts the original Agent, verifies the original logical
Node, Core and DB health, and uses a new strict SSH connection. SSH host
configuration, system trust and the original DB paths are outside the
write set. This scope covers one ordinary journal Task, including Cancel,
the real Task link and the same DB/key with a new Controller and browser.

## Local preparation

Use a clean checkout containing the updated preparation entry, with fixed
source commit `4031186369ac44ab817a70fdb72eecf70fb2e0b7` available locally.
Place your sealed case file and preparation directory under the same private
parent in this checkout's `.local` directory. Use the current session's
`CODEX_THREAD_ID`. For example:

~~~sh
python3 tools/pm13-command-templates/run.py --prepare-only \
  --case-file "$PWD/.local/my-preparation/case-file.json" \
  --run "$PWD/.local/my-preparation/prepared"
~~~

A new directory builds from `40311863` for the HTTPS version `2` and journal
version `1` contract. Preparation records Task revision `b39b6cca`, whose
Task file is identical in the fixed source. The Controller seed file includes
new composition tests. The seed function itself is byte-for-byte identical
to the one in `756754bc`.

Use a new directory for this revision. Retain earlier packages, including
`756754bc` / `11825bae`, `4234a75f` / `722156b3`, `315215de` / `88c89282`,
`91ae4926` / `d64f05c2`, `f9700340` / `4469e693`, `2ce8be59` / `0caf5bd7`,
`a460c08e` / `17d39b72`, `d82d3001` / `b92a82e1`, `c5dc7d9b` / `b958ea4d`
and `2f37142f` / `bed1143e`, with their receipts and matching entry versions.
Their six binaries retain the Git revision from the original build. Reuse in
the current local and isolated-guest entries requires a package built from
`40311863` under the current contract. The historical VM23 entry uses its
original Task contract and assigned window.

An existing preparation directory is checked in place against the current
fixed source, Task revision, author and sealed input. The entry rejects an
incomplete or mismatched package before attempting a build. The report
records the entry commit, script blob, materials tree, build source, reviewed
Controller seed source and six binary digests. Before building or reusing a
package, the entry compares the full committed Go and web source trees, both
seeds, dependency locks, fixture and other fixed inputs with the product
source. It checks the compiled version in each binary and the embedded page
assets. On reuse, it reports the recorded browser launch version and verifies
the executable against the pinned archive.

## Normal entry for an assigned isolated Debian guest

Use a clean committed checkout, your own existing preparation directory, an
independently sealed case file, and a fresh run directory. The preparation may
have used different case values; its source, owner, binary and browser receipts
are checked in place. The guest run creates its own Controller database and
key, and uses the verified preparation binaries, including the Controller
seed, the embedded page and the browser.

```sh
python3 tools/pm13-command-templates/run.py \
  --guest-profile "$PWD/.local/my-guest/assignment.json" \
  --prepared "$PWD/.local/my-preparation/prepared" \
  --case-file "$PWD/.local/my-guest/case-file.json" \
  --run "$PWD/.local/my-guest/first-run"
```

The owner assigns one writer to a new guest and the writer records the actual
assignment. Use the current session's `CODEX_THREAD_ID`. Keep the assignment,
case file, preparation and key files in owner-private paths, and the new run
directory under the checkout's `.local`. The assignment JSON contains:

| Field | Required value |
| --- | --- |
| `assignment`, `writer_thread` | The current permission record's reference and the actual single writer's thread ID. The caller and resource owner enforce exclusive use of the guest. |
| `latest_entry_utc`, `product_stop_utc` | This assignment's two UTC deadlines, as ISO 8601 strings with UTC offset. Leave time for the six cases before the product stop, and a separate margin after it for restoration. |
| `case_sha256` | The SHA256 of the exact case file bytes, recorded after independently writing and sealing the input and expectations. |
| `host`, `ssh_port`, `username` | `127.0.0.1`, the allocated guest's loopback SSH forwarding port, and `root`. |
| `private_key_file`, `host_public_key_file` | Absolute paths to the writer's unencrypted guest login key and one independently verified OpenSSH Ed25519 host public key line for that guest. |
| `machine_id`, `boot_id` | The guest's actual `/etc/machine-id` and `/proc/sys/kernel/random/boot_id` values. |
| `remote_root`, `controller_port` | A fresh `/opt/xui-<name>` directory on the guest and a free port for the local loopback Controller. |
| `original_installation` | SHA256 per path for `/usr/local/bin/xnode`, `/usr/local/bin/xnode-agent`, `/etc/xui/agent/config.json`, `/etc/xui/core/config.json`, `/etc/systemd/system/xnode-agent.service`, `/etc/systemd/system/xray.service`, and the running Xray executable beneath `/opt/xui/cores/xray/`. Obtain these from the assigned guest before the run. |

Use the real `xnode bootstrap-managed` installation on a separately allocated
Debian guest. SSH, Agent and Xray must be enabled and active, with the standard
Agent unit and runtime directory. The guest needs Python 3, the Debian trust
tools, OpenSSL, curl, systemd and the standard archive/mount tools. Set up and
verify the guest SSH forward through the assigned resources before invocation.
VM creation, outer host authentication, shutdown and withdrawal of the forward
are handled by the guest owner. The run verifies the host key, machine, boot
and installation before making changes.

Keep the six case IDs and the independent `input` and `expected` format from
`example-input.json`. Use a fresh journal service name and exact independently
written expected lines. Use `https://127.0.0.1:<port>` on the guest for all five
HTTPS cases, one free port for the receiver and a second free port for refusal.
The held URL uses `/held`; choose the other paths and values independently.
The case file's historical `input.original_installation` and `input.node_host`
are irrelevant here: the live guest identity and installation come from the
current assignment. The browser compares the nine preview fields with the
sealed expectations. Before confirmation, it also compares the full visible
target row with the sealed Node alias and ID and the host and SSH port passed
to the seed.

Once started, the run root and guest root preserve this attempt and its first
failure. Keep both even when a case does not return. The shared normal cases
and comparisons are described below. The guest mode uses the original standard
unit and files for the two-step return, and stops the temporary receiver and
journal service. It uses an independent entry record, `guest-started.json`.
After the two return receipts, the resource owner verifies and hands back
the guest and outer resources through the current assignment.

## Historical normal entry

One normal entry, from the assigned tree and the original authorized window:

```sh
python3 tools/pm13-command-templates/run.py \
  --case-file /absolute/path/to/independently-sealed-input-expected.json \
  --run "$PWD/.local/command-templates/interval-08-normal4/normal-04-juniper"
```

The normal entry requires the historical Worker binding and its own prepared
root with the matching commit, seal, executables, browser, key and configuration.
The original window, writer and normal count are checked before authentication.
An offline-only package or an existing normal-started.json closes this entry.
Preserve build and first-normal failure logs and the sealed expectations.

This Worker adapter is deliberately limited to the authorized VM23 at current 10.1.2.6, W remote
root `/opt/xui-pm13-2250-normal/w-normal-04-juniper`, local port 33551, TLS port
32551, refused port 32550, W journal unit and W CA. It consumes the user's
existing root-only resource and known_hosts in memory through narrow `sudo -n`,
uses strict host-key validation, and never copies authentication into a profile.
The expected installation hashes are protection guards, not product oracles;
refresh them from authorized current installation evidence if ownership changes.
PM independent execution needs its own authorized adapter root and independent
external input/expected; the Worker does not access PM private material.

Before the normal entry, fresh-check the same actual, model/effort, assigned
work interval and unique writer registration. Send the direct PM a window-start
status once complete code/materials and independent seals are ready. No ordinary
ack is an additional approval gate. Root, journal unit, CA and all named ports
must be absent/free; original Agent/Core and SSH must be enabled/active.

The VM phase stops original Agent/Core normally while retaining enable links,
confirms DB holders exited, saves all nine current canonical groups in an archive
and records the actual DB/WAL/SHM set. Every protected path's existence is
recorded in `archive-members.json`; only actually present paths enter tar.
Mutated canonical objects are moved intact
into the authorized W root. It installs an independent Node DB/identity and
binds a new runtime directory from that same W root over `/run/xui`, retaining
the stopped original runtime directory and its inodes underneath. If normal
stop removed that directory, a temporary mount target is created and its exact
identity recorded; after unmount only that new empty target is removed to
restore the original absence. It unmounts
the temporary directory before the stationary comparison; no cross-filesystem
rename of `/run` is required. It installs
standard binaries, preserves the original Core read-only, uses official TLS
trust updating and a bounded receiver whose credentials enter only stdin.
It does not restore an old boot/PID/inactive state, a historical DB hash or a row
count. Natural sidecar checkpoint/removal is respected; sidecars are never
manually removed and tables are never cleared.

Normal browser cases cover preview/Cancel zero Task and receiver calls, exact
journal output, TLS status 200, wrong Basic 401 with child exit 0, and a real
refused connection with curl exit 7 and fixed stderr. One held HTTPS request is
observed running with a real root child, a second task is genuinely queued in the
original Dispatcher, and the first Controller is killed. A new PID and browser
reuse the same DB/key, recover unknown tasks without admission replay, and read
all original results. After the old Controller exits and before the new one
starts, one read transaction saves the two accepted task IDs, their stored
states and every committed log row in sequence. The new Controller must retain
the exact rows for both IDs, including an empty list when there were no logs.
The separate HTTP and receiver observations record when they were read.

The normal `submit journal` browser step saves the accepted response and the
System page, then clicks the rendered Task link. It compares the link address,
same-origin destination and visible Task details ID with the accepted ID.
`journal-submit-link-http.json` records the Task IDs and run request counts
before and after the click. Both must stay the same. The separate `read` step
still opens the saved accepted ID and captures the persisted result and logs,
including after reopen.

SQL = GET = SSE = DOM is checked for every case, including reopen. The ID in
the visible Task details and every task event must match the accepted ID.
Both observations are required even when the Task has no logs. The check
saves them alongside the original HTML and event stream.
The accepted record must be queued. Its eight public fields and the same
fields in SQLite, GET, the page, and the task events must match the sealed
preview. The preview-only SSH username stays out of the Task payload. The
readback checks stored and displayed Task status separately from the four
result fields. A 401 with process exit 0 completes successfully, a refused
connection fails with a nonzero exit, and interrupted tasks are failed with
unknown outcome and no exit code. When an older seal omits the error code,
the check takes it from the product classification for the named case.
Raw readbacks and both output streams are saved before comparing the result.
All schema/columns/rows/BLOBs are retained; seeded independent state and
old terminal Tasks/logs compare completely. Original polling's new observation
rows are separately retained, rather than represented as template effects.

Restoration first stops this run's processes, restores the fixture/CA via the
normal trust tool, and moves every new canonical object into the preserved W
root. Original Agent/Core remain stopped while all recorded identity/content/
mode/owner/link/xattrs/mtime/inode/device metadata and the complete stopped DB
set compare against this run's stationary point. The saved running identity is
carried by the same full stopped DB collection; no SQLite connection is opened
after normal stop or during stationary verification. It then starts the original
two units and checks original standard identities/config/enablement, stable
ExecStart path/argv/flags and new PIDs. Full before/after startup fields are
retained separately; PID and start time are not static equality targets. It checks
an actual correlated Agent UDS health response and a new authenticated SSH
TCP connection. Core health fields are diagnostic, not Core business acceptance. The stationary and active receipts are separate. Legitimate
Agent DB changes after starting are not compared to stationary bytes or rolled
back. The inventory does not claim restoration of kernel-maintained ctime.

Evidence: `seal.json`, `build.json`, original build/browser/Controller logs,
`pre-interruption.json`, `held-fixture-before.json`,
`interrupted-tasks-before-reopen.json`, `interrupted-tasks-after-reopen.json`,
held-child process receipts, per-case SQL/GET/SSE/DOM,
complete independent snapshots, fixture requests, `normal-result.json` or
`first-failure.json`, and separate stationary/active return receipts. All remote
original/new objects and failures remain in the W root. Missing restoration,
boot changes or unexpected owners preserve current objects and are reported to
the direct PM with exact remaining actions; they are not bypassed or replayed.
Worker completion is not PM independent acceptance or product merge.

This adapter is bound to W actual `01a1df4f-a0a3-7ff2-8fb1-43aab839d86e`
and Task contract `1d01b5ac0aa4a4a520a343fa2a0cb988db14bfde`. The original
normal-01 root, marker, partial tar and adapter failure remain preserved.
The eighth interval permits exactly one independently sealed normal-04 window,
only if complete preparation and the current resource writer agree. The seed's
resource host guard follows the current 10.1.2.6 address; all other checks remain.
Preparation must complete by 2026-11-16 04:30 UTC; entry must precede 04:35 UTC.
Product checkpoints stop new work before 05:05 UTC, with safe return beginning
by 05:07 and owned-process/writer return targeted by 05:30. These limits never
waive a check. Prior normal roots, private seals, partials and failures remain
preserved; old midnight and seventh deadlines are historical.
Timeouts terminate the owned local command process group and preserve logs.
