# Provider cleanup production proof

Run from the assigned checkout. This entry uses the normal embedded Controller
and SPA, original Task repositories/Dispatcher, and persisted authenticated SSH.
It creates a fresh SQLite DB and a new 32-byte key, observes the real host key,
and seeds nonempty preservation data through the real repositories. The seed
tests never implement an execution provider.

The only VM is `10.1.2.22`. Its private profile is read locally from
`/work/xui/.local/user-resources/node-test-vm-20261012.json`; `ssh_port=0` means
22. Do not copy or print the profile. The caller must exclusively own VM writes
for the whole run. Existing management services, packages and material remain
outside fixture cleanup.

Build and run with existing Go, Node, Python/Paramiko, Playwright and Chromium:

```sh
PATH=/usr/local/go/bin:$PATH web/build-production.sh
/work/xui/.local/pm13-provider-cleanup-2046/worker/venv/bin/python \
  tools/pm13-provider-cleanup/run.py \
  --input /absolute/path/to/external-input.json \
  --run /work/xui/.local/pm13-provider-cleanup-2046/worker/fresh-run \
  --binary web/xpanel-controller \
  --playwright /absolute/path/to/playwright/index.mjs \
  --chromium /absolute/path/to/chrome
```

`example-input.json` contains the Worker Birch/Otter/Badger literals. Replace
Node ID/alias, Client ID, all three service names, all three package names,
versions and the fixture directory for independent verification. Harmless test
packages have Architecture `all`. Service and package identities must be
distinct; the remote fixture directory must be a new path under `/root`.
The run directory must not exist. The entry rejects pre-existing fixture paths,
packages and enabling links before writing anything.

The success package actually provides its service unit and conffile. The second
package depends on it. Prepare with only the main package shows the real extra
APT removal as blocked; both explicitly selected packages permit combined
stop/remove. The production V3 hook also rejects the real extra dependency with
APT exit 100 before dpkg, independently checking unchanged remote fixture state
and SQL. Normal System/browser Review, Cancel (zero POST), Confirm (one original
202 Task), SSH, Task GET/SSE and Tasks DOM prove completed and real prerm-100
partial results, including independent `after_stop` facts and retained conffile.

The unknown fixture really blocks in ExecStop. The entry records the running
Task and durably obtained facts, kills only its own normal Controller with
SIGKILL, records the actual process exit, and releases only that fixture stop.
The same DB/key is reopened by a new normal Controller. Startup classifies the
interrupted Task and one historical queued/running row each as failed/unknown,
preserving existing facts and logs. New browsers only read original Task URLs;
remote counters/state and SQL show no replay. Normal final shutdown and fixture
cleanup must pass before `result.json` reports complete resource exit.

The run retains real command/stdout/stderr/exit files, binary/source/input hashes,
review/request/202 records, DB schema/columns/rows/BLOB, GET/SSE/DOM payload and
all six log fields, before/after remote observations, and `sha256.json`.
Failures are retained in their original run directories; use a new directory
after correcting a failure. The direct SQL preservation comparison excludes
only new Task/log rows. Original polling remains enabled; actual unavailable
xnode diagnostics are recorded separately.

Remote comparisons retain raw observations and exclude only address
`valid_life_time`/`preferred_life_time` countdowns and the three declared fixture
packages. All other package identities/states, file bytes/modes/owners,
management unit state, routes, boot/kernel and private cleanup-directory lists
must match. Fixture restoration may purge only these newly created test
packages; production cleanup uses standard remove and keeps conffiles.

Debian 12 is actually exercised. Debian 13 compatibility is based on the fixed
APT 3.0.3/systemd v257 sources, without claiming a Debian 13 VM run. Stop does
not disable startup or guarantee that a timer/socket/manager will not restart a
service. Standard ExecStop, package scripts and hooks can have arbitrary
effects; failures preserve partial/unknown facts without retry or rollback.
The original shared SSH cancellation path can wait for a blocked remote output
stream; the process-interruption proof does not change that shared behavior.
