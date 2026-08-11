# 07 — Debug, Verification and Acceptance Specification

# 1. Principle

Verification must be sufficient to disprove changed behavior, not an enterprise assurance program.

Required:

- function unit tests where logic exists;
- compiler golden/round-trip tests;
- repository/state transaction tests;
- module contract tests at PM integration;
- a small set of end-to-end workflows;
- direct debug evidence for Push, quota, Slot, certificate and DD.

Not required:

- Core download checksum/signature verification;
- formal security audit;
- exhaustive chaos testing;
- multi-region HA;
- generalized fuzzing for all inputs;
- performance certification beyond 256 MB functional smoke.

# 2. Debug context

Every cross-module task/function records available fields:

```text
request_id
task_id
work_package
pm_lane
module
function_id
node_id
client_id
inbound_id
outbound_id
revision_id
slot
phase
duration_ms
exit_code
error_code
```

Worker unit tests assert module-specific errors. PM integration tests assert context propagation across module boundaries.

# 3. Stable errors

Categories:

- `VALIDATION_*`
- `NOT_FOUND_*`
- `CONFLICT_*`
- `DB_*`
- `SSH_*`
- `TASK_*`
- `XRAY_*`
- `NODE_*`
- `TRAFFIC_*`
- `QUOTA_*`
- `CERT_*`
- `SYSTEM_*`
- `DD_*`

Error code ownership belongs to the provider PM. A Worker cannot add a shared code without PM contract revision.

# 4. Required artifacts

| Workflow | Artifact |
|---|---|
| Compile preview | normalized IR, compiled Xray JSON, compile trace |
| Push | Revision, bundle manifest, upload/apply stdout/stderr, node apply result |
| Slot switch | before/after Slot pair, Xray test output, runtime status |
| Traffic | raw sample, boot ID, delta, cycle counters |
| Quota | evaluation plan, changed enforcement states, Xray action results |
| Certificate | policy snapshot, ACME output summary, expiry |
| System operation | command plan, stdout/stderr, exit code |
| DD | pre-DD state package, script output, SSH recovery observations, restore result |

# 5. Test ownership

## Worker

- tests only its assigned functions and allowed package;
- may use PM-supplied fakes;
- returns raw commands/results;
- does not claim cross-module acceptance.

## PM

- reviews Worker tests;
- runs fresh scoped checks;
- owns module contract tests;
- owns cross-module tests for its outgoing calls;
- integrates only accepted candidates;
- records unverified boundaries.

## Global Agent

- verifies lane evidence exists;
- runs or delegates program-level E2E after lane integration;
- does not upgrade a unit test into system evidence by inference.

# 6. Required module test classes

| Module class | Minimum tests |
|---|---|
| Repository/state | migration, CRUD, transaction rollback, reopen persistence |
| Pure compiler/adapter | table tests, invalid combination, golden JSON, round-trip |
| SSH/IPC/HTTP transport | success, timeout/exit error, stream replay, protocol version |
| Orchestrator | exact call order, stop-on-failure, final status |
| Traffic/Quota | Xray restart baseline, parent AND child, reset, HY2 batch reload |
| Slot/Deployment | stage without affecting active, manual switch, failed start restore |
| Certificate | policy apply, due check, issue/install/reload with fake ACME |
| DD/System | plan and state transition with fake executor; no live DD in normal tests |
| React UI | loading/success/error, edited Draft, copy preview, task event reconnect |

# 7. Core E2E scenarios

1. Bootstrap Debian node, Push VLESS RAW REALITY, stop Controller, verify node remains usable.
2. Push VLESS XHTTP TLS with certificate policy, stop Controller, execute node-local renewal path using fake/staging CA.
3. Configure HY2 user quota, reach quota, verify one controlled reload and denial.
4. Shared client on two nodes: exhaust Node A, verify Node B counters/policy remain independent.
5. Exhaust node or inbound parent quota while client has remaining quota, verify denial reason.
6. Push to Standby, manually switch, verify active state; stage invalid config, active remains unchanged.
7. Clone full Draft to another node, preserve client identities, replace node-specific values, Push.
8. Create encrypted relay, compile source/landing configs and deploy in correct order.
9. Use outbound-only node traffic mode and verify user counters remain uplink+downlink.
10. DD plan with fake executor: capture state, simulate reconnect, bootstrap and restore.

# 8. Function acceptance

A function becomes `Accepted` only when:

- signature and semantic contract match;
- direct calls match the catalog;
- state writes stay in owned boundary;
- stable error/debug behavior is present;
- required test passes freshly under PM review;
- no undeclared changed path exists;
- PM records accepted function points.

# 9. Module acceptance

A module becomes `Closed` only when:

- all in-scope functions are Accepted/Integrated;
- public interface version is registered;
- incoming/outgoing module edges have contract tests;
- PM-owned glue is integrated;
- no Worker candidate remains active;
- debug artifacts are sufficient to locate the module in the critical workflow.

# 10. Program acceptance

P0 is functionally complete when:

- Controller Docker starts and preserves DB.
- Node bootstrap, Xray A/B slots and Push work.
- VLESS/HY2 modern configuration compiles and runs.
- Protocol/Transport/Security/Advanced settings remain separated.
- Sockopt/Happy Eyeballs/FinalMask/QUIC/XMUX fields round-trip.
- Nodes remain autonomous without NAS.
- Node/inbound/client traffic and quota rules work locally.
- Cloudflare/certificate configuration and node renewal work.
- static LAN exports work.
- system/kernel operations and DD flow are available.
- UI exposes node-centric configuration, copy, Push, tasks and statistics.
