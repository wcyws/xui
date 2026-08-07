# XPanel Spec v2.0 — Three-Role Concurrent Delivery Package

- Date: 2026-08-06
- Status: implementation-ready planning baseline
- Product scope: autonomous Xray nodes managed by a LAN-only Controller
- Delivery model: Global Agent / Supervisor → PM Agents → Worker Agents
- Canonical source: this package supersedes v1.0 for delivery decomposition and agent coordination

## Read order

1. `00_REQUIREMENTS_BASELINE_AND_TRACEABILITY.md`
2. `01_THREE_ROLE_DELIVERY_SPEC.md`
3. `02_PM_LANE_AND_MODULE_OWNERSHIP.md`
4. `03_FUNCTION_CONTRACT_CATALOG.md`
5. `04_WORKER_PACKAGE_CATALOG.md`
6. `05_CROSS_MODULE_CALL_GRAPH.md`
7. `06_CONTROL_STATE_SCHEMAS.md`
8. `07_DEBUG_TEST_AND_ACCEPTANCE.md`
9. `08_IMPLEMENTATION_WAVES.md`
10. `09_REVIEW_REPORT.md`
11. `10_API_AND_COMMAND_ADAPTER_CATALOG.md`
12. `11_AGENT_BOOTSTRAP_PROMPTS.md`
13. `XPanel_PRODUCT_FUNCTIONAL_SPEC_v2.0.md`

## Machine-readable control files

- `program_manifest.yaml`: canonical scope, roles, lanes and current initial state.
- `function_catalog.json` / `.csv`: one row per function contract.
- `worker_packages.yaml`: bounded Worker directives.
- `module_edges.csv`: module producer/consumer edges.
- `call_edges.csv`: direct function-to-function calls.
- `tools/audit_spec.py`: repeatable ownership, call-graph, Worker-boundary and count audit.

## Core governance rule

- Global Agent owns user communication, requirement/spec versions, global progress and program integration.
- Each PM owns exactly one lane, its module contracts, function call graph, lane integration target and candidate acceptance.
- Worker owns only an isolated candidate for explicitly assigned function IDs.
- Worker receives only leaf functions and must not implement catalog-level function/module connections or alter interfaces, schemas, ownership, API or error/event contracts.
- A contract gap is returned to the PM; a product/spec deviation is routed by the Global Agent to the user.

## Scale

- Requirements: 58
- Modules: 43
- Product/API/IPC functions: 541
- Direct call edges: 641
- Module connection pairs: 113
- PM lanes: 8
- Worker packages: 55
- Function points: 1598
- HTTP routes: 68
- Node commands: 17

## Repeatable audit

```bash
python3 tools/audit_spec.py
```
