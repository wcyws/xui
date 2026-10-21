# Calendar cycle proof #2160

Run from the assigned worktree with a fresh, restricted output directory. Build
the normal CLI, Agent, helper and embedded Controller once into an owned local
directory. `npm --prefix web run build` uses the existing dependencies; copy
the resulting `web/dist` into the ignored `internal/controller/app/spa/dist`
before building `./cmd/xpanel-controller`. The input example contains explicit
identities, alias/inbound, quota/traffic values and independently replaceable
UTC provider oracles.

```sh
/work/xui/.local/pm13-custom-command-2041/venv/bin/python \
  tools/calendar-cycle-proof/run.py \
  --input tools/calendar-cycle-proof/input.example.json \
  --root .local/calendar-own-new-run \
  --binaries .local/build \
  --core /work/xui/.local/pm16-xhttp-inbound-form-1861/core/xray \
  --browser /work/xui/.local/pm13-custom-command-2041/worker/browser-deps/node_modules/playwright/index.mjs
```

Binary names are `driver` (the unchanged `tools/node-a-cycle-proof`), `xnode`,
`xnode-agent`, and `xpanel-controller`. The entry builds only a tiny test-only
preparation overlay for supplied alias/inbound and the existing observer
overlay for SQL/SSH attribution. It invokes the original helper's InitNode,
identity/Binding/Draft preparation, controlled HTTP source and official Core
VLESS probe; production schedulers, clocks, manual and recovery stay unchanged.
The normal state-package routes exercise one new same-key recovery generation.
The observer window records four pure GET paths separately from default polling
and cycle checks, keeps complete DB snapshots and raw stack trace, then returns
to the normal uninstrumented binary. Read failure instrumentation uses the
original DB helper and restores its exact table name.

Build those binaries with `/usr/local/go/bin/go build -o <owned-bin>/driver
./tools/node-a-cycle-proof`, and the equivalent commands for `./cmd/xnode`,
`./cmd/xnode-agent`, and `./cmd/xpanel-controller`. Build the SPA first as above.
The browser entry uses the existing Chrome at `/opt/google/chrome/chrome`.
The GET trace preserves the Nodes page's separate legacy traffic action, which
does SSH, alongside ordinary PollNode/F11/F12 activity. Pure GET attribution
requires actual SELECT hits for each of the four readers, every changed table
and column associated with its original background write, and each changed
SQLite sequence associated with its parent INSERT. Unknown SSH causes failure.

The installed profile is read only in process memory; secrets never enter
command arguments or output. Generated DBs/packages contain encrypted fixture
credentials and the new external key, so keep outputs private and out of Git.
Run resources are one new `/run/pm10-calendar-2160-worker-<run>` namespace and
chroot, with read-only system library mounts and private unit/wrapper/inbox/config.
The inline bootstrap is the PM's successful private SSH feasibility body; only
the tmpfs limit is substituted after measured inventory and RAM checks. It has
no dependency on a PM worktree script. The original public service-manager
string is extracted from `tools/client-observation-proof/node_runtime.go` and
drives the private real Core PID/config; host systemctl remains unchanged.

The supplied host is `10.1.2.22`; root disk free space is zero. The tmpfs limit
is computed from actual binary sizes, one InitNode agent installation and a
32MiB state/config/log allowance, rounded to 16MiB and capped at 256MiB. Normal
Agent/Core services are checked before and after. SSH is 32660, Worker inbound
32761/API 127.0.0.1:32762; PM selects `--runtime-role pm`, inbound 32861/API
127.0.0.1:32862 after Worker release, and uses different frozen inputs. Output
must remain assigned `.local` or `/work/xui/.local/pm10-calendar-cycle-2160/worker`.
No host clock change, source-disk runtime writes, normal service stop, old artifact
copy or `10.1.2.3` write is involved.

Supported explicit quota names also include `node_quota_bytes`,
`client_quota_bytes`, `traffic_response_bytes` from the PM template. The optional
expired fixture rule is `phase_now_minus_30_seconds`, materialized before seed.
A/B kinds are finite `a_kind`/`b_kind`; the short-run example chooses daily A and
monthly B. `calendar_oracles` run through the shared Go provider test with the
original full UTC nanoseconds. Each real phase separately records its input,
origin UTC, SHA and oracle after binaries/private resources are ready, before
business actions. A first must be at least origin+120 seconds; 150 seconds gives
the normal preparation room. A genuine offline Controller exit precedes local
depletion/crossing. The independent B phase uses the existing manual Task to
clear the earlier A traffic's B cycle before its explicit plan/depletion; it
does not seed a zero counter. New connections prove deny/reopen while disabled,
expired and current A restrictions still win.

All source inputs, command stdout/stderr, HTTP/DOM/screenshots, raw SQL/trace,
Node DB/active file, new Controller DB/key/package and failure/release facts are
retained. Each failed run remains immutable; use a new root and materialized
input for another attempt. `release.json` requires own processes/namespace/path
exit and unchanged normal services. These facts prove the thin calendar carrier
and two existing owners, and do not claim a new full disaster-recovery matrix.
