# 08 — Concurrent Implementation Waves

The Global Agent may open multiple PM lanes only when their modules, paths and integration targets do not overlap. One active Worker per PM lane is the default.

# Wave 0 — Intake and frozen contracts

**Global Agent**

- establish repository/worktree/git/test entrypoints;
- create `program.yaml`;
- confirm program integration writer;
- import RQ-001…RQ-058;
- open PM00 and PM02 contract design first;
- publish error/result/command/revision/snapshot contract registry.

**Exit gate**

- repository baseline identified;
- lane writers and paths non-overlapping;
- PM00 shared contracts accepted;
- PM02 IR/CompiledRevision contract accepted;
- no Worker starts before its PM contract gate.

# Wave 1 — Foundation lanes in parallel

## PM00 Platform/Contracts

- Controller bootstrap, SQLite, HTTP/event stream, task runtime.
- Node command protocol and node state DB.

## PM01 Node access

May begin after SSH/command contract skeleton:

- credentials;
- SSH/SFTP;
- inventory;
- bootstrap and node package layout.

## PM02 Xray model/compiler

May begin after store/result contracts:

- client identity/binding;
- Draft/Revision;
- IR;
- modern inbound/outbound/transport/security/advanced models;
- compiler golden pipeline.

## PM07 UI scaffold

May create route/layout/mock pages only. It cannot finalize API-dependent screens until provider contracts are accepted.

**Wave 1 exit**

- Controller starts;
- migrations run;
- Worker/PM task events function;
- node IPC/state contracts work in isolation;
- Xray compiler golden tests cover baseline VLESS/HY2 cases.

# Wave 2 — Deployment and autonomous node runtime

## PM03

Depends on PM00/PM01/PM02:

- Xray process/local API;
- Slot A/B;
- deployment bundle apply;
- Controller Push/rollback.

## PM01 completion

- one-click bootstrap installs xnode/xnode-agent/Xray slots.

**Wave 2 exit**

- a test node can bootstrap;
- a compiled Revision stages to Standby;
- manual switch works;
- failed candidate start returns to previous Active.

# Wave 3 — Traffic/autonomy and network services in parallel

## PM04

- node local Xray stats;
- counters and boot ID;
- quota/expiry/reset;
- snapshots/events;
- Controller traffic views.

## PM05

- encrypted relay composition;
- Cloudflare/DNS/hostname;
- certificate policy;
- node autonomous certificate renewal.

**Wave 3 exit**

- NAS can be stopped without breaking node behavior;
- parent quota and client quota function;
- HY2 reload path functions;
- certificate timer runs locally;
- relay source/landing config compiles.

# Wave 4 — System operations and recovery

## PM06

Depends on stable bootstrap/deployment/state export:

- apt/system/kernel operations;
- tuning and custom commands;
- controller/node backup;
- DD state machine and restore.

**Wave 4 exit**

- system/kernel task results observable;
- fake DD E2E completes capture→reconnect→bootstrap→restore;
- destructive UI remains behind explicit action gate.

# Wave 5 — Final UI and export integration

## PM07

- node-centric full editor;
- copy/reuse flows;
- static LAN exports;
- dashboard/statistics/tasks/cert/system/DD pages;
- raw Draft→IR→JSON debug view.

**Wave 5 exit**

- all required workflows operable from Web UI;
- no user-facing complex CLI requirement;
- provider contract tests and TypeScript schemas agree.

# Wave 6 — Program integration

Global Agent merges closed PM lanes into the program integration target in dependency order:

```text
PM00
→ PM01 + PM02
→ PM03
→ PM04 + PM05
→ PM06
→ PM07 final
```

Then run the E2E set in `07_DEBUG_TEST_AND_ACCEPTANCE.md`.

# Quantitative lane summary

| Lane | Modules | Functions | Points | PM functions | Worker functions | Worker packages | Dependencies |
|---|---|---|---|---|---|---|---|
| PM00 | 6 | 199 | 523 | 105 | 94 | 19 | none |
| PM01 | 6 | 50 | 157 | 36 | 14 | 6 | PM00 |
| PM02 | 9 | 89 | 253 | 46 | 43 | 12 | PM00 |
| PM03 | 5 | 43 | 158 | 26 | 17 | 8 | PM00, PM01, PM02 |
| PM04 | 6 | 50 | 147 | 39 | 11 | 5 | PM00, PM02, PM03 |
| PM05 | 3 | 34 | 100 | 29 | 5 | 2 | PM00, PM01, PM02, PM03 |
| PM06 | 4 | 35 | 150 | 33 | 2 | 2 | PM00, PM01, PM03, PM04 |
| PM07 | 4 | 41 | 110 | 40 | 1 | 1 | PM00, PM01, PM02, PM03, PM04, PM05, PM06 |

# Progress formula

```text
Function progress = Integrated points / Total points
Worker output is not progress until PM acceptance.
Lane completion requires contract tests, not only function-point completion.
Program completion requires closed lane merge and cross-lane E2E.
```

# Stop/replan triggers

- user changes a fixed requirement;
- PM identifies cross-PM contract change;
- two lanes need the same path or persistence writer;
- target Xray behavior contradicts the frozen model;
- active Worker requires a new direct call or shared schema;
- DD/release action is requested without user gate.

Unrelated lanes may continue while affected lanes are frozen.
