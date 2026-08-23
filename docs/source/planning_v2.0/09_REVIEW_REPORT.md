# 09 — Reviewer Report for XPanel Spec v2.0

- Review date: 2026-08-06
- Scope: product constraints, three-role governance, PM ownership, function contracts, module/call graph, Worker packages, API/IPC adapters, debug and verification
- Review method: independent second-pass reasoning plus automated consistency checks in the current session
- Important limitation: no separate external sub-agent runtime was available, so this is not presented as an independently executed external reviewer
- Repository limitation: no live target repository/worktree/git state was supplied; repository intake remains the first implementation gate

# 1. Verdict

**PASS — sufficiently detailed to start repository intake and PM contract work.**

The package now addresses the user's central complaint about v1.0:

- the Global Agent has explicit functions for user/spec/progress control;
- eight PM lanes own non-overlapping modules and integration targets;
- module and function connections are PM-owned implementation work;
- Worker packages contain only catalog-level leaf functions;
- every product/API/IPC function has an owner, input/output, direct caller/callee, side-effect boundary, debug event and verification requirement;
- machine-readable manifests allow the Global Agent to aggregate progress without reconstructing the conversation;
- `11_AGENT_BOOTSTRAP_PROMPTS.md` provides executable startup prompts for Global, PM, Worker and task-local reviewer roles;
- `tools/audit_spec.py` makes the structural review repeatable.

# 2. Quantitative result

| Metric | Result |
|---|---:|
| Requirements in baseline | 58 |
| Modules | 43 |
| PM lanes | 8 |
| Product/API/IPC function contracts | 541 |
| Function points | 1598 |
| Direct function call edges | 641 |
| Directed module connection pairs | 113 |
| Worker packages | 55 |
| HTTP routes | 68 |
| Node command adapters | 17 |

# 3. Automated consistency checks

| Check | Result |
|---|---|
| module_unique | PASS |
| all_modules_assigned | PASS |
| function_ids_unique | PASS |
| all_calls_valid | PASS |
| all_callers_valid | PASS |
| all_functions_have_entry | PASS |
| all_have_tests | PASS |
| all_have_debug | PASS |
| worker_functions_are_leaves | PASS |
| worker_functions_assigned_once | PASS |
| pm_functions_not_in_worker_packages | PASS |
| wp_single_pm | PASS |
| wp_single_module | PASS |
| wp_points_le_14 | PASS |
| module_graph_acyclic | PASS |
| http_routes_unique | PASS |
| http_handlers_exist | PASS |
| http_handlers_no_repo_direct | PASS |
| node_commands_unique | PASS |

# 4. Reviewer findings resolved

## RV-01 — v1.0 had functions but no executable three-role control model

Resolved by:

- 30 Global Agent control functions;
- 31 PM planning/integration functions;
- 15 Worker candidate functions;
- canonical status and handoff schemas;
- single-writer targets and explicit gates.

## RV-02 — Global Agent could not know all progress without reconstructing PM messages

Resolved by `program.yaml`, lane files, Worker handoffs, PM reviews, function points and generated status snapshots.

## RV-03 — Module/function connection responsibility could still leak to Workers

Resolved by the strict assignment rule:

> Any function with a catalog-level direct callee is PM implementation work.

All Worker-assigned functions are call-graph leaves. Workers may add only private local helpers that do not create a new catalog contract.

## RV-04 — Repository wildcards were not function-level

Resolved by expanding Node, Client, Draft, Task, Snapshot, Template, Relay, Cloudflare, Certificate and Credential repositories into explicit CRUD/query functions.

## RV-05 — HTTP and node command adapters were implicit

Resolved by:

- 68 explicit HTTP route→handler→service mappings;
- 17 explicit xnode command→handler→node-module mappings;
- stable adapter sequence and ownership rules.

## RV-06 — HTTP handlers could bypass Service and call Repository directly

Resolved. The audit confirms all `Handle*` functions avoid direct C01 Repository calls; service façades were added where missing.

## RV-07 — Initial logical graph contained package cycles

The review detected and removed cycles:

- C04 Credential ↔ C05 SSH;
- C10 Draft ↔ C11/C12/C13 Xray model;
- C09 Client ↔ C23 Traffic;
- N05 Traffic ↔ N06 Quota;
- N01 Agent ↔ N02 IPC.

The final module graph is acyclic. Composition callbacks or contracts are used where runtime notification is needed.

## RV-08 — PM/Worker work size was not quantitative

Resolved through 1/2/3/4/5/8 function-point classes, lane totals and 55 bounded Worker packages capped at 14 points; single-function packages are permitted only for isolated leaf/path boundaries.

## RV-09 — User conversation constraints could be lost

Resolved through RQ-001…RQ-060 and the rule that every new user instruction must update the baseline before PM/Worker propagation.

## RV-10 — Debug expectations were too generic

Resolved by per-function debug events, common context fields, workflow artifacts, module test ownership and critical E2E scenarios.

# 5. Product constraint review

| Constraint | Result |
|---|---|
| Controller not a node runtime dependency | PASS |
| Node autonomous when NAS offline | PASS |
| Xray-only P0 | PASS |
| VLESS/Hysteria2 focus | PASS |
| Protocol/Transport/Security separation | PASS |
| XHTTP/XMUX/Sockopt/Happy Eyeballs/FinalMask/QUIC coverage | PASS |
| No general routing UI; minimal inbound→outbound binding | PASS |
| Encrypted relay/landing | PASS |
| Shared client identity, node-local quota/usage | PASS |
| inbound+outbound / outbound-only node traffic modes | PASS |
| HY2 controlled reload | PASS |
| manual A/B Xray slots | PASS |
| node-local certificates | PASS |
| LAN static exports only | PASS |
| system/kernel operations and DD | PASS |
| no over-engineered security/audit scope | PASS |
| Web UI primary control surface | PASS |

# 6. Remaining implementation intake gate

Before any agent edits code, the Global Agent must still establish:

1. actual host and repository path;
2. current branch/worktrees and `git status`;
3. repository-local instructions;
4. actual language/tool versions;
5. current tests/build/lint entrypoints;
6. unrelated existing changes;
7. real integration target and writer.

This is intentionally not fabricated in the Spec.

# 7. Non-blocking notes

- The logical signatures are implementation contracts, not guaranteed existing Go names. PMs may map them to concrete types while preserving semantics and function IDs.
- PM00 is the largest lane because it owns HTTP/IPC adapters and shared persistence. It should sequence its Worker packages rather than activate many Workers simultaneously.
- PM07 has little Worker work because UI components connect APIs/functions and therefore remain PM-owned under the user's strict connection rule.
- Live DD testing must not occur until an explicit user irreversible gate; fake executor tests are sufficient during normal development.
- The package avoids high-assurance extras by design, but config test, node-local quotas and Slot restoration remain required functional behavior.

# 8. Final reviewer decision

No unresolved product question blocks repository intake.

The next valid action is not another Spec expansion by a Worker. It is:

```text
Global Agent intake
→ confirm repository state
→ open PM00/PM02 contract gates
→ publish baseline contracts
→ issue first leaf Worker packages
```

# 10. Repeatable audit command

```bash
python3 tools/audit_spec.py
```

The delivered package was re-audited with this command after final document generation.
